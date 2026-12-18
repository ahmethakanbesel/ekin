package research

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/dataforseo"
	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
)

// fake mimics usage.Service: one reservation per request ID, never a second call.
type fake struct {
	seen     map[uuid.UUID]bool
	submits  int
	submit   o11.Receipt
	submitEr error
	polls    []o11.Receipt
	pollEr   error
	pollN    int
}

func (f *fake) Submit(_ context.Context, id uuid.UUID, _ string, _ map[string]any, _ int64) (o11.Receipt, error) {
	if f.seen[id] {
		return o11.Receipt{}, usage.ErrConflict
	}
	f.seen[id] = true
	f.submits++
	return f.submit, f.submitEr
}

func (f *fake) Poll(context.Context, uuid.UUID, string) (o11.Receipt, error) {
	if f.pollEr != nil {
		return o11.Receipt{}, f.pollEr
	}
	r := f.polls[min(f.pollN, len(f.polls)-1)]
	f.pollN++
	return r, nil
}

var tr = dataforseo.Market{LocationCode: 2792, LanguageCode: "tr"}

const rows = `[{"items":[{"keyword":"anksiyete","keyword_info":{"search_volume":14800},"keyword_properties":{"keyword_difficulty":11},"search_intent_info":{"main_intent":"informational"}}]}]`

func TestKeywordOverview(t *testing.T) {
	done := o11.Receipt{ID: "i", State: "succeeded", Result: json.RawMessage(rows)}
	pending := o11.Receipt{ID: "i", State: "executing"}
	tests := []struct {
		name    string
		f       *fake
		seed    bool // an earlier identical lookup already reserved the request
		want    error
		wantRow bool
		submits int
	}{
		{"finishes at once", &fake{submit: done}, false, nil, true, 1},
		{"polls until done", &fake{submit: pending, polls: []o11.Receipt{pending, done}}, false, nil, true, 1},
		{"still running", &fake{submit: pending, polls: []o11.Receipt{pending}}, false, ErrPending, false, 1},
		{"provider failure", &fake{submit: o11.Receipt{ID: "i", State: "failed"}}, false, errors.New("failed"), false, 1},
		{"repeat reads the earlier result", &fake{polls: []o11.Receipt{done}}, true, nil, true, 0},
		{"repeat with lost invocation", &fake{pollEr: usage.ErrConflict}, true, ErrInDoubt, false, 0},
		{"over budget", &fake{submitEr: usage.ErrBudget}, false, usage.ErrBudget, false, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.f.seen = map[uuid.UUID]bool{}
			s := NewService(tc.f)
			s.now = func() time.Time { return time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC) }
			if tc.seed {
				id, _ := s.requestID(dataforseo.ToolKeywordOverview, map[string]any{"keywords": []string{"anksiyete"}, "location_code": 2792, "language_code": "tr"})
				tc.f.seen[id] = true
			}
			got, err := s.KeywordOverview(t.Context(), []string{" Anksiyete "}, tr)
			switch {
			case tc.want == nil && err != nil, tc.want != nil && err == nil:
				t.Fatal(err)
			case tc.want != nil && (errors.Is(tc.want, ErrPending) || errors.Is(tc.want, ErrInDoubt) || errors.Is(tc.want, usage.ErrBudget)) && !errors.Is(err, tc.want):
				t.Fatal(err)
			}
			if (len(got) == 1) != tc.wantRow || tc.f.submits != tc.submits {
				t.Fatal(got, tc.f.submits)
			}
		})
	}
}

func TestRequestIDPeriod(t *testing.T) {
	s := NewService(nil)
	p := map[string]any{"keyword": "a", "location_code": 2792}
	at := func(d int) { s.now = func() time.Time { return time.Date(2026, 12, d, 9, 0, 0, 0, time.UTC) } }
	at(14) // Monday
	a, _ := s.requestID("t", p)
	at(20) // Sunday of the same ISO week
	b, _ := s.requestID("t", p)
	at(21) // next Monday
	c, _ := s.requestID("t", p)
	d, _ := s.requestID("t", map[string]any{"keyword": "b", "location_code": 2792})
	if a != b || a == c || a == d {
		t.Fatal(a, b, c, d)
	}
}

const answer = `[{"model":"gpt-6","markdown":"Try Acme. ![i](http://x/1.png)","sources":[{"url":"https://acme.com/?utm_source=chatgpt.com"}]}]`

func TestSearch(t *testing.T) {
	cost := int64(4200)
	done := o11.Receipt{ID: "i", State: "succeeded", Billed: &cost, Result: json.RawMessage(answer)}
	pending := o11.Receipt{ID: "i", State: "executing"}
	request := uuid.New()
	s := NewService(&fake{seen: map[uuid.UUID]bool{}, submit: pending, polls: []o11.Receipt{pending, done}})
	got, err := s.Search(t.Context(), request, "o11/chatgpt-search", "en iyi program?", tr)
	if err != nil || got.Text != "Try Acme." || len(got.Citations) != 1 || got.Citations[0] != "https://acme.com/" || got.Cost != 0.0042 {
		t.Fatalf("%+v %v", got, err)
	}

	// A pending answer is resumed by the same request ID, never paid for twice.
	f := &fake{seen: map[uuid.UUID]bool{}, submit: pending, polls: []o11.Receipt{pending}}
	s = NewService(f)
	if _, err := s.Search(t.Context(), request, "o11/gemini-search", "q", tr); !errors.Is(err, ErrPending) {
		t.Fatal(err)
	}
	f.polls = []o11.Receipt{done}
	if got, err = s.Search(t.Context(), request, "o11/gemini-search", "q", tr); err != nil || got.Text == "" || f.submits != 1 {
		t.Fatalf("%+v %v submits=%d", got, err, f.submits)
	}

	for name, engine := range map[string]string{"unknown engine": "openai/gpt-4o", "empty": ""} {
		if _, err := s.Search(t.Context(), request, engine, "q", tr); err == nil {
			t.Fatal(name, "accepted")
		}
	}
	if _, err := s.Search(t.Context(), uuid.New(), "o11/gemini-search", " ", tr); err == nil {
		t.Fatal("empty prompt accepted")
	}
}
