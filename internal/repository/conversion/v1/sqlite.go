package conversion

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
	"github.com/ahmethakanbesel/ekin/pkg/timeutil"
)

// SQLite is the production Repository.
type SQLite struct{ q db.QuerierSource }

var _ Repository = (*SQLite)(nil)

// NewSQLite returns a Repository over q.
func NewSQLite(q db.QuerierSource) *SQLite { return &SQLite{q: q} }

func nullMillis(t time.Time) sql.NullInt64 {
	if t.IsZero() {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: timeutil.ToMillis(t), Valid: true}
}

func (r *SQLite) Connection(ctx context.Context, workspaceID uuid.UUID) (*conversiondomain.Connection, error) {
	list, err := r.connections(ctx, `WHERE workspace_id = ?`, workspaceID.String())
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, apperror.New(apperror.NotFound, "PostHog is not connected")
	}
	return list[0], nil
}

func (r *SQLite) Connections(ctx context.Context) ([]*conversiondomain.Connection, error) {
	return r.connections(ctx, `ORDER BY workspace_id`)
}

func (r *SQLite) PutConnection(ctx context.Context, c *conversiondomain.Connection) error {
	sn := c.Snapshot()
	goals, err := json.Marshal(sn.Goals)
	if err != nil {
		return err
	}
	var by sql.NullString
	if sn.ConnectedBy != uuid.Nil {
		by = sql.NullString{String: sn.ConnectedBy.String(), Valid: true}
	}
	_, err = r.q.W(ctx).ExecContext(ctx, `INSERT INTO posthog_connections
		(workspace_id, region, project_id, sealed_key, goals, connected_by, connected_at, synced_through, last_sync_at, last_error, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (workspace_id) DO UPDATE SET region = excluded.region, project_id = excluded.project_id,
			sealed_key = excluded.sealed_key, goals = excluded.goals, connected_by = excluded.connected_by,
			connected_at = excluded.connected_at, synced_through = excluded.synced_through,
			last_sync_at = excluded.last_sync_at, last_error = excluded.last_error, updated_at = excluded.updated_at`,
		sn.WorkspaceID.String(), sn.Region, sn.ProjectID, sn.SealedKey, string(goals), by, timeutil.ToMillis(sn.ConnectedAt),
		nullMillis(sn.SyncedThrough), nullMillis(sn.LastSyncAt), sn.LastError, timeutil.ToMillis(sn.UpdatedAt))
	if err != nil {
		return fmt.Errorf("put posthog connection: %w", err)
	}
	return nil
}

func (r *SQLite) DeleteConnection(ctx context.Context, workspaceID uuid.UUID) error {
	_, err := r.q.W(ctx).ExecContext(ctx, `DELETE FROM posthog_connections WHERE workspace_id = ?`, workspaceID.String())
	return err
}

func (r *SQLite) connections(ctx context.Context, tail string, a ...any) (_ []*conversiondomain.Connection, err error) {
	rows, err := r.q.R(ctx).QueryContext(ctx, `SELECT workspace_id, region, project_id, sealed_key, goals, connected_by, connected_at,
		synced_through, last_sync_at, last_error, updated_at FROM posthog_connections `+tail, a...)
	if err != nil {
		return nil, fmt.Errorf("query posthog connections: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var out []*conversiondomain.Connection
	for rows.Next() {
		var (
			sn               conversiondomain.Snapshot
			ws, goals        string
			by               sql.NullString
			connected, upd   int64
			through, lastRun sql.NullInt64
		)
		if err := rows.Scan(&ws, &sn.Region, &sn.ProjectID, &sn.SealedKey, &goals, &by, &connected, &through, &lastRun, &sn.LastError, &upd); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(goals), &sn.Goals); err != nil {
			return nil, fmt.Errorf("stored posthog goals: %w", err)
		}
		sn.WorkspaceID, _ = uuid.Parse(ws)
		if by.Valid {
			sn.ConnectedBy, _ = uuid.Parse(by.String)
		}
		sn.ConnectedAt, sn.UpdatedAt = timeutil.FromMillis(connected), timeutil.FromMillis(upd)
		sn.SyncedThrough, sn.LastSyncAt = timeutil.FromMillis(through.Int64), timeutil.FromMillis(lastRun.Int64)
		c, err := conversiondomain.Rehydrate(sn)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *SQLite) ReplaceRows(ctx context.Context, workspaceID uuid.UUID, start, end time.Time, rows []conversiondomain.Row) error {
	q := r.q.W(ctx)
	from, to := timeutil.ToMillis(conversiondomain.Day(start)), timeutil.ToMillis(conversiondomain.Day(end))
	if _, err := q.ExecContext(ctx, `DELETE FROM web_daily WHERE workspace_id = ? AND day BETWEEN ? AND ?`,
		workspaceID.String(), from, to); err != nil {
		return fmt.Errorf("clear web counts: %w", err)
	}
	for _, m := range rows {
		d := timeutil.ToMillis(conversiondomain.Day(m.Date))
		if d < from || d > to || m.Count <= 0 {
			continue
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO web_daily (workspace_id, day, path, channel, event, n) VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET n = n + excluded.n`, workspaceID.String(), d, m.Path, m.Channel, m.Event, m.Count); err != nil {
			return fmt.Errorf("put web count: %w", err)
		}
	}
	return nil
}

func (r *SQLite) Totals(ctx context.Context, workspaceID uuid.UUID, by Dimension, paths []string, start, end time.Time) (_ []conversiondomain.Total, err error) {
	col := "channel"
	if by == ByPath {
		col = "path"
	}
	where := `workspace_id = ? AND day BETWEEN ? AND ?`
	a := []any{workspaceID.String(), timeutil.ToMillis(conversiondomain.Day(start)), timeutil.ToMillis(conversiondomain.Day(end))}
	if len(paths) > 0 {
		where += ` AND path IN (` + strings.TrimSuffix(strings.Repeat("?,", len(paths)), ",") + `)`
		for _, p := range paths {
			a = append(a, p)
		}
	}
	rows, err := r.q.R(ctx).QueryContext(ctx, `SELECT `+col+`, event, SUM(n) FROM web_daily WHERE `+where+
		` GROUP BY `+col+`, event ORDER BY `+col+`, event`, a...)
	if err != nil {
		return nil, fmt.Errorf("query web totals: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	var out []conversiondomain.Total
	for rows.Next() {
		var t conversiondomain.Total
		if err := rows.Scan(&t.Key, &t.Event, &t.Count); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *SQLite) ClearRows(ctx context.Context, workspaceID uuid.UUID) error {
	_, err := r.q.W(ctx).ExecContext(ctx, `DELETE FROM web_daily WHERE workspace_id = ?`, workspaceID.String())
	return err
}
