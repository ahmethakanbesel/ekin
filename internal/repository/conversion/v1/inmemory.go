package conversion

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
)

// InMemory is a Repository for tests.
type InMemory struct {
	mu    sync.RWMutex
	conns map[uuid.UUID]conversiondomain.Snapshot
	rows  map[uuid.UUID][]conversiondomain.Row
}

var _ Repository = (*InMemory)(nil)

// NewInMemory returns an empty InMemory.
func NewInMemory() *InMemory {
	return &InMemory{conns: map[uuid.UUID]conversiondomain.Snapshot{}, rows: map[uuid.UUID][]conversiondomain.Row{}}
}

func (r *InMemory) Connection(_ context.Context, ws uuid.UUID) (*conversiondomain.Connection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	sn, ok := r.conns[ws]
	if !ok {
		return nil, apperror.New(apperror.NotFound, "PostHog is not connected")
	}
	return conversiondomain.Rehydrate(sn)
}

func (r *InMemory) Connections(context.Context) ([]*conversiondomain.Connection, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []*conversiondomain.Connection
	for _, sn := range r.conns {
		c, err := conversiondomain.Rehydrate(sn)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	slices.SortFunc(out, func(a, b *conversiondomain.Connection) int {
		return cmp.Compare(a.WorkspaceID().String(), b.WorkspaceID().String())
	})
	return out, nil
}

func (r *InMemory) PutConnection(_ context.Context, c *conversiondomain.Connection) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conns[c.WorkspaceID()] = c.Snapshot()
	return nil
}

func (r *InMemory) DeleteConnection(_ context.Context, ws uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.conns, ws)
	return nil
}

func (r *InMemory) ReplaceRows(_ context.Context, ws uuid.UUID, start, end time.Time, rows []conversiondomain.Row) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	from, to := conversiondomain.Day(start), conversiondomain.Day(end)
	kept := slices.DeleteFunc(slices.Clone(r.rows[ws]), func(m conversiondomain.Row) bool {
		d := conversiondomain.Day(m.Date)
		return !d.Before(from) && !d.After(to)
	})
	for _, m := range rows {
		d := conversiondomain.Day(m.Date)
		if d.Before(from) || d.After(to) || m.Count <= 0 {
			continue
		}
		m.Date = d
		if i := slices.IndexFunc(kept, func(k conversiondomain.Row) bool {
			return k.Date.Equal(d) && k.Path == m.Path && k.Channel == m.Channel && k.Event == m.Event
		}); i >= 0 {
			kept[i].Count += m.Count
			continue
		}
		kept = append(kept, m)
	}
	r.rows[ws] = kept
	return nil
}

func (r *InMemory) Totals(_ context.Context, ws uuid.UUID, by Dimension, paths []string, start, end time.Time) ([]conversiondomain.Total, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	from, to := conversiondomain.Day(start), conversiondomain.Day(end)
	sums := map[[2]string]int{}
	for _, m := range r.rows[ws] {
		if m.Date.Before(from) || m.Date.After(to) || (len(paths) > 0 && !slices.Contains(paths, m.Path)) {
			continue
		}
		key := m.Channel
		if by == ByPath {
			key = m.Path
		}
		sums[[2]string{key, m.Event}] += m.Count
	}
	out := make([]conversiondomain.Total, 0, len(sums))
	for k, n := range sums {
		out = append(out, conversiondomain.Total{Key: k[0], Event: k[1], Count: n})
	}
	slices.SortFunc(out, func(a, b conversiondomain.Total) int {
		return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Event, b.Event))
	})
	return out, nil
}

func (r *InMemory) ClearRows(_ context.Context, ws uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.rows, ws)
	return nil
}
