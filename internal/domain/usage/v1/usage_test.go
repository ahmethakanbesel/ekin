package usage

import (
	"errors"
	"testing"
	"time"

	"github.com/ahmethakanbesel/ekin/pkg/id"
)

func TestLimits(t *testing.T) {
	for _, tt := range []struct {
		cap, limit int64
		want       error
	}{{1, 0, ErrBudget}, {0, 1, ErrInvalid}, {-1, 1, ErrInvalid}, {5, 4, ErrBudget}, {5, 5, nil}} {
		if _, err := New(id.New(), "search", tt.cap, tt.limit, time.Now()); !errors.Is(err, tt.want) {
			t.Fatalf("%+v: %v", tt, err)
		}
	}
}
