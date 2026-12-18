package usage_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/db/dbtest"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
	workspace "github.com/ahmethakanbesel/ekin/internal/domain/workspace/v1"
	repo "github.com/ahmethakanbesel/ekin/internal/repository/usage/v1"
	workspacerepo "github.com/ahmethakanbesel/ekin/internal/repository/workspace/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

func TestReservations(t *testing.T) {
	for _, name := range []string{"memory", "sqlite"} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			at := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
			ws, other := id.New(), id.New()
			var r repo.Repository = repo.NewInMemory()
			if name == "sqlite" {
				_, tx := dbtest.Open(t)
				for _, w := range []uuid.UUID{ws, other} {
					obj, err := workspace.New(w, w.String(), time.UTC, at)
					if err != nil {
						t.Fatal(err)
					}
					if err := workspacerepo.NewSQLite(tx).Create(ctx, obj); err != nil {
						t.Fatal(err)
					}
				}
				r = repo.NewSQLite(tx)
			}
			check := func(err, want error) {
				t.Helper()
				if !errors.Is(err, want) {
					t.Fatalf("got %v, want %v", err, want)
				}
			}
			h, err := usage.New(id.New(), "search", 60, 100, at)
			check(err, nil)
			check(r.Reserve(ctx, ws, h), nil)
			check(r.Bind(ctx, ws, h.ID(), "call-1"), nil)
			check(r.Bind(ctx, ws, h.ID(), "call-1"), nil)
			check(r.Bind(ctx, ws, h.ID(), "call-2"), usage.ErrConflict)
			if v, err := r.Invocation(ctx, ws, h.ID()); err != nil || v != "call-1" {
				t.Fatal(v, err)
			}
			_, err = r.Invocation(ctx, other, h.ID())
			check(err, usage.ErrConflict)
			check(r.Reserve(ctx, ws, h), usage.ErrConflict)
			check(r.Settle(ctx, other, h.ID(), 1), usage.ErrConflict)
			check(r.Settle(ctx, ws, h.ID(), 61), usage.ErrConflict)
			check(r.Settle(ctx, ws, h.ID(), -1), usage.ErrInvalid)
			check(r.Reserve(ctx, other, h), nil)
			check(r.Settle(ctx, ws, h.ID(), 40), nil)
			check(r.Settle(ctx, ws, h.ID(), 40), nil)
			check(r.Settle(ctx, ws, h.ID(), 39), usage.ErrConflict)
			results := make(chan error, 12)
			for range 12 {
				next, err := usage.New(id.New(), "search", 60, 100, at)
				check(err, nil)
				go func() { results <- r.Reserve(ctx, ws, next) }()
			}
			wins := 0
			for range 12 {
				if err := <-results; err == nil {
					wins++
				} else {
					check(err, usage.ErrBudget)
				}
			}
			if wins != 1 {
				t.Fatalf("got %d successful reservations", wins)
			}
			totals, err := r.Totals(ctx, ws, at)
			check(err, nil)
			if totals.Reserved != 60 || totals.Billed != 40 {
				t.Fatal(totals)
			}
			totals, err = r.Totals(ctx, other, at)
			check(err, nil)
			if totals.Reserved != 60 || totals.Billed != 0 {
				t.Fatal(totals)
			}
			next, err := usage.New(id.New(), "search", 100, 100, at.Add(time.Second))
			check(err, nil)
			check(r.Reserve(ctx, ws, next), nil)
			check(r.Settle(ctx, ws, next.ID(), 0), nil)
			totals, err = r.Totals(ctx, ws, next.At())
			check(err, nil)
			if totals != (usage.Totals{}) {
				t.Fatal(totals)
			}
		})
	}
}
