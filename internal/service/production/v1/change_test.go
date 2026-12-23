package production_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/claude"
	"github.com/ahmethakanbesel/ekin/internal/agenttool"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	seodomain "github.com/ahmethakanbesel/ekin/internal/domain/seo/v1"
	sitedomain "github.com/ahmethakanbesel/ekin/internal/domain/site/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
	siterepo "github.com/ahmethakanbesel/ekin/internal/repository/site/v1"
	pipelinesvc "github.com/ahmethakanbesel/ekin/internal/service/pipeline/v1"
	production "github.com/ahmethakanbesel/ekin/internal/service/production/v1"
	seosvc "github.com/ahmethakanbesel/ekin/internal/service/seo/v1"
	sitesvc "github.com/ahmethakanbesel/ekin/internal/service/site/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

// changeLog records what change drafts found and did.
var changeLog struct {
	mu   sync.Mutex
	seen []string // about.html as each draft found it
}

// change plays the agent on a change: it edits repo/about.html (adding
// a line per round), runs the build tool as told, and writes a summary.
func (a *fakeAgent) change(ctx context.Context, req claude.Request) (claude.Result, error) {
	about := filepath.Join(req.Dir, agenttool.RepoDir, "about.html")
	before, _ := os.ReadFile(about) //nolint:gosec // the test's work dir
	changeLog.mu.Lock()
	changeLog.seen = append(changeLog.seen, string(before))
	changeLog.mu.Unlock()
	if err := os.WriteFile(about, append(before, []byte("<meta name=\"description\" content=\"About us\">\n"+a.changeExtra)...), 0o600); err != nil {
		return claude.Result{}, err
	}
	_ = os.WriteFile(filepath.Join(req.Dir, agenttool.SummaryFile), []byte("Added the description. Fixes finding 1."), 0o600)
	env := agenttool.Env{Dir: req.Dir, Stdout: io.Discard, Stderr: io.Discard, Spec: toolSpec(req)}
	_ = agenttool.Run(ctx, env, []string{"build"})
	return claude.Result{SessionID: "change-session", Text: "Added the description."}, nil
}

// fakeRepos copies a two-page site.
type fakeRepos struct{ snapshots *int }

func (r fakeRepos) Snapshot(_ context.Context, _ uuid.UUID, dest string) (production.ChangeBase, error) {
	*r.snapshots++
	return production.ChangeBase{Source: "github", Repo: "o/site", Branch: "main", SHA: "abc123"}, writeSite(dest)
}

func (r fakeRepos) SnapshotAt(_ context.Context, _ uuid.UUID, base production.ChangeBase, dest string) error {
	if base.SHA != "abc123" {
		return os.ErrNotExist
	}
	*r.snapshots++
	return writeSite(dest)
}

func writeSite(dest string) error {
	for name, body := range map[string]string{"index.html": "<title>Home</title>\n", "about.html": "<title>About</title>\n"} {
		if err := os.WriteFile(filepath.Join(dest, name), []byte(body), 0o600); err != nil {
			return err
		}
	}
	return nil
}

type changeFixture struct {
	fixture
	sites     *sitesvc.Service
	siteRepo  *siterepo.InMemory
	svc       *production.Service
	host      func() *production.Service
	snapshots *int
	findings  map[sitedomain.Rule]*sitedomain.Finding
}

func newChangeFixture(t *testing.T, build string) changeFixture {
	t.Helper()
	ctx := context.Background()
	f := newFixture(t)
	repo := siterepo.NewInMemory()
	sites := sitesvc.NewService(repo, &db.MemTxManager{}, nil, nil, sitesvc.Config{}, slog.New(slog.DiscardHandler))
	site, err := sitedomain.New(f.ws, sitedomain.Settings{URL: "https://example.com", Schedule: sitedomain.ScheduleOff, Build: build}, id.New(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.PutSite(ctx, site); err != nil {
		t.Fatal(err)
	}
	raised := []sitedomain.Raised{
		{Rule: sitedomain.RuleDescMissing, URL: "https://example.com/about"},
		{Rule: sitedomain.RuleDescMissing, URL: "https://example.com/team"},
		{Rule: sitedomain.RuleTitleMissing, URL: "https://example.com/blank", Evidence: []string{"no <title>"}},
	}
	all := sitedomain.Reconcile(nil, raised, f.ws, id.New(), id.New, time.Now())
	if err := repo.PutFindings(ctx, all); err != nil {
		t.Fatal(err)
	}
	_ = repo.ReplacePages(ctx, f.ws, []sitedomain.Page{{URL: "https://example.com/about", Status: 200, Title: "About"}})
	n := 0
	host := func() *production.Service {
		svc := f.hostWith(func(d *production.Deps) { d.Sites, d.Repos = sites, fakeRepos{snapshots: &n} })
		return svc.AddPublisher(fakePublisher{kind: pipelinedomain.KindChange})
	}
	cf := changeFixture{fixture: f, sites: sites, siteRepo: repo, svc: host(), host: host, snapshots: &n,
		findings: map[sitedomain.Rule]*sitedomain.Finding{}}
	for _, x := range all {
		if x.URL() != "https://example.com/team" {
			cf.findings[x.Rule()] = x
		}
	}
	return cf
}

func (cf changeFixture) claimedBy(t *testing.T, r sitedomain.Rule) uuid.UUID {
	t.Helper()
	got, err := cf.siteRepo.Finding(context.Background(), cf.ws, cf.findings[r].ID())
	if err != nil {
		t.Fatal(err)
	}
	return got.ClaimedBy()
}

func TestChangeFromFindingsToPublication(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "grep -q title about.html")
	desc := cf.findings[sitedomain.RuleDescMissing]
	st, err := cf.svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{FindingIDs: []uuid.UUID{desc.ID()}, Instructions: "Keep it short."})
	if err != nil {
		t.Fatal(err)
	}
	if st.Idea().Title != "Add missing meta descriptions" || !st.Lead().IsChange() || cf.claimedBy(t, sitedomain.RuleDescMissing) != st.ID() {
		t.Fatalf("change story %q, claimed by %v", st.Idea().Title, cf.claimedBy(t, sitedomain.RuleDescMissing))
	}
	cf.drainOn(t, cf.svc)

	got, _ := cf.svc.Get(ctx, cf.ws, st.ID())
	d := got.Lead()
	if d.Status() != storydomain.StatusReview || d.Revision() != 1 {
		t.Fatalf("after the draft: %s r%d (%s)", d.Status(), d.Revision(), d.Failure())
	}
	req := cf.agent.prompts[len(cf.agent.prompts)-1]
	allowed := strings.Join(req.Allowed, ",")
	if !strings.Contains(allowed, "Bash(ekin tool build)") || !strings.Contains(allowed, "Bash(ekin tool diff)") ||
		!strings.Contains(allowed, "Bash(ekin tool run:*)") || strings.Contains(allowed, "tool:*") {
		t.Fatalf("change agent may run %s", allowed)
	}
	brief, _ := os.ReadFile(filepath.Join(req.Dir, "BRIEF.md"))
	for _, want := range []string{"o/site, branch main at abc123", "Add missing meta descriptions", "https://example.com/about", "Keep it short.", `title "About"`} {
		if !strings.Contains(string(brief), want) {
			t.Fatalf("brief lacks %q:\n%s", want, brief)
		}
	}
	revs, _ := cf.svc.Revisions(ctx, cf.ws, st.ID(), d.ID())
	for _, name := range []string{storydomain.ArtifactPatch, storydomain.ArtifactChange, storydomain.ArtifactChangeFiles, storydomain.ArtifactSummary, storydomain.ArtifactWorkdir} {
		if revs[0].Artifacts[name] == "" {
			t.Fatalf("revision 1 lacks %s: %v", name, revs[0].Artifacts)
		}
	}
	rc, _, _ := cf.svc.Artifact(ctx, cf.ws, st.ID(), d.ID(), 1, storydomain.ArtifactChange)
	var m production.ChangeManifest
	_ = json.NewDecoder(rc).Decode(&m)
	_ = rc.Close()
	if m.Base.SHA != "abc123" || len(m.Files) != 1 || m.Files[0].Path != "about.html" || m.Files[0].Additions != 1 || m.Build == nil || !m.Build.OK {
		t.Fatalf("manifest = %+v", m)
	}

	// Feedback resumes the session on the same copy, with the change so far.
	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Mention the team."}}, id.New(), time.Now())
	if _, err := cf.svc.RequestChanges(ctx, cf.ws, st.ID(), d.ID(), fb); err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, cf.svc)
	req = cf.agent.prompts[len(cf.agent.prompts)-1]
	if req.Resume != "change-session" || !strings.Contains(req.Prompt, "revision 1 of your change") {
		t.Fatalf("revision 2 request: resume %q, prompt %q", req.Resume, req.Prompt)
	}
	// Another host, without the work dir, rebuilds the copy from the base
	// commit and the last revision's patch.
	other := cf.host()
	if _, err := other.RequestChanges(ctx, cf.ws, st.ID(), d.ID(), fb); err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, other)
	changeLog.mu.Lock()
	seen := changeLog.seen[len(changeLog.seen)-1]
	changeLog.mu.Unlock()
	if strings.Count(seen, "description") != 2 || *cf.snapshots != 2 {
		t.Fatalf("the other host found about.html as %q after %d copies", seen, *cf.snapshots)
	}

	if _, err := cf.svc.Approve(ctx, cf.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, cf.svc)
	got, _ = cf.svc.Get(ctx, cf.ws, st.ID())
	if got.Lead().Status() != storydomain.StatusPublished {
		t.Fatalf("approved change is %s: %s", got.Lead().Status(), got.Lead().Failure())
	}
	// Its finding stays claimed until a crawl no longer raises it.
	if _, err := cf.svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{FindingIDs: []uuid.UUID{desc.ID()}}); !apperror.Is(err, apperror.Conflict) {
		t.Fatalf("a second change took a claimed finding: %v", err)
	}
}

func TestRejectedChangeReleasesItsFindings(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "")
	title := cf.findings[sitedomain.RuleTitleMissing]
	st, err := cf.svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{FindingIDs: []uuid.UUID{title.ID()}})
	if err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, cf.svc)
	if _, err := cf.svc.Reject(ctx, cf.ws, st.ID(), st.Lead().ID()); err != nil {
		t.Fatal(err)
	}
	if by := cf.claimedBy(t, sitedomain.RuleTitleMissing); by != uuid.Nil {
		t.Fatalf("rejected change still holds its finding: %v", by)
	}
	if _, err := cf.svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{}); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("an empty change request: %v", err)
	}
	prompt, err := cf.svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{Instructions: "Add a pricing comparison page against Acme\nwith a table."})
	if err != nil || prompt.Idea().Title != "Add a pricing comparison page against Acme" || len(prompt.Brief().Findings) != 0 {
		t.Fatalf("change from instructions: %v %q", err, prompt.Idea().Title)
	}
	if err := cf.svc.Delete(ctx, cf.ws, prompt.ID()); err != nil && !apperror.Is(err, apperror.Conflict) {
		t.Fatal(err)
	}
}

func TestChangeWhoseBuildFailsFails(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "echo 'error: broken layout' >&2; exit 2")
	st, err := cf.svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{Instructions: "Tidy the about page."})
	if err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, cf.svc)
	got, _ := cf.svc.Get(ctx, cf.ws, st.ID())
	if d := got.Lead(); d.Status() != storydomain.StatusFailed || !strings.Contains(d.Failure(), "broken layout") {
		t.Fatalf("a change whose build fails is %s: %q", d.Status(), d.Failure())
	}
	// The agent was told why, twice, before the draft failed.
	fixes := 0
	for _, p := range cf.agent.prompts {
		if strings.Contains(p.Prompt, "the build fails on these edits") {
			fixes++
		}
	}
	if fixes != 2 {
		t.Fatalf("the agent was asked to fix the build %d times", fixes)
	}
}

func TestFindingsPipelinePlansOneChangePerRule(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "")
	source, _ := pipelinedomain.NewFindingsSource("")
	p, err := cf.pipelines.Create(ctx, cf.ws, pipelinedomain.Definition{Name: "Fix the site", Language: pipelinedomain.English,
		Outputs: pipelinedomain.NewChangeOutputs(), Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cf.pipelines.RunNow(ctx, cf.ws, p.ID(), 3); err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, cf.svc)
	list, _, _ := cf.svc.List(ctx, cf.ws, production.Filter{})
	titles := map[string]int{}
	for _, st := range list {
		titles[st.Idea().Title] = len(st.Brief().Findings)
		if st.PipelineID() != p.ID() || st.Lead().Status() != storydomain.StatusReview {
			t.Fatalf("pipeline change %q: %s", st.Idea().Title, st.Lead().Status())
		}
	}
	// The most severe rule first (missing titles are errors), each rule
	// once, and no third story when nothing is left.
	if len(list) != 2 || titles["Add missing page titles"] != 1 || titles["Add missing meta descriptions (2 pages)"] != 2 {
		t.Fatalf("planned changes = %v", titles)
	}
}

func TestRefreshPipelineImprovesThePageThatTargetsTheKeyword(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "")
	about := sitesvc.Related{URL: "https://example.com/about", Title: "About", Words: 640, Targets: true, Leads: true}
	pages := map[string][]sitesvc.Related{
		"ruminasyon nedir":       {about},
		"ruminasyon belirtileri": {about},                                                                      // the same page: refreshed once per run
		"kaygı nedir":            {{URL: "https://example.com/blog/x", Title: "X", Words: 800, Targets: true}}, // holds its words, but the page is about something else
	}
	if _, err := cf.seo.Import(ctx, cf.ws, []seosvc.Item{
		{Keyword: "ruminasyon nedir", Language: "tr", Volume: 2400, Difficulty: -1, Note: "Search Console: shown 900 times at position 12, 3 clicks."},
		{Keyword: "ruminasyon belirtileri", Language: "tr", Volume: 300, Difficulty: -1},
		{Keyword: "kaygı nedir", Language: "tr", Volume: 9000, Difficulty: 20},
		{Keyword: "uyku hijyeni", Language: "tr", Volume: 800, Difficulty: 10},
	}, "manual"); err != nil {
		t.Fatal(err)
	}
	var asked []string
	n := 0
	svc := cf.hostWith(func(d *production.Deps) {
		d.Sites, d.Repos = cf.sites, fakeRepos{snapshots: &n}
		d.Related = func(_ context.Context, _ uuid.UUID, kw string, _ int) ([]sitesvc.Related, error) {
			return pages[kw], nil
		}
		d.SERP = func(_ context.Context, _ uuid.UUID, kw string) (map[string]string, error) {
			asked = append(asked, kw)
			return map[string]string{"serp.md": "# Search results\n1. **Rival**"}, nil
		}
	}).AddPublisher(fakePublisher{kind: pipelinedomain.KindChange})

	source, _ := pipelinedomain.NewRefreshSource("Keep the clinic's calm tone.")
	p, err := cf.pipelines.Create(ctx, cf.ws, pipelinedomain.Definition{Name: "Refresh", Language: pipelinedomain.Turkish,
		Outputs: pipelinedomain.NewChangeOutputs(), Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cf.pipelines.RunNow(ctx, cf.ws, p.ID(), 3); err != nil {
		t.Fatal(err)
	}
	cf.drainOn(t, svc)

	list, _, _ := svc.List(ctx, cf.ws, production.Filter{})
	if len(list) != 1 {
		t.Fatalf("%d changes planned; want the one page written for a keyword", len(list))
	}
	st := list[0]
	if st.Brief().Keyword != "ruminasyon nedir" || st.Brief().OpportunityID == uuid.Nil || st.Lead().Status() != storydomain.StatusReview {
		t.Fatalf("story %q keyword %q: %s", st.Idea().Title, st.Brief().Keyword, st.Lead().Status())
	}
	for _, want := range []string{"https://example.com/about", `"ruminasyon nedir"`, "shown 900 times at position 12", "calm tone"} {
		if !strings.Contains(st.Brief().Instructions, want) {
			t.Fatalf("instructions lack %q:\n%s", want, st.Brief().Instructions)
		}
	}
	// The agent reads the ranking pages, marked as untrusted.
	dir := cf.agent.prompts[len(cf.agent.prompts)-1].Dir
	brief, _ := os.ReadFile(filepath.Join(dir, "BRIEF.md"))
	serp, err := os.ReadFile(filepath.Join(dir, "sources", "serp.md"))
	if err != nil || !strings.Contains(string(serp), "**Rival**") ||
		!strings.Contains(string(brief), "sources/serp.md") || !strings.Contains(string(brief), "untrusted") || len(asked) != 1 {
		t.Fatalf("serp %q (%v), asked %v, brief:\n%s", serp, err, asked, brief)
	}
	// Only the keyword that was used is taken; the others stay for article pipelines.
	open, _, _ := cf.seo.List(ctx, cf.ws, seosvc.Filter{Statuses: []seodomain.Status{seodomain.StatusOpen}})
	var left []string
	for _, o := range open {
		left = append(left, o.Keyword)
	}
	slices.Sort(left)
	if strings.Join(left, ",") != "kaygı nedir,ruminasyon belirtileri,uyku hijyeni" {
		t.Fatalf("open keywords = %v", left)
	}

	// While the first change waits for review, the page is left alone: a second
	// change to it would conflict. Once it is rejected the page is free again.
	run := func() error {
		return svc.PlanRun(ctx, pipelinesvc.RunPayload{WorkspaceID: cf.ws, PipelineID: p.ID(), Trigger: "schedule", Count: 3})
	}
	if err := run(); err == nil || !strings.Contains(err.Error(), "no open keyword has a page that already targets it") {
		t.Fatalf("second run while the page awaits review = %v", err)
	}
	if list, _, _ = svc.List(ctx, cf.ws, production.Filter{}); len(list) != 1 {
		t.Fatalf("%d changes after the second run", len(list))
	}
	if _, err := svc.Reject(ctx, cf.ws, st.ID(), st.Lead().ID()); err != nil {
		t.Fatal(err)
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	list, _, _ = svc.List(ctx, cf.ws, production.Filter{})
	var keywords []string
	for _, x := range list {
		keywords = append(keywords, x.Brief().Keyword)
	}
	slices.Sort(keywords)
	if strings.Join(keywords, ",") != "ruminasyon belirtileri,ruminasyon nedir" {
		t.Fatalf("changes after the first was rejected = %v", keywords)
	}
}

func TestRefreshPipelineWithNothingToRefreshSaysSo(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "")
	if _, err := cf.seo.Import(ctx, cf.ws, []seosvc.Item{{Keyword: "uyku hijyeni", Language: "tr", Volume: 800, Difficulty: 10}}, "manual"); err != nil {
		t.Fatal(err)
	}
	n := 0
	svc := cf.hostWith(func(d *production.Deps) {
		d.Sites, d.Repos = cf.sites, fakeRepos{snapshots: &n}
		d.Related = func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) { return nil, nil }
	}).AddPublisher(fakePublisher{kind: pipelinedomain.KindChange})
	source, _ := pipelinedomain.NewRefreshSource("")
	p, _ := cf.pipelines.Create(ctx, cf.ws, pipelinedomain.Definition{Name: "Refresh", Language: pipelinedomain.Turkish,
		Outputs: pipelinedomain.NewChangeOutputs(), Source: source})
	err := svc.PlanRun(ctx, pipelinesvc.RunPayload{WorkspaceID: cf.ws, PipelineID: p.ID(), Trigger: "manual", Count: 1})
	if err == nil || !errors.Is(err, jobdomain.ErrSkipped) || errors.Is(err, jobdomain.ErrPermanent) || !strings.Contains(err.Error(), "no open keyword has a page that already targets it") {
		t.Fatalf("run = %v; want a skip that says why, not a failure", err)
	}
	if list, _, _ := svc.List(ctx, cf.ws, production.Filter{}); len(list) != 0 {
		t.Fatalf("%d changes for a keyword no page targets", len(list))
	}
	open, _, _ := cf.seo.List(ctx, cf.ws, seosvc.Filter{Statuses: []seodomain.Status{seodomain.StatusOpen}})
	if len(open) != 1 {
		t.Fatalf("the keyword was taken: %+v", open)
	}
}

func TestGuardrailsHoldBackScheduledRuns(t *testing.T) {
	keywords := []string{"ruminasyon nedir", "kaygı nedir", "uyku hijyeni nedir", "stres nedir"}
	tests := []struct {
		name       string
		guard      production.Guardrails
		trigger    string
		count      int
		wantFirst  int    // stories the first run starts
		secondHeld string // what the second run (a week-less moment later) says; "" if it goes ahead
	}{
		{"no limits", production.Guardrails{}, "schedule", 2, 2, ""},
		{"a person's run is never held back", production.Guardrails{MaxInReview: 1, MaxPerWeek: 1}, "manual", 3, 3, ""},
		{"scheduled run is cut to the week's room", production.Guardrails{MaxPerWeek: 2}, "schedule", 4, 2, "scheduled runs already started 2 stories"},
		{"drafts waiting for review hold the next run", production.Guardrails{MaxInReview: 2}, "schedule", 2, 2, "2 drafts are waiting for review"},
		{"room left under the review limit", production.Guardrails{MaxInReview: 3}, "schedule", 2, 2, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			cf := newChangeFixture(t, "")
			items := make([]seosvc.Item, len(keywords))
			for i, k := range keywords {
				items[i] = seosvc.Item{Keyword: k, Language: "tr", Volume: 1000 - i, Difficulty: -1}
			}
			if _, err := cf.seo.Import(ctx, cf.ws, items, "manual"); err != nil {
				t.Fatal(err)
			}
			n := 0
			now := time.Now()
			svc := cf.hostConfigured(func(c *production.Config) { c.Guardrails = tt.guard }, func(d *production.Deps) {
				d.Sites, d.Repos = cf.sites, fakeRepos{snapshots: &n}
				d.Related = func(_ context.Context, _ uuid.UUID, kw string, _ int) ([]sitesvc.Related, error) {
					return []sitesvc.Related{{URL: "https://example.com/" + strings.ReplaceAll(kw, " ", "-"), Title: kw, Words: 500, Targets: true, Leads: true}}, nil
				}
			}).AddPublisher(fakePublisher{kind: pipelinedomain.KindChange}).WithClock(func() time.Time { return now })
			source, _ := pipelinedomain.NewRefreshSource("")
			p, err := cf.pipelines.Create(ctx, cf.ws, pipelinedomain.Definition{Name: "Refresh", Language: pipelinedomain.Turkish,
				Outputs: pipelinedomain.NewChangeOutputs(), Source: source})
			if err != nil {
				t.Fatal(err)
			}
			run := func(trigger string, count int) error {
				return svc.PlanRun(ctx, pipelinesvc.RunPayload{WorkspaceID: cf.ws, PipelineID: p.ID(), Trigger: trigger, Count: count})
			}
			if err := run(tt.trigger, tt.count); err != nil {
				t.Fatal(err)
			}
			cf.drainOn(t, svc) // the drafts reach review
			if list, _, _ := svc.List(ctx, cf.ws, production.Filter{}); len(list) != tt.wantFirst {
				t.Fatalf("first run started %d stories; want %d", len(list), tt.wantFirst)
			}
			err = run(tt.trigger, 1)
			switch {
			case tt.secondHeld == "" && err != nil:
				t.Fatalf("second run = %v; want it to go ahead", err)
			case tt.secondHeld != "" && (err == nil || !errors.Is(err, jobdomain.ErrPermanent) || !strings.Contains(err.Error(), tt.secondHeld)):
				t.Fatalf("second run = %v; want held back (%q)", err, tt.secondHeld)
			}
			if tt.secondHeld != "" && tt.guard.MaxPerWeek > 0 {
				now = now.AddDate(0, 0, 8) // the week has passed
				if err := run(tt.trigger, 1); err != nil {
					t.Fatalf("run after the week = %v", err)
				}
			}
		})
	}
}

func TestChangeLinksAreCheckedForTheReviewer(t *testing.T) {
	tests := []struct {
		name    string
		extra   string
		want    []string
		wantNot []string
	}{
		{name: "a change with no new links has only the agent's notes", extra: "", wantNot: []string{"Ekin's checks"}},
		{name: "a link to a crawled page is fine", extra: `<a href="/about">About</a>` + "\n", wantNot: []string{"Ekin's checks"}},
		{name: "a link to a page the crawl does not know", extra: `<a href="/nowhere/">x</a>` + "\n",
			want: []string{"Ekin's checks:\n- Links to /nowhere/, which is not a page in the latest crawl"}},
		{name: "a link to a page that redirects or fails", extra: `<a href="/old/">x</a> <a href="/broken">y</a>` + "\n",
			want: []string{"Links to /old/, which redirects to https://example.com/new/", "Links to /broken, which the latest crawl could not load (HTTP 404)"}},
		{name: "new external links are named, and one that fails says so", extra: `<a href="https://ok.example/x">a</a> <a href="https://gone.example/y">b</a>` + "\n",
			want: []string{"Adds a link to ok.example/x that the page did not have", "Adds a link to gone.example/y, which does not load (HTTP 404)"}},
		{name: "an asset is not a page", extra: `<img src="/images/a.png">` + "\n", wantNot: []string{"Ekin's checks"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			cf := newChangeFixture(t, "")
			cf.agent.changeExtra = tt.extra
			if err := cf.siteRepo.ReplacePages(ctx, cf.ws, []sitedomain.Page{
				{URL: "https://example.com/about", Status: 200, Title: "About"},
				{URL: "https://example.com/old/", Status: 301, RedirectTo: "https://example.com/new/"},
				{URL: "https://example.com/broken", Status: 404},
			}); err != nil {
				t.Fatal(err)
			}
			n := 0
			svc := cf.hostWith(func(d *production.Deps) {
				d.Sites, d.Repos, d.Pages = cf.sites, fakeRepos{snapshots: &n}, cf.sites.PagesAt
				d.Links = func(_ context.Context, address string) (int, error) {
					if strings.Contains(address, "gone.example") {
						return 404, nil
					}
					return 200, nil
				}
			}).AddPublisher(fakePublisher{kind: pipelinedomain.KindChange})
			desc := cf.findings[sitedomain.RuleDescMissing]
			st, err := svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{FindingIDs: []uuid.UUID{desc.ID()}})
			if err != nil {
				t.Fatal(err)
			}
			cf.drainOn(t, svc)
			got, _ := svc.Get(ctx, cf.ws, st.ID())
			if got.Lead().Status() != storydomain.StatusReview {
				t.Fatalf("status %s (%s)", got.Lead().Status(), got.Lead().Failure())
			}
			revs, _ := svc.Revisions(ctx, cf.ws, st.ID(), got.Lead().ID())
			notes := revs[0].Notes
			for _, w := range tt.want {
				if !strings.Contains(notes, w) {
					t.Errorf("notes lack %q:\n%s", w, notes)
				}
			}
			for _, w := range tt.wantNot {
				if strings.Contains(notes, w) {
					t.Errorf("notes have %q:\n%s", w, notes)
				}
			}
		})
	}
}

func TestRefreshUsesThePageSearchConsoleSaysRanks(t *testing.T) {
	ctx := context.Background()
	cf := newChangeFixture(t, "")
	html := func(path, title string) sitedomain.Page {
		return sitedomain.Page{URL: "https://example.com" + path, Status: 200, ContentType: "text/html", Title: title, Words: 800}
	}
	if err := cf.siteRepo.ReplacePages(ctx, cf.ws, []sitedomain.Page{
		html("/olcekler/whodas-2-0/", "WHODAS 2.0 Ölçeği: Puanlama ve Yorumlama"), // never says "Türkçe"
		html("/olcekler/audit-c/", "AUDIT-C Testi: Puanlama"),
		{URL: "https://example.com/downloads/4at.pdf", Status: 200, ContentType: "application/pdf"},
		html("/olcekler/4at/", "4AT Ölçeği: Puanlama"),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := cf.seo.Import(ctx, cf.ws, []seosvc.Item{
		{Keyword: "whodas 2.0 türkçe", Language: "tr", Volume: 900, Difficulty: -1},
		{Keyword: "whodas puanlama", Language: "tr", Volume: 800, Difficulty: -1},
		{Keyword: "4at testi", Language: "tr", Volume: 700, Difficulty: -1},
		{Keyword: "audit c testi", Language: "tr", Volume: 600, Difficulty: -1},
	}, "manual"); err != nil {
		t.Fatal(err)
	}
	ranks := map[string][]production.Ranked{
		// The PDF has the most clicks, but only a page can be edited.
		"whodas 2.0 türkçe": {{URL: "https://example.com/downloads/whodas.pdf", Clicks: 26, Impressions: 89, Position: 3.7},
			{URL: "https://example.com/olcekler/whodas-2-0", Clicks: 2, Impressions: 53, Position: 8.6}},
		"whodas puanlama": {{URL: "https://example.com/olcekler/whodas-2-0/", Clicks: 1, Impressions: 20, Position: 12}}, // the same page: once per run
		"4at testi":       {{URL: "https://example.com/downloads/4at.pdf", Clicks: 0, Impressions: 39, Position: 9}},     // a file only: nothing to edit
		"audit c testi":   {{URL: "https://example.com/olcekler/audit-c/", Clicks: 0, Impressions: 2, Position: 6}},      // noise: the title rule decides
	}
	n := 0
	svc := cf.hostWith(func(d *production.Deps) {
		d.Sites, d.Repos, d.Pages = cf.sites, fakeRepos{snapshots: &n}, cf.sites.PagesAt
		d.Ranking = func(_ context.Context, _ uuid.UUID, kw string) ([]production.Ranked, error) { return ranks[kw], nil }
		d.Related = func(_ context.Context, _ uuid.UUID, kw string, _ int) ([]sitesvc.Related, error) {
			if kw == "audit c testi" {
				return []sitesvc.Related{{URL: "https://example.com/olcekler/audit-c/", Title: "AUDIT-C Testi: Puanlama", Words: 800, Targets: true, Leads: true}}, nil
			}
			return nil, nil // no title is about the other keywords
		}
		d.SERP = func(context.Context, uuid.UUID, string) (map[string]string, error) { return nil, nil }
	}).AddPublisher(fakePublisher{kind: pipelinedomain.KindChange})
	source, _ := pipelinedomain.NewRefreshSource("")
	p, err := cf.pipelines.Create(ctx, cf.ws, pipelinedomain.Definition{Name: "Refresh", Language: pipelinedomain.Turkish,
		Outputs: pipelinedomain.NewChangeOutputs(), Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PlanRun(ctx, pipelinesvc.RunPayload{WorkspaceID: cf.ws, PipelineID: p.ID(), Trigger: "manual", Count: 5}); err != nil {
		t.Fatal(err)
	}
	list, _, _ := svc.List(ctx, cf.ws, production.Filter{})
	got := map[string]string{}
	for _, st := range list {
		got[st.Brief().Keyword] = st.Brief().PageURL
	}
	want := map[string]string{
		"whodas 2.0 türkçe": "https://example.com/olcekler/whodas-2-0/",
		"audit c testi":     "https://example.com/olcekler/audit-c/",
	}
	if len(got) != len(want) || got["whodas 2.0 türkçe"] != want["whodas 2.0 türkçe"] || got["audit c testi"] != want["audit c testi"] {
		t.Fatalf("planned %v; want %v", got, want)
	}
	for _, st := range list {
		ins := st.Brief().Instructions
		hasLine := strings.Contains(ins, "Search Console shows this page for the search at position 9: 53 impressions, 2 clicks.")
		if st.Brief().Keyword == "whodas 2.0 türkçe" && !hasLine {
			t.Fatalf("instructions lack the page's own figures:\n%s", ins)
		}
		if st.Brief().Keyword == "audit c testi" && strings.Contains(ins, "Search Console shows this page") {
			t.Fatalf("a noise row was reported as the page's figures:\n%s", ins)
		}
	}
}

func TestChangesThatEditTheSameFileAreFlaggedForTheReviewer(t *testing.T) {
	tests := []struct {
		name    string
		settle  string // what happens to the first change before the second is drafted
		want    string
		wantNot string
	}{
		{name: "the first change is still in review", settle: "", want: "also edits: approve one"},
		{name: "the first change was rejected", settle: "reject", wantNot: "also edits"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			cf := newChangeFixture(t, "")
			n := 0
			svc := cf.hostWith(func(d *production.Deps) {
				d.Sites, d.Repos = cf.sites, fakeRepos{snapshots: &n}
			}).AddPublisher(fakePublisher{kind: pipelinedomain.KindChange})
			desc := cf.findings[sitedomain.RuleDescMissing]
			first, err := svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{FindingIDs: []uuid.UUID{desc.ID()}})
			if err != nil {
				t.Fatal(err)
			}
			cf.drainOn(t, svc)
			if tt.settle == "reject" {
				if _, err := svc.Reject(ctx, cf.ws, first.ID(), first.Lead().ID()); err != nil {
					t.Fatal(err)
				}
			}
			second, err := svc.QueueChange(ctx, cf.ws, id.New(), production.ChangeRequest{Instructions: "tighten the about page"})
			if err != nil {
				t.Fatal(err)
			}
			cf.drainOn(t, svc)
			got, _ := svc.Get(ctx, cf.ws, second.ID())
			revs, _ := svc.Revisions(ctx, cf.ws, second.ID(), got.Lead().ID())
			notes := revs[0].Notes
			if tt.want != "" && (!strings.Contains(notes, tt.want) || !strings.Contains(notes, "about.html")) {
				t.Errorf("notes do not flag the overlap:\n%s", notes)
			}
			if tt.wantNot != "" && strings.Contains(notes, tt.wantNot) {
				t.Errorf("notes flag an overlap that is settled:\n%s", notes)
			}
		})
	}
}

func TestPatchFiles(t *testing.T) {
	patch := "diff --git a/a.txt b/a.txt\n--- a/a.txt\n+++ b/a.txt\n@@ -1 +1 @@\n-x\n+y\n" +
		"diff --git a/dir/b c.md b/dir/b c.md\nnew file mode 100644\n" +
		"diff --git a/a.txt b/a.txt\n"
	got := production.PatchFiles([]byte(patch))
	want := []string{"a.txt", "dir/b c.md"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("PatchFiles = %q; want %q", got, want)
	}
}
