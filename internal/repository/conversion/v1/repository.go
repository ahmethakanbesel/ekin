// Package conversion persists PostHog connections and the daily page and
// channel counts synced from them.
package conversion

import (
	"context"
	"time"

	"github.com/google/uuid"

	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
)

// Dimension is what Totals groups by.
type Dimension string

// Dimensions.
const (
	ByChannel Dimension = "channel"
	ByPath    Dimension = "path"
)

// Repository stores connections and daily counts.
type Repository interface {
	// Connection returns NotFound when the workspace has none.
	Connection(ctx context.Context, workspaceID uuid.UUID) (*conversiondomain.Connection, error)
	PutConnection(ctx context.Context, c *conversiondomain.Connection) error
	DeleteConnection(ctx context.Context, workspaceID uuid.UUID) error
	// Connections returns every connection.
	Connections(ctx context.Context) ([]*conversiondomain.Connection, error)

	// ReplaceRows makes rows the workspace's counts for the days start
	// through end.
	ReplaceRows(ctx context.Context, workspaceID uuid.UUID, start, end time.Time, rows []conversiondomain.Row) error
	// Totals sums each event's count per channel or per path over
	// [start, end]. paths, when not empty, keeps only those pages.
	Totals(ctx context.Context, workspaceID uuid.UUID, by Dimension, paths []string, start, end time.Time) ([]conversiondomain.Total, error)
	// ClearRows drops the workspace's counts.
	ClearRows(ctx context.Context, workspaceID uuid.UUID) error
}
