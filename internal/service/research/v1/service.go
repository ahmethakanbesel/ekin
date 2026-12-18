// Package research runs paid DataForSEO lookups through a workspace's o11 wallet.
package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/dataforseo"
	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
)

// Gateway is the workspace's ledger-guarded wallet (usage.Service).
type Gateway interface {
	Submit(ctx context.Context, request uuid.UUID, tool string, params map[string]any, ceiling int64) (o11.Receipt, error)
	Poll(ctx context.Context, request uuid.UUID, invocation string) (o11.Receipt, error)
}

var (
	// ErrPending means o11 has not finished. Run the same lookup again to resume it.
	ErrPending = errors.New("research: provider call still running")
	// ErrInDoubt means a call was reserved but its response was lost before an
	// invocation ID was saved. It is never reissued automatically.
	ErrInDoubt = errors.New("research: an earlier identical call may have been charged without a recorded result")
)

// maxPolls bounds one lookup to about maxPolls × 25s of waiting inside o11.
const maxPolls = 4

type Service struct {
	gw     Gateway
	reader Reader
	now    func() time.Time
}

// NewService researches through one workspace's gateway.
func NewService(gw Gateway) *Service { return &Service{gw: gw, now: time.Now} }

// WithReader lets briefs read the ranking pages themselves; without one they
// are built from the results' titles and descriptions alone.
func (s *Service) WithReader(r Reader) *Service {
	s.reader = r
	return s
}

var namespace = uuid.MustParse("6f1d5b0e-3c2a-5d7e-9a41-0b8c2e6f7a13")

// requestID is stable for identical parameters within an ISO week, so repeating
// a lookup reads the earlier result instead of paying again, and a lookup
// repeated in a later week buys fresh data.
func (s *Service) requestID(tool string, params map[string]any) (uuid.UUID, error) {
	b, err := json.Marshal(params) // map keys are sorted
	if err != nil {
		return uuid.Nil, err
	}
	y, w := s.now().UTC().ISOWeek()
	return uuid.NewSHA1(namespace, fmt.Appendf(nil, "%s|%s|%d-%02d", tool, b, y, w)), nil
}

func (s *Service) run(ctx context.Context, tool string, params map[string]any, ceiling int64) (json.RawMessage, error) {
	request, err := s.requestID(tool, params)
	if err != nil {
		return nil, err
	}
	raw, _, err := s.execute(ctx, request, tool, params, ceiling)
	return raw, err
}

// execute makes the call for request, or resumes it if request was already
// reserved. It returns the result and what o11 billed in micro-USD.
func (s *Service) execute(ctx context.Context, request uuid.UUID, tool string, params map[string]any, ceiling int64) (json.RawMessage, int64, error) {
	r, err := s.gw.Submit(ctx, request, tool, params, ceiling)
	if errors.Is(err, usage.ErrConflict) {
		r, err = s.gw.Poll(ctx, request, "")
		if errors.Is(err, usage.ErrConflict) {
			return nil, 0, ErrInDoubt
		}
	}
	if err != nil {
		return nil, 0, err
	}
	for range maxPolls {
		switch r.State {
		case "succeeded":
			return r.Result, billed(r), nil
		case "failed", "cancelled":
			return nil, billed(r), fmt.Errorf("research: provider call %s", r.State)
		}
		if r, err = s.gw.Poll(ctx, request, r.ID); err != nil {
			return nil, 0, err
		}
	}
	if r.State == "succeeded" {
		return r.Result, billed(r), nil
	}
	return nil, 0, ErrPending
}

func billed(r o11.Receipt) int64 {
	if r.Billed == nil {
		return 0
	}
	return *r.Billed
}

// Answer is what an AI engine said, with what the call cost in US dollars.
type Answer struct {
	Text      string
	Citations []string
	Cost      float64
}

// Search asks an engine from dataforseo.Engines one question. request must stay
// the same for the same question, for example the run, prompt and engine, so a
// retry resumes the paid call instead of issuing another.
func (s *Service) Search(ctx context.Context, request uuid.UUID, engine, prompt string, m dataforseo.Market) (Answer, error) {
	tool, ok := dataforseo.Engines[engine]
	if !ok {
		return Answer{}, fmt.Errorf("research: %q is not an AI search engine", engine)
	}
	params, ceiling, err := dataforseo.SearchParams(tool, prompt, m)
	if err != nil {
		return Answer{}, err
	}
	raw, micros, err := s.execute(ctx, request, tool, params, ceiling)
	if err != nil {
		return Answer{}, err
	}
	a, err := dataforseo.ParseAnswer(raw)
	if err != nil {
		return Answer{}, err
	}
	return Answer{Text: a.Text, Citations: a.Citations, Cost: float64(micros) / 1e6}, nil
}

// KeywordOverview returns metrics for the keywords the provider knows. Unknown
// keywords are absent, not zero.
func (s *Service) KeywordOverview(ctx context.Context, keywords []string, m dataforseo.Market) ([]dataforseo.KeywordMetrics, error) {
	params, ceiling, err := dataforseo.KeywordOverviewParams(keywords, m)
	if err != nil {
		return nil, err
	}
	raw, err := s.run(ctx, dataforseo.ToolKeywordOverview, params, ceiling)
	if err != nil {
		return nil, err
	}
	return dataforseo.ParseKeywordOverview(raw)
}

// Organic returns the live Google organic results for one keyword.
func (s *Service) Organic(ctx context.Context, keyword string, m dataforseo.Market, depth int) ([]dataforseo.Result, error) {
	raw, err := s.serp(ctx, keyword, m, depth)
	if err != nil {
		return nil, err
	}
	return dataforseo.ParseOrganic(raw)
}

// serp runs the live Google lookup and returns its raw response.
func (s *Service) serp(ctx context.Context, keyword string, m dataforseo.Market, depth int) (json.RawMessage, error) {
	params, ceiling, err := dataforseo.OrganicParams(keyword, m, depth)
	if err != nil {
		return nil, err
	}
	return s.run(ctx, dataforseo.ToolGoogleOrganic, params, ceiling)
}
