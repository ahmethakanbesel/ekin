package conversion_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/posthog"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	conversionrepo "github.com/ahmethakanbesel/ekin/internal/repository/conversion/v1"
	conversionsvc "github.com/ahmethakanbesel/ekin/internal/service/conversion/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

// fakePostHog answers the three statement kinds a sync runs.
type fakePostHog struct {
	mu         sync.Mutex
	statements []string
	keys       []string
	fail       error // returned for every statement
	noSession  bool  // rejects session attribution with a 400
	full       bool  // every result reaches the row cap
}

func cell(v any) json.RawMessage { b, _ := json.Marshal(v); return b }

func row(day, path, ref, utm, event string, n int) []json.RawMessage {
	return []json.RawMessage{cell(day), cell(path), cell(ref), cell(utm), cell(event), cell(n)}
}

func (f *fakePostHog) query(_ string, stmt string) (posthog.Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statements = append(f.statements, stmt)
	if f.fail != nil {
		return posthog.Result{}, f.fail
	}
	// PostHog refuses OFFSET on queries made with a personal API key.
	if strings.Contains(stmt, "OFFSET") {
		return posthog.Result{}, &posthog.Error{Status: 400, Detail: "OFFSET is not supported on queries made with a personal API key"}
	}
	if f.full {
		rows := make([][]json.RawMessage, 10000)
		for i := range rows {
			rows[i] = row("2026-12-10", "/p", "", "", "$pageview", 1)
		}
		return posthog.Result{Rows: rows}, nil
	}
	if f.noSession && strings.Contains(stmt, "session.$entry") {
		return posthog.Result{}, &posthog.Error{Status: 400, Detail: "unknown field session.$entry_referring_domain"}
	}
	var rows [][]json.RawMessage
	switch {
	case strings.Contains(stmt, "'$session' AS kind"): // sessions per channel
		rows = [][]json.RawMessage{
			row("2026-12-10", "*", "chatgpt.com", "", "$session", 10),
			row("2026-12-10", "*", "www.google.com", "", "$session", 100),
			row("2026-12-11", "*", "", "", "$session", 20),
		}
	case strings.Contains(stmt, "'*' AS path"): // goals per channel
		rows = [][]json.RawMessage{
			row("2026-12-10", "*", "chatgpt.com", "", "signup", 2),
			row("2026-12-10", "*", "www.google.com", "", "signup", 3),
		}
	default: // page views and goals per page
		rows = [][]json.RawMessage{
			row("2026-12-10", "/blog/a/", "chatgpt.com", "", "$pageview", 14),
			row("2026-12-10", "/blog/a", "chatgpt.com", "", "signup", 2), // the same page, spelled differently
			row("2026-12-10", "/blog/a", "www.google.com", "", "$pageview", 120),
			row("2026-12-11", "/pricing", "", "", "$pageview", 25),
		}
	}
	return posthog.Result{Rows: rows}, nil
}

type querier struct {
	f              *fakePostHog
	region, projID string
}

func (q querier) Query(_ context.Context, stmt string) (posthog.Result, error) {
	return q.f.query(q.region+"/"+q.projID, stmt)
}

type jobs struct{ specs []jobdomain.Spec }

func (j *jobs) Enqueue(_ context.Context, s jobdomain.Spec) (*jobdomain.Job, bool, error) {
	j.specs = append(j.specs, s)
	return nil, true, nil
}

type fixture struct {
	svc  *conversionsvc.Service
	repo conversionrepo.Repository
	ph   *fakePostHog
	jobs *jobs
	ws   uuid.UUID
	box  *secretbox.Box
	now  *time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	box, err := secretbox.New([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	f := fixture{repo: conversionrepo.NewInMemory(), ph: &fakePostHog{}, jobs: &jobs{}, ws: id.New(), box: box, now: &now}
	f.svc = conversionsvc.NewService(conversionsvc.Deps{
		Repo: f.repo, Tx: &db.MemTxManager{}, Box: box, Jobs: f.jobs,
		Client: func(region, project, key string) conversionsvc.Querier {
			f.ph.keys = append(f.ph.keys, key)
			return querier{f.ph, region, project}
		},
		Site: func(context.Context, uuid.UUID) (string, bool) { return "https://www.acme.com/", true },
	}).WithClock(func() time.Time { return *f.now })
	return f
}

func (f fixture) connect(t *testing.T) {
	t.Helper()
	if _, err := f.svc.Save(context.Background(), f.ws, id.New(), conversionsvc.Input{Region: "EU", ProjectID: " 123 ", APIKey: "phx_secret", Goals: []string{"signup", "signup"}}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) sync(t *testing.T) error {
	t.Helper()
	return f.svc.RunSync(context.Background(), conversionsvc.SyncPayload{WorkspaceID: f.ws})
}

func TestSaveVerifiesBeforeStoring(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	f.ph.fail = &posthog.Error{Status: 403, Detail: "API key missing the query:read scope"}
	_, err := f.svc.Save(ctx, f.ws, id.New(), conversionsvc.Input{Region: "eu", ProjectID: "123", APIKey: "phx_bad"})
	if !apperror.Is(err, apperror.ValidationFailed) || !strings.Contains(err.Error(), "query:read") {
		t.Fatalf("refused key: %v", err)
	}
	if st, _ := f.svc.Status(ctx, f.ws); st.Connected || len(f.jobs.specs) != 0 {
		t.Fatalf("a refused key was stored: %+v", st)
	}
	f.ph.fail = errors.New("connection reset")
	if _, err = f.svc.Save(ctx, f.ws, id.New(), conversionsvc.Input{Region: "eu", ProjectID: "123", APIKey: "k"}); !apperror.Is(err, apperror.ProviderUnavailable) {
		t.Fatalf("network failure: %v", err)
	}
	f.ph.fail = nil

	for name, in := range map[string]conversionsvc.Input{
		"no key":      {Region: "eu", ProjectID: "123"},
		"bad region":  {Region: "asia", ProjectID: "123", APIKey: "k"},
		"bad project": {Region: "eu", ProjectID: "x1", APIKey: "k"},
		"bad goal":    {Region: "eu", ProjectID: "123", APIKey: "k", Goals: []string{"a'b"}},
	} {
		if _, err := f.svc.Save(ctx, f.ws, id.New(), in); !apperror.Is(err, apperror.ValidationFailed) {
			t.Errorf("%s: %v", name, err)
		}
	}
	before := len(f.ph.statements)
	f.connect(t)
	st, _ := f.svc.Status(ctx, f.ws)
	if !st.Connected || st.Region != "eu" || st.ProjectID != "123" || len(st.Goals) != 1 || len(f.jobs.specs) != 1 || len(f.ph.statements) == before {
		t.Fatalf("status %+v, jobs %d", st, len(f.jobs.specs))
	}
	c, _ := f.repo.Connection(ctx, f.ws)
	if strings.Contains(c.SealedKey(), "phx_secret") {
		t.Fatal("the key is stored in clear")
	}

	// Changing goals keeps the stored key; a new project asks for the counts again.
	if _, err := f.svc.Save(ctx, f.ws, id.New(), conversionsvc.Input{Region: "eu", ProjectID: "123", Goals: []string{"purchase"}}); err != nil {
		t.Fatal(err)
	}
	if f.ph.keys[len(f.ph.keys)-1] != "phx_secret" {
		t.Fatalf("the stored key was not reused: %v", f.ph.keys)
	}
}

func TestSyncAndOverview(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.connect(t)
	f.ph.statements = nil // keep the sync's own statements
	if err := f.sync(t); err != nil {
		t.Fatal(err)
	}
	st, _ := f.svc.Status(ctx, f.ws)
	if !st.SyncedThrough.Equal(time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)) || st.LastError != "" {
		t.Fatalf("status %+v", st)
	}
	var window string
	for _, s := range f.ph.statements {
		if strings.Contains(s, "FROM events") {
			window = s
			break
		}
	}
	if !strings.Contains(window, "toDateTime('2026-09-19 00:00:00')") || !strings.Contains(window, "toDateTime('2026-12-18 00:00:00')") || !strings.Contains(window, "event IN ('$pageview', 'signup')") {
		t.Fatalf("window or events wrong: %s", window)
	}

	o, err := f.svc.Overview(ctx, f.ws, 28, 10)
	if err != nil || !o.Connected || o.Goals[0] != "signup" {
		t.Fatalf("%+v %v", o, err)
	}
	// Channels are summed from sessions, not page views.
	if len(o.Channels) != 3 || o.Channels[0].Key != "google" || o.Channels[0].Sessions != 100 || o.Channels[0].Conversions("signup") != 3 {
		t.Fatalf("channels %+v", o.Channels)
	}
	if o.AI.Sessions != 10 || o.AI.Conversions("signup") != 2 || o.AI.Rate("signup") != 0.2 {
		t.Fatalf("ai %+v rate %v", o.AI, o.AI.Rate("signup"))
	}
	// Pages sum views per page (the two spellings merged); the whole-site rows are not pages.
	if len(o.Pages) != 2 || o.Pages[0].Key != "/blog/a" || o.Pages[0].Views != 134 || o.Pages[0].Conversions("signup") != 2 || o.Pages[1].Key != "/pricing" {
		t.Fatalf("pages %+v", o.Pages)
	}
	got, err := f.svc.Pages(ctx, f.ws, []string{"https://acme.com/blog/a/?utm_source=x", "/missing"}, 28)
	if err != nil || len(got) != 1 || got[0].Key != "/blog/a" || got[0].Views != 134 {
		t.Fatalf("pages %+v %v", got, err)
	}
	if top, _ := f.svc.Overview(ctx, f.ws, 28, 1); len(top.Pages) != 1 {
		t.Fatalf("top 1 = %d", len(top.Pages))
	}
	if none, err := f.svc.Overview(ctx, id.New(), 28, 10); err != nil || none.Connected {
		t.Fatalf("an unconnected workspace: %+v %v", none, err)
	}

	// A second sync fetches only the settling days and what is new.
	*f.now = f.now.Add(48 * time.Hour)
	f.ph.statements = nil
	if err := f.sync(t); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.ph.statements[0], "toDateTime('2026-12-15 00:00:00')") {
		t.Fatalf("second window: %s", f.ph.statements[0])
	}
}

func TestSyncFallsBackToEventReferrers(t *testing.T) {
	f := newFixture(t)
	f.ph.noSession = true
	f.connect(t) // verification itself falls back
	if err := f.sync(t); err != nil {
		t.Fatal(err)
	}
	last := f.ph.statements[len(f.ph.statements)-1]
	if !strings.Contains(last, "properties.$referring_domain") || strings.Contains(last, "session.$entry") {
		t.Fatalf("not the fallback: %s", last)
	}
	if o, _ := f.svc.Overview(context.Background(), f.ws, 28, 5); o.AI.Sessions != 10 {
		t.Fatalf("the fallback's rows were not stored: %+v", o.AI)
	}
}

func TestSyncFailures(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.connect(t)

	f.ph.fail = &posthog.Error{Status: 401, Detail: "invalid key"}
	err := f.sync(t)
	if !errors.Is(err, jobdomain.ErrPermanent) {
		t.Fatalf("a refused key must end the job: %v", err)
	}
	if st, _ := f.svc.Status(ctx, f.ws); !strings.Contains(st.LastError, "invalid key") {
		t.Fatalf("the failure is not recorded: %+v", st)
	}

	f.ph.fail = &posthog.Error{Status: 429, Detail: "slow down"}
	if err := f.sync(t); err == nil || errors.Is(err, jobdomain.ErrPermanent) {
		t.Fatalf("rate limiting must be retried: %v", err)
	}
	f.ph.fail = &posthog.Error{Status: 502, Detail: "bad gateway"}
	if err := f.sync(t); err == nil || errors.Is(err, jobdomain.ErrPermanent) {
		t.Fatalf("a server error must be retried: %v", err)
	}

	f.ph.fail = nil
	if err := f.svc.Disconnect(ctx, f.ws); err != nil {
		t.Fatal(err)
	}
	if err := f.sync(t); !errors.Is(err, jobdomain.ErrPermanent) {
		t.Fatalf("a disconnected workspace's job must end: %v", err)
	}
	if st, _ := f.svc.Status(ctx, f.ws); st.Connected {
		t.Fatal("still connected")
	}
}

func TestTriggerDue(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.connect(t)
	f.jobs.specs = nil
	if n, err := f.svc.TriggerDue(ctx); err != nil || n != 1 || f.jobs.specs[0].Kind != conversionsvc.KindSync {
		t.Fatalf("a never-synced connection is due: %d %v", n, err)
	}
	if err := f.sync(t); err != nil {
		t.Fatal(err)
	}
	if n, _ := f.svc.TriggerDue(ctx); n != 0 {
		t.Fatalf("just synced, yet due: %d", n)
	}
	*f.now = f.now.Add(conversiondomain.SyncEvery)
	if n, _ := f.svc.TriggerDue(ctx); n != 1 {
		t.Fatalf("a day later: %d", n)
	}
}

func TestSyncNeverPagesWithOffset(t *testing.T) {
	f := newFixture(t)
	f.connect(t)
	f.ph.statements = nil
	if err := f.sync(t); err != nil {
		t.Fatal(err)
	}
	for _, s := range f.ph.statements {
		if strings.Contains(s, "OFFSET") || !strings.Contains(s, "LIMIT 10000") {
			t.Fatalf("statement must be capped without OFFSET: %s", s)
		}
	}
}

func TestSyncSplitsFullResultsByDay(t *testing.T) {
	f := newFixture(t)
	f.connect(t)
	f.ph.statements = nil
	f.ph.full = true
	err := f.sync(t)
	if err == nil || !strings.Contains(err.Error(), "rows for") {
		t.Fatalf("a day that still fills the cap must fail, got %v", err)
	}
	// The window was halved until a single day, so several narrower statements ran.
	if len(f.ph.statements) < 4 {
		t.Fatalf("expected the window to be split, ran %d statements", len(f.ph.statements))
	}
}

func TestPerformanceComparesBeforeAndSince(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.connect(t)
	if err := f.sync(t); err != nil { // synced through 2026-12-17
		t.Fatal(err)
	}
	day := func(d int) time.Time { return time.Date(2026, 12, d, 15, 30, 0, 0, time.UTC) }
	tests := []struct {
		name                       string
		page                       string
		at                         time.Time
		beforeViews, afterViews    int
		beforeSignups, afterSignup int
		afterDays                  int
	}{
		{name: "live before the traffic", page: "https://www.acme.com/blog/a/", at: day(10), afterViews: 134, afterSignup: 2, afterDays: 8},
		{name: "live after the traffic", page: "https://www.acme.com/blog/a", at: day(12), beforeViews: 134, beforeSignups: 2, afterDays: 6},
		{name: "a trailing slash and another page", page: "https://www.acme.com/pricing/", at: day(11), afterViews: 25, afterDays: 7},
		{name: "live on the last synced day", page: "https://www.acme.com/pricing", at: day(17), beforeViews: 25, afterDays: 1},
		{name: "live after the last synced day", page: "https://www.acme.com/pricing", at: day(18), beforeViews: 25, afterDays: 0},
		{name: "a page with no traffic", page: "https://www.acme.com/new", at: day(11), afterDays: 7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := f.svc.Performance(ctx, f.ws, []conversionsvc.Published{{URL: tt.page, At: tt.at}})
			if err != nil || len(got) != 1 {
				t.Fatalf("%+v %v", got, err)
			}
			p := got[0]
			if p.Before.Views != tt.beforeViews || p.After.Views != tt.afterViews ||
				p.Before.Conversions("signup") != tt.beforeSignups || p.After.Conversions("signup") != tt.afterSignup ||
				p.AfterDays != tt.afterDays || p.BeforeDays != conversionsvc.CompareWindow {
				t.Fatalf("%+v", p)
			}
		})
	}
	if none, err := f.svc.Performance(ctx, id.New(), []conversionsvc.Published{{URL: "https://www.acme.com/", At: day(10)}}); err != nil || none != nil {
		t.Fatalf("an unconnected workspace: %+v %v", none, err)
	}
}
