// Package usage guards paid provider submissions with a workspace ledger.
package usage

import (
	"context"
	"errors"
	"time"

	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
	repo "github.com/ahmethakanbesel/ekin/internal/repository/usage/v1"
	"github.com/google/uuid"
)

type Wallet interface {
	Call(context.Context, string, string, map[string]any, int64) (o11.Receipt, error)
	Poll(context.Context, string) (o11.Receipt, error)
}

var _ Wallet = o11.Client{}

// Service binds one workspace to its own wallet and monthly allowance.
// Disabled unless both a connection and a positive allowance are supplied.
type Service struct {
	ledger    repo.Repository
	workspace uuid.UUID
	wallet    Wallet
	limit     int64
	now       func() time.Time
}

func NewService(ledger repo.Repository, workspace uuid.UUID, wallet Wallet, monthlyMicros int64) *Service {
	return &Service{ledger: ledger, workspace: workspace, wallet: wallet, limit: monthlyMicros, now: time.Now}
}

// Submit never reissues an existing request, including after an ambiguous
// network failure. Keep the receipt ID in the calling job for subsequent polls.
func (s *Service) Submit(ctx context.Context, request uuid.UUID, tool string, params map[string]any, ceiling int64) (o11.Receipt, error) {
	if s.wallet == nil {
		return o11.Receipt{}, errors.New("usage: wallet not connected")
	}
	h, err := usage.New(request, tool, ceiling, s.limit, s.now())
	if err != nil {
		return o11.Receipt{}, err
	}
	if err := s.ledger.Reserve(ctx, s.workspace, h); err != nil {
		return o11.Receipt{}, err
	}
	r, err := s.wallet.Call(ctx, tool, s.key(request), params, ceiling)
	if err != nil {
		return r, err
	}
	return r, s.record(ctx, request, r)
}

func (s *Service) key(request uuid.UUID) string { return s.workspace.String() + ":" + request.String() }

// Poll recovers the existing invocation, never starting a new paid call.
func (s *Service) Poll(ctx context.Context, request uuid.UUID, invocation string) (o11.Receipt, error) {
	if s.wallet == nil {
		return o11.Receipt{}, errors.New("usage: wallet not connected")
	}
	r, err := s.wallet.Poll(ctx, invocation)
	if err != nil {
		return r, err
	}
	if r.Key != s.key(request) {
		return o11.Receipt{}, usage.ErrConflict
	}
	return r, s.record(ctx, request, r)
}

func (s *Service) record(ctx context.Context, request uuid.UUID, r o11.Receipt) error {
	if r.Key != "" && r.Key != s.key(request) {
		return usage.ErrConflict
	}
	switch r.State {
	case "succeeded", "failed", "cancelled":
		if r.Billed == nil {
			return errors.New("usage: final receipt missing billed amount")
		}
		return s.ledger.Settle(ctx, s.workspace, request, *r.Billed)
	default:
		// Unknown, pending, and future states keep their full reservation.
		return nil
	}
}
