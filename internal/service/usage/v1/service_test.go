package usage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
	repo "github.com/ahmethakanbesel/ekin/internal/repository/usage/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

type wallet struct {
	receipt o11.Receipt
	calls   int
	err     error
}

func (w *wallet) Call(_ context.Context, _, key string, _ map[string]any, _ int64) (o11.Receipt, error) {
	w.calls++
	w.receipt.Key = key
	return w.receipt, w.err
}
func (w *wallet) Poll(context.Context, string) (o11.Receipt, error) { return w.receipt, w.err }

func TestPaidCall(t *testing.T) {
	ctx := t.Context()
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, state := range []string{"succeeded", "failed", "cancelled", "unknown", "waiting", "network"} {
		t.Run(state, func(t *testing.T) {
			ws, request := id.New(), id.New()
			ledger := repo.NewInMemory()
			w := &wallet{receipt: o11.Receipt{ID: "one", State: "queued"}}
			s := NewService(ledger, ws, w, 100)
			s.now = func() time.Time { return at }
			if state == "network" {
				w.err = context.DeadlineExceeded
			}
			r, err := s.Submit(ctx, request, "search", nil, 80)
			if !errors.Is(err, w.err) {
				t.Fatal(err)
			}
			if _, err = s.Submit(ctx, request, "search", nil, 80); !errors.Is(err, usage.ErrConflict) {
				t.Fatal(err)
			}
			if _, err = s.Submit(ctx, id.New(), "search", nil, 21); !errors.Is(err, usage.ErrBudget) {
				t.Fatal(err)
			}
			if w.calls != 1 {
				t.Fatalf("submitted %d calls", w.calls)
			}
			want := usage.Totals{Reserved: 80}
			if state != "network" {
				amount := int64(30)
				w.receipt.State = state
				w.receipt.Billed = &amount
				w.receipt.Key = "" // get_invocation need not repeat the submission key
				if _, err = s.Poll(ctx, id.New(), r.ID); !errors.Is(err, usage.ErrConflict) {
					t.Fatal(err)
				}
				if _, err = s.Poll(ctx, request, "unrelated"); !errors.Is(err, usage.ErrConflict) {
					t.Fatal(err)
				}
				s = NewService(ledger, ws, w, 100)
				if _, err = s.Poll(ctx, request, ""); err != nil {
					t.Fatal(err)
				}
				if state == "succeeded" || state == "failed" || state == "cancelled" {
					want = usage.Totals{Billed: 30}
				}
			}
			if got, err := ledger.Totals(ctx, ws, at); err != nil || got != want {
				t.Fatalf("got %+v, %v; want %+v", got, err, want)
			}
		})
	}
}
