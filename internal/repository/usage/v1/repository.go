// Package usage records spending independently for each workspace.
package usage

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/db"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
)

type Repository interface {
	Bind(ctx context.Context, ws, request uuid.UUID, invocation string) error
	Invocation(ctx context.Context, ws, request uuid.UUID) (string, error)
	Reserve(context.Context, uuid.UUID, usage.Reservation) error
	Settle(ctx context.Context, ws, request uuid.UUID, billed int64) error
	Totals(context.Context, uuid.UUID, time.Time) (usage.Totals, error)
}

type SQLite struct{ q db.QuerierSource }

// NewSQLite is the ledger kept in the database.
func NewSQLite(q db.QuerierSource) *SQLite { return &SQLite{q: q} }

// Reserve checks and inserts in one writer statement so simultaneous jobs cannot spend
// the same remaining allowance. Duplicate IDs stay blocked across months.
func (r *SQLite) Reserve(ctx context.Context, ws uuid.UUID, h usage.Reservation) error {
	if ws == uuid.Nil || h.ID() == uuid.Nil {
		return usage.ErrInvalid
	}
	start, end := usage.Month(h.At())
	res, err := r.q.W(ctx).ExecContext(ctx, `INSERT INTO usage_reservations
 (workspace_id,request_id,operation,created_at,ceiling)
 SELECT ?,?,?,?,? WHERE NOT EXISTS (
 SELECT 1 FROM usage_reservations WHERE workspace_id=? AND request_id=?)
 AND (SELECT coalesce(sum(coalesce(billed,ceiling)),0) FROM usage_reservations
 WHERE workspace_id=? AND created_at>=? AND created_at<?)<=?`,
		ws.String(), h.ID().String(), h.Operation(), h.At().UnixMilli(), h.Ceiling(),
		ws.String(), h.ID().String(), ws.String(), start.UnixMilli(), end.UnixMilli(), h.MaxPrior())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 1 {
		return err
	}
	var exists bool
	err = r.q.W(ctx).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM usage_reservations WHERE workspace_id=? AND request_id=?)`, ws.String(), h.ID().String()).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return usage.ErrConflict
	}
	return usage.ErrBudget
}

func (r *SQLite) Settle(ctx context.Context, ws, request uuid.UUID, billed int64) error {
	if billed < 0 {
		return usage.ErrInvalid
	}
	res, err := r.q.W(ctx).ExecContext(ctx, `UPDATE usage_reservations SET billed=?
 WHERE workspace_id=? AND request_id=? AND ceiling>=? AND (billed IS NULL OR billed=?)`,
		billed, ws.String(), request.String(), billed, billed)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return usage.ErrConflict
	}
	return err
}

func (r *SQLite) Totals(ctx context.Context, ws uuid.UUID, at time.Time) (usage.Totals, error) {
	start, end := usage.Month(at)
	var out usage.Totals
	err := r.q.R(ctx).QueryRowContext(ctx, `SELECT coalesce(sum(ceiling) FILTER (WHERE billed IS NULL),0),coalesce(sum(billed),0)
 FROM usage_reservations WHERE workspace_id=? AND created_at>=? AND created_at<?`, ws.String(), start.UnixMilli(), end.UnixMilli()).Scan(&out.Reserved, &out.Billed)
	return out, err
}

type entry struct {
	invocation string
	hold       usage.Reservation
	settled    bool
	billed     int64
}
type InMemory struct {
	mu   sync.Mutex
	rows map[uuid.UUID]map[uuid.UUID]entry
}

// NewInMemory is the ledger kept in memory.
func NewInMemory() *InMemory { return &InMemory{rows: make(map[uuid.UUID]map[uuid.UUID]entry)} }
func (r *InMemory) Reserve(_ context.Context, ws uuid.UUID, h usage.Reservation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ws == uuid.Nil || h.ID() == uuid.Nil {
		return usage.ErrInvalid
	}
	if _, ok := r.rows[ws][h.ID()]; ok {
		return usage.ErrConflict
	}
	t := r.totals(ws, h.At())
	if t.Billed+t.Reserved > h.MaxPrior() {
		return usage.ErrBudget
	}
	if r.rows[ws] == nil {
		r.rows[ws] = make(map[uuid.UUID]entry)
	}
	r.rows[ws][h.ID()] = entry{hold: h}
	return nil
}
func (r *InMemory) Settle(_ context.Context, ws, request uuid.UUID, billed int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if billed < 0 {
		return usage.ErrInvalid
	}
	e, ok := r.rows[ws][request]
	if !ok || billed > e.hold.Ceiling() || (e.settled && e.billed != billed) {
		return usage.ErrConflict
	}
	e.billed, e.settled = billed, true
	r.rows[ws][request] = e
	return nil
}
func (r *InMemory) Totals(_ context.Context, ws uuid.UUID, at time.Time) (usage.Totals, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.totals(ws, at), nil
}
func (r *InMemory) totals(ws uuid.UUID, at time.Time) usage.Totals {
	start, end := usage.Month(at)
	var t usage.Totals
	for _, e := range r.rows[ws] {
		if e.hold.At().Before(start) || !e.hold.At().Before(end) {
			continue
		}
		if e.settled {
			t.Billed += e.billed
		} else {
			t.Reserved += e.hold.Ceiling()
		}
	}
	return t
}

func (r *SQLite) Bind(ctx context.Context, ws, request uuid.UUID, invocation string) error {
	if invocation == "" {
		return usage.ErrInvalid
	}
	res, err := r.q.W(ctx).ExecContext(ctx, `UPDATE usage_reservations SET invocation_id=?
 WHERE workspace_id=? AND request_id=? AND (invocation_id IS NULL OR invocation_id=?)`, invocation, ws.String(), request.String(), invocation)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return usage.ErrConflict
	}
	return err
}
func (r *SQLite) Invocation(ctx context.Context, ws, request uuid.UUID) (string, error) {
	var v string
	err := r.q.R(ctx).QueryRowContext(ctx, `SELECT invocation_id FROM usage_reservations
 WHERE workspace_id=? AND request_id=? AND invocation_id IS NOT NULL`, ws.String(), request.String()).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", usage.ErrConflict
	}
	return v, err
}
func (r *InMemory) Bind(_ context.Context, ws, request uuid.UUID, invocation string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if invocation == "" {
		return usage.ErrInvalid
	}
	e, ok := r.rows[ws][request]
	if !ok || (e.invocation != "" && e.invocation != invocation) {
		return usage.ErrConflict
	}
	e.invocation = invocation
	r.rows[ws][request] = e
	return nil
}
func (r *InMemory) Invocation(_ context.Context, ws, request uuid.UUID) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v := r.rows[ws][request].invocation
	if v == "" {
		return "", usage.ErrConflict
	}
	return v, nil
}
