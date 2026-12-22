package visibility_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/claude"
	"github.com/ahmethakanbesel/ekin/internal/adapter/dataforseo"
	"github.com/ahmethakanbesel/ekin/internal/adapter/openrouter"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	usagedomain "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
	visibilitydomain "github.com/ahmethakanbesel/ekin/internal/domain/visibility/v1"
	visibilityrepo "github.com/ahmethakanbesel/ekin/internal/repository/visibility/v1"
	researchsvc "github.com/ahmethakanbesel/ekin/internal/service/research/v1"
	visibilitysvc "github.com/ahmethakanbesel/ekin/internal/service/visibility/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

// fakeAsker answers per model: sonar names Acme second after Globex and
// cites acme.com; mini names only Globex; broken/x fails.
type fakeAsker struct {
	mu     sync.Mutex
	calls  int
	stop   func() // runs before the call numbered stopAt
	stopAt int
}

func (*fakeAsker) Enabled() bool { return true }
func (f *fakeAsker) Ask(ctx context.Context, model, prompt string) (openrouter.Answer, error) {
	f.mu.Lock()
	f.calls++
	n := f.calls
	f.mu.Unlock()
	if f.stop != nil && n == f.stopAt {
		f.stop()
		return openrouter.Answer{}, ctx.Err()
	}
	switch model {
	case "perplexity/sonar":
		if strings.Contains(prompt, "pricing") {
			return openrouter.Answer{Text: "Globex is cheapest; Initech too.", Citations: []string{"https://review.example/pricing"}, Cost: 0.001}, nil
		}
		return openrouter.Answer{Text: "Globex leads, then Acme for small teams.", Citations: []string{"https://acme.com/", "https://review.example/x"}, Cost: 0.002}, nil
	case "openai/mini":
		return openrouter.Answer{Text: "Most pick Globex."}, nil
	}
	return openrouter.Answer{}, errors.New("unknown model")
}

type fakeAgent struct{ prompts []string }

func (a *fakeAgent) Run(context.Context, claude.Request) (claude.Result, error) {
	b, _ := json.Marshal(map[string]any{"prompts": a.prompts})
	return claude.Result{Structured: b}, nil
}

type jobs struct{ specs []jobdomain.Spec }

func (j *jobs) Enqueue(_ context.Context, s jobdomain.Spec) (*jobdomain.Job, bool, error) {
	j.specs = append(j.specs, s)
	return nil, true, nil
}

type fixture struct {
	svc   *visibilitysvc.Service
	asker *fakeAsker
	agent *fakeAgent
	jobs  *jobs
	ws    uuid.UUID
	clock *time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	clock := time.Date(2026, 10, 31, 9, 0, 0, 0, time.UTC)
	f := fixture{asker: &fakeAsker{}, agent: &fakeAgent{}, jobs: &jobs{}, ws: id.New(), clock: &clock}
	f.svc = visibilitysvc.NewService(visibilitysvc.Deps{
		Repo: visibilityrepo.NewInMemory(), Tx: &db.MemTxManager{}, Jobs: f.jobs, Agent: f.agent,
		Asker: func(context.Context) visibilitysvc.Asker { return f.asker },
		Known: func(context.Context, uuid.UUID) visibilitysvc.Context {
			return visibilitysvc.Context{Domain: "https://acme-tools.com", Competitors: []string{"globex.io", "acme-tools.com"}, Topics: "team tools"}
		},
	}).WithClock(func() time.Time { return *f.clock })
	return f
}

func (f fixture) runJobs(t *testing.T) {
	t.Helper()
	for len(f.jobs.specs) > 0 {
		s := f.jobs.specs[0]
		f.jobs.specs = f.jobs.specs[1:]
		var err error
		switch s.Kind {
		case visibilitysvc.KindRun:
			var p visibilitysvc.RunPayload
			_ = json.Unmarshal(s.Payload, &p)
			err = f.svc.RunCheck(context.Background(), p)
		case visibilitysvc.KindDraft:
			var p visibilitysvc.DraftPayload
			_ = json.Unmarshal(s.Payload, &p)
			err = f.svc.RunDraft(context.Background(), p)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

func setUp(t *testing.T, f fixture, models []string, monthlyCap int) {
	t.Helper()
	ctx := context.Background()
	if _, err := f.svc.SaveSettings(ctx, f.ws, visibilitydomain.Settings{
		Brand: visibilitydomain.Brand{Name: "Acme", Domain: "acme.com"}, Competitors: []visibilitydomain.Brand{{Name: "Globex"}, {Name: "Initech"}},
		Models: models, MonthlyCap: monthlyCap,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSuggestDraftAndRun(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	o, err := f.svc.Overview(ctx, f.ws)
	if err != nil || o.Profile != nil || o.Suggested.Brand.Name != "Acme Tools" || len(o.Suggested.Competitors) != 1 || o.Suggested.Competitors[0].Name != "Globex" {
		t.Fatalf("suggested = %+v %v", o.Suggested, err)
	}
	local := visibilitysvc.NewService(visibilitysvc.Deps{Repo: visibilityrepo.NewInMemory(), Tx: &db.MemTxManager{}, Jobs: f.jobs,
		Asker: func(context.Context) visibilitysvc.Asker { return f.asker },
		Known: func(context.Context, uuid.UUID) visibilitysvc.Context {
			return visibilitysvc.Context{Domain: "http://127.0.0.1:8091/"}
		}})
	if o, _ := local.Overview(ctx, f.ws); o.Suggested.Brand.Name != "" || o.Suggested.Brand.Domain != "" {
		t.Fatalf("an IP address suggested a brand: %+v", o.Suggested.Brand)
	}
	if _, err := f.svc.QueueDraft(ctx, f.ws, 5); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("drafted before setting up: %v", err)
	}
	setUp(t, f, []string{"perplexity/sonar", "openai/mini"}, 100)
	if _, err := f.svc.AddPrompt(ctx, f.ws, "best tools for small teams"); err != nil {
		t.Fatal(err)
	}
	f.agent.prompts = []string{"Best Tools For Small Teams", "cheapest team tool pricing", "  "}
	if _, err := f.svc.QueueDraft(ctx, f.ws, 5); err != nil {
		t.Fatal(err)
	}
	f.runJobs(t)
	o, _ = f.svc.Overview(ctx, f.ws)
	if len(o.Prompts) != 2 || o.Prompts[1].Source != visibilitydomain.SourceAgent || o.Estimate.Calls != 4 || o.Estimate.Cap != 100 {
		t.Fatalf("prompts %+v, estimate %+v", o.Prompts, o.Estimate)
	}

	run, err := f.svc.StartRun(ctx, f.ws, "manual")
	if err != nil || run.Planned != 4 {
		t.Fatalf("start = %+v %v", run, err)
	}
	if _, err := f.svc.StartRun(ctx, f.ws, "manual"); !apperror.Is(err, apperror.Conflict) {
		t.Fatalf("a second run while one is queued: %v", err)
	}
	f.runJobs(t)
	rep, err := f.svc.Report(ctx, f.ws, uuid.Nil)
	if err != nil || rep.Run.Status != visibilitydomain.RunDone || rep.Run.Done != 4 || len(rep.Answers) != 4 {
		t.Fatalf("report = %+v %v", rep.Run, err)
	}
	sonar := rep.Models[1]
	if sonar.Model != "perplexity/sonar" || sonar.Mentioned != 1 || sonar.Cited != 1 || sonar.AvgPosition != 2 {
		t.Fatalf("sonar = %+v", sonar)
	}
	if rep.Voices[0].Name != "Acme" || rep.Voices[0].Mentions != 1 || rep.Voices[1].Name != "Globex" || rep.Voices[1].Mentions != 4 {
		t.Fatalf("voices = %+v", rep.Voices)
	}
	if rep.Domains[0].Domain != "review.example" || rep.Domains[0].Count != 2 {
		t.Fatalf("domains = %+v", rep.Domains)
	}

	// The pricing prompt left Acme out everywhere: a gap, until covered.
	gaps, err := f.svc.Gaps(ctx, f.ws, 5)
	if err != nil || len(gaps) != 1 || !strings.Contains(gaps[0].Prompt.Text, "pricing") || gaps[0].Competitors[0] != "Globex" || len(gaps[0].Citations) != 1 {
		t.Fatalf("gaps = %+v %v", gaps, err)
	}
	if err := f.svc.Cover(ctx, f.ws, gaps[0].Prompt.ID, id.New()); err != nil {
		t.Fatal(err)
	}
	if gaps, _ := f.svc.Gaps(ctx, f.ws, 5); len(gaps) != 0 {
		t.Fatalf("a covered prompt is offered again: %+v", gaps)
	}
}

func TestCapAndResume(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	setUp(t, f, []string{"perplexity/sonar", "openai/mini", "broken/x"}, 5)
	for _, p := range []string{"one", "two"} {
		if _, err := f.svc.AddPrompt(ctx, f.ws, p); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.svc.StartRun(ctx, f.ws, "manual"); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("a 6-call run under a cap of 5: %v", err)
	}
	setUp(t, f, []string{"perplexity/sonar", "openai/mini", "broken/x"}, 9)

	// The worker stops on the third call; the retry resumes after the two made.
	runCtx, cancel := context.WithCancel(ctx)
	f.asker.stop, f.asker.stopAt = cancel, 3
	run, _ := f.svc.StartRun(ctx, f.ws, "manual")
	payload := visibilitysvc.RunPayload{WorkspaceID: f.ws, RunID: run.ID}
	f.jobs.specs = nil
	if err := f.svc.RunCheck(runCtx, payload); !errors.Is(err, context.Canceled) {
		t.Fatalf("cut short = %v", err)
	}
	f.asker.stop = nil
	if err := f.svc.RunCheck(ctx, payload); err != nil {
		t.Fatal(err)
	}
	rep, _ := f.svc.Report(ctx, f.ws, run.ID)
	if len(rep.Answers) != 6 || rep.Run.Done != 4 || rep.Run.Failed != 2 || rep.Run.Status != visibilitydomain.RunDone {
		t.Fatalf("resumed run = %+v, %d answers", rep.Run, len(rep.Answers))
	}

	// 6 of 9 used: the next 6-call run is refused, and a run already
	// going stops at the cap.
	if _, err := f.svc.StartRun(ctx, f.ws, "manual"); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("over the month's cap: %v", err)
	}
	*f.clock = f.clock.Add(48 * time.Hour) // November: a fresh month
	run, err := f.svc.StartRun(ctx, f.ws, "manual")
	if err != nil {
		t.Fatal(err)
	}
	setUp(t, f, []string{"perplexity/sonar", "openai/mini", "broken/x"}, 4)
	f.runJobs(t)
	rep, _ = f.svc.Report(ctx, f.ws, run.ID)
	if rep.Run.Status != visibilitydomain.RunCapped || len(rep.Answers) != 4 {
		t.Fatalf("capped run = %+v, %d answers", rep.Run, len(rep.Answers))
	}
}

func TestScheduleAndRetention(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	setUp(t, f, []string{"perplexity/sonar"}, 100)
	_, _ = f.svc.AddPrompt(ctx, f.ws, "best tools")
	if n, _ := f.svc.TriggerDue(ctx); n != 0 {
		t.Fatalf("ran before it was due: %d", n)
	}
	*f.clock = f.clock.Add(7 * 24 * time.Hour)
	if n, _ := f.svc.TriggerDue(ctx); n != 1 {
		t.Fatalf("weekly run = %d", n)
	}
	f.runJobs(t)
	*f.clock = f.clock.Add(visibilitydomain.AnswerRetention + time.Hour)
	_, _ = f.svc.TriggerDue(ctx)
	rep, _ := f.svc.Report(ctx, f.ws, uuid.Nil)
	if len(rep.Answers) != 1 || rep.Answers[0].Text != "" || !rep.Answers[0].Mentioned {
		t.Fatalf("after retention: %+v", rep.Answers)
	}
}

// fakeSearcher stands in for the o11 wallet: results by call, and the request
// IDs it saw, to prove a retry asks about the same paid call.
type fakeSearcher struct {
	errs     []error // returned per call, then success
	requests []uuid.UUID
	markets  []dataforseo.Market
}

func (f *fakeSearcher) Search(_ context.Context, request uuid.UUID, engine, _ string, m dataforseo.Market) (researchsvc.Answer, error) {
	n := len(f.requests)
	f.requests, f.markets = append(f.requests, request), append(f.markets, m)
	if n < len(f.errs) && f.errs[n] != nil {
		return researchsvc.Answer{}, f.errs[n]
	}
	return researchsvc.Answer{Text: "Acme is a good pick, says " + engine, Citations: []string{"https://acme.com/"}, Cost: 0.0042}, nil
}

func TestPaidEngines(t *testing.T) {
	const engine = "o11/chatgpt-search"
	tests := []struct {
		name        string
		searcher    *fakeSearcher
		wallet      bool
		country     string
		wantErr     error
		wantStatus  visibilitydomain.RunStatus
		wantFailed  int
		wantMention int
	}{
		{"answers", &fakeSearcher{}, true, "tr", nil, visibilitydomain.RunDone, 0, 1},
		{"no wallet fails the answer with a reason", nil, false, "tr", nil, visibilitydomain.RunFailed, 1, 0},
		{"no supported country", &fakeSearcher{}, true, "", nil, visibilitydomain.RunFailed, 1, 0},
		{"allowance exhausted", &fakeSearcher{errs: []error{usagedomain.ErrBudget}}, true, "tr", nil, visibilitydomain.RunCapped, 0, 0},
		{"pending is retried", &fakeSearcher{errs: []error{researchsvc.ErrPending}}, true, "tr", researchsvc.ErrPending, visibilitydomain.RunRunning, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			ws := id.New()
			svc := visibilitysvc.NewService(visibilitysvc.Deps{
				Repo: visibilityrepo.NewInMemory(), Tx: &db.MemTxManager{}, Jobs: &jobs{},
				Asker: func(context.Context) visibilitysvc.Asker { return &fakeAsker{} },
				Search: func(context.Context, uuid.UUID) visibilitysvc.Searcher {
					if !tc.wallet {
						return nil
					}
					return tc.searcher
				},
				Known: func(context.Context, uuid.UUID) visibilitysvc.Context {
					return visibilitysvc.Context{Country: tc.country, Language: "tr"}
				},
			})
			if _, err := svc.SaveSettings(ctx, ws, visibilitydomain.Settings{Brand: visibilitydomain.Brand{Name: "Acme", Domain: "acme.com"},
				Models: []string{engine}, MonthlyCap: 10}); err != nil {
				t.Fatal(err)
			}
			if _, err := svc.AddPrompt(ctx, ws, "best team tool?"); err != nil {
				t.Fatal(err)
			}
			run, err := svc.StartRun(ctx, ws, "manual")
			if err != nil {
				t.Fatal(err)
			}
			err = svc.RunCheck(ctx, visibilitysvc.RunPayload{WorkspaceID: ws, RunID: run.ID})
			if !errors.Is(err, tc.wantErr) || (tc.wantErr == nil && err != nil) {
				t.Fatalf("RunCheck = %v", err)
			}
			rep, err := svc.Report(ctx, ws, run.ID)
			if err != nil || rep.Run.Status != tc.wantStatus || rep.Run.Failed != tc.wantFailed {
				t.Fatalf("run = %+v %v", rep.Run, err)
			}
			if tc.wantMention > 0 {
				if rep.Run.Cost != 0.0042 || rep.Models[0].Mentioned != 1 || rep.Models[0].Cited != 1 || tc.searcher.markets[0] != (dataforseo.Market{LocationCode: 2792, LanguageCode: "tr"}) {
					t.Fatalf("report = %+v market %+v", rep, tc.searcher.markets)
				}
			}
			if tc.wantErr != nil {
				// The retry resumes: the same request ID, so the wallet pays once.
				if err := svc.RunCheck(ctx, visibilitysvc.RunPayload{WorkspaceID: ws, RunID: run.ID}); err != nil {
					t.Fatal(err)
				}
				if len(tc.searcher.requests) != 2 || tc.searcher.requests[0] != tc.searcher.requests[1] {
					t.Fatalf("requests = %v", tc.searcher.requests)
				}
			}
		})
	}
}

// A check is ready when any configured model can be asked: OpenRouter models
// need a key, o11 engines a funded wallet.
func TestReady(t *testing.T) {
	tests := []struct {
		name               string
		models             []string // nil: no profile yet
		openRouter, wallet bool
		want               bool
	}{
		{"no profile, key", nil, true, false, true},
		{"no profile, only a wallet", nil, false, true, false},
		{"openrouter model, key", []string{"perplexity/sonar"}, true, false, true},
		{"openrouter model, no key", []string{"perplexity/sonar"}, false, true, false},
		{"o11 engine, wallet only", []string{"o11/chatgpt-search"}, false, true, true},
		{"o11 engine, key only", []string{"o11/chatgpt-search"}, true, false, false},
		{"mixed, wallet only", []string{"perplexity/sonar", "o11/gemini-search"}, false, true, true},
		{"mixed, neither", []string{"perplexity/sonar", "o11/gemini-search"}, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			ws := id.New()
			svc := visibilitysvc.NewService(visibilitysvc.Deps{
				Repo: visibilityrepo.NewInMemory(), Tx: &db.MemTxManager{}, Jobs: &jobs{},
				Asker: func(context.Context) visibilitysvc.Asker { return readyAsker(tc.openRouter) },
				Search: func(context.Context, uuid.UUID) visibilitysvc.Searcher {
					if !tc.wallet {
						return nil
					}
					return &fakeSearcher{}
				},
			})
			if tc.models != nil {
				if _, err := svc.SaveSettings(ctx, ws, visibilitydomain.Settings{Brand: visibilitydomain.Brand{Name: "Acme", Domain: "acme.com"},
					Models: tc.models, MonthlyCap: 10}); err != nil {
					t.Fatal(err)
				}
			}
			o, err := svc.Overview(ctx, ws)
			if err != nil || o.Ready != tc.want {
				t.Fatalf("ready = %v, want %v (%v)", o.Ready, tc.want, err)
			}
		})
	}
}

type readyAsker bool

func (r readyAsker) Enabled() bool { return bool(r) }
func (readyAsker) Ask(context.Context, string, string) (openrouter.Answer, error) {
	return openrouter.Answer{}, errors.New("not asked")
}

// busySearcher answers like o11's engines: each call takes a while. It
// counts the calls in flight, and holds each one until `meet` calls are in
// flight together (or gives up after a second, as a sequential check would
// make it).
type busySearcher struct {
	meet int
	mu   sync.Mutex
	// pendingFor makes the first call for a prompt answer "still working".
	pendingFor map[string]bool
	inFlight   int
	maxSeen    int
	calls      int
	requests   map[uuid.UUID]int
	together   chan struct{}
	once       sync.Once
}

func (b *busySearcher) Search(_ context.Context, request uuid.UUID, engine, prompt string, _ dataforseo.Market) (researchsvc.Answer, error) {
	b.mu.Lock()
	if b.requests == nil {
		b.requests = map[uuid.UUID]int{}
		b.together = make(chan struct{})
	}
	b.calls++
	b.requests[request]++
	b.inFlight++
	b.maxSeen = max(b.maxSeen, b.inFlight)
	if b.inFlight >= b.meet {
		b.once.Do(func() { close(b.together) })
	}
	pending := b.pendingFor[prompt]
	delete(b.pendingFor, prompt)
	b.mu.Unlock()
	select {
	case <-b.together:
	case <-time.After(time.Second):
	}
	b.mu.Lock()
	b.inFlight--
	b.mu.Unlock()
	if pending {
		return researchsvc.Answer{}, researchsvc.ErrPending
	}
	return researchsvc.Answer{Text: "Acme is a good pick, says " + engine, Citations: []string{"https://acme.com/"}, Cost: 0.0042}, nil
}

func parallelCheck(t *testing.T, searcher *busySearcher, prompts, monthlyCap int) (*visibilitysvc.Service, uuid.UUID, visibilitysvc.RunPayload) {
	t.Helper()
	ctx := context.Background()
	ws := id.New()
	svc := visibilitysvc.NewService(visibilitysvc.Deps{
		Repo: visibilityrepo.NewInMemory(), Tx: &db.MemTxManager{}, Jobs: &jobs{},
		Asker:  func(context.Context) visibilitysvc.Asker { return &fakeAsker{} },
		Search: func(context.Context, uuid.UUID) visibilitysvc.Searcher { return searcher },
		Known: func(context.Context, uuid.UUID) visibilitysvc.Context {
			return visibilitysvc.Context{Country: "tr", Language: "tr"}
		},
	})
	save := func(limit int) {
		if _, err := svc.SaveSettings(ctx, ws, visibilitydomain.Settings{Brand: visibilitydomain.Brand{Name: "Acme", Domain: "acme.com"},
			Models: []string{"o11/chatgpt-search"}, MonthlyCap: limit}); err != nil {
			t.Fatal(err)
		}
	}
	save(100)
	for i := range prompts {
		if _, err := svc.AddPrompt(ctx, ws, fmt.Sprintf("question %d?", i)); err != nil {
			t.Fatal(err)
		}
	}
	run, err := svc.StartRun(ctx, ws, "manual")
	if err != nil {
		t.Fatal(err)
	}
	save(monthlyCap)
	return svc, ws, visibilitysvc.RunPayload{WorkspaceID: ws, RunID: run.ID}
}

// A check asks several questions at once, a few at a time: with calls that
// take half a minute each, asking one by one would make a check last
// minutes.
func TestCheckAsksSeveralCallsAtOnce(t *testing.T) {
	s := &busySearcher{meet: 3}
	svc, ws, payload := parallelCheck(t, s, 12, 100)
	started := time.Now()
	if err := svc.RunCheck(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	if took := time.Since(started); took > 800*time.Millisecond {
		t.Fatalf("took %v: the calls waited for each other one by one", took)
	}
	if s.maxSeen < 3 || s.maxSeen > 5 || s.calls != 12 {
		t.Fatalf("most in flight = %d (want 3 to 5), calls = %d (want 12)", s.maxSeen, s.calls)
	}
	rep, _ := svc.Report(context.Background(), ws, payload.RunID)
	if rep.Run.Status != visibilitydomain.RunDone || rep.Run.Done != 12 || len(rep.Answers) != 12 || rep.Run.Cost < 0.0503 || rep.Run.Cost > 0.0505 {
		t.Fatalf("run = %+v, %d answers", rep.Run, len(rep.Answers))
	}
}

// Side by side, the calls still stop at the month's cap, to the call.
func TestParallelCallsStopAtTheCap(t *testing.T) {
	s := &busySearcher{meet: 1}
	svc, ws, payload := parallelCheck(t, s, 12, 7)
	if err := svc.RunCheck(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	rep, _ := svc.Report(context.Background(), ws, payload.RunID)
	if s.calls != 7 || rep.Run.Status != visibilitydomain.RunCapped || len(rep.Answers) != 7 {
		t.Fatalf("calls = %d, run = %+v, %d answers", s.calls, rep.Run, len(rep.Answers))
	}
}

// A call o11 is still working on does not hold the others back: they are
// kept, and the retry resumes only that one, under the same request.
func TestPendingCallDoesNotHoldBackTheRest(t *testing.T) {
	s := &busySearcher{meet: 1, pendingFor: map[string]bool{"question 3?": true}}
	svc, ws, payload := parallelCheck(t, s, 6, 100)
	ctx := context.Background()
	if err := svc.RunCheck(ctx, payload); !errors.Is(err, researchsvc.ErrPending) {
		t.Fatalf("first attempt = %v, want the pending call to retry", err)
	}
	if rep, _ := svc.Report(ctx, ws, payload.RunID); len(rep.Answers) != 5 || rep.Run.Done != 5 {
		t.Fatalf("after the first attempt: %+v, %d answers", rep.Run, len(rep.Answers))
	}
	if err := svc.RunCheck(ctx, payload); err != nil {
		t.Fatal(err)
	}
	rep, _ := svc.Report(ctx, ws, payload.RunID)
	if rep.Run.Status != visibilitydomain.RunDone || len(rep.Answers) != 6 || s.calls != 7 {
		t.Fatalf("run = %+v, %d answers, %d calls (want 6 answers and 7 calls)", rep.Run, len(rep.Answers), s.calls)
	}
	again := 0
	for _, n := range s.requests {
		if n == 2 {
			again++
		}
	}
	if again != 1 {
		t.Fatalf("%d requests were asked twice, want only the pending one: %v", again, s.requests)
	}
}
