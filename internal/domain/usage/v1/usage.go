// Package usage defines the limits for paid provider operations in micro-USD.
package usage

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrBudget   = errors.New("usage: monthly budget exhausted or disabled")
	ErrConflict = errors.New("usage: request already reserved or conflicting settlement")
	ErrInvalid  = errors.New("usage: invalid reservation or charge")
)

// Reservation is immutable. A request ID can only authorize one provider call.
type Reservation struct {
	id             uuid.UUID
	operation      string
	ceiling, limit int64
	at             time.Time
}

// New reserves up to ceiling for one paid request against the monthly limit.
func New(request uuid.UUID, operation string, ceiling, monthlyLimit int64, at time.Time) (Reservation, error) {
	if request == uuid.Nil || strings.TrimSpace(operation) == "" || ceiling <= 0 || at.IsZero() {
		return Reservation{}, ErrInvalid
	}
	if monthlyLimit < ceiling {
		return Reservation{}, ErrBudget
	}
	return Reservation{id: request, operation: operation, ceiling: ceiling, limit: monthlyLimit, at: at.UTC()}, nil
}

func (r Reservation) ID() uuid.UUID     { return r.id }
func (r Reservation) Operation() string { return r.operation }
func (r Reservation) Ceiling() int64    { return r.ceiling }
func (r Reservation) At() time.Time     { return r.at }

// MaxPrior avoids overflow when comparing a new hold against a monthly limit.
func (r Reservation) MaxPrior() int64 { return r.limit - r.ceiling }

// Month is the start of at's UTC month and of the one after it.
func Month(at time.Time) (time.Time, time.Time) {
	at = at.UTC()
	start := time.Date(at.Year(), at.Month(), 1, 0, 0, 0, 0, time.UTC)
	return start, start.AddDate(0, 1, 0)
}

type Totals struct {
	Reserved int64
	Billed   int64
}
