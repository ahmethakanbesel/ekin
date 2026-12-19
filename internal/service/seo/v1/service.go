// Package seo manages the keyword-opportunity pool: import, refresh from
// OpenSEO through the agent, and hand opportunities to pipelines.
package seo

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/claude"
	"github.com/ahmethakanbesel/ekin/internal/adapter/dataforseo"
	"github.com/ahmethakanbesel/ekin/internal/adapter/openseo"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	seodomain "github.com/ahmethakanbesel/ekin/internal/domain/seo/v1"
	seorepo "github.com/ahmethakanbesel/ekin/internal/repository/seo/v1"
	settingsrepo "github.com/ahmethakanbesel/ekin/internal/repository/settings/v1"
	"github.com/ahmethakanbesel/ekin/pkg/fold"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

// KindRefresh is the job that asks OpenSEO for new opportunities.
const KindRefresh = "seo.refresh"

// RefreshPayload is the seo.refresh job payload.
type RefreshPayload struct {
	WorkspaceID uuid.UUID `json:"workspaceId"`
	Count       int       `json:"count"`
}

// Agent runs Claude Code (internal/adapter/claude).
type Agent interface {
	Run(ctx context.Context, req claude.Request) (claude.Result, error)
}

// Enqueuer is the part of the job service this package needs.
type Enqueuer interface {
	Enqueue(ctx context.Context, spec jobdomain.Spec) (*jobdomain.Job, bool, error)
}

// Research is OpenSEO called directly with an API key
// (internal/adapter/openseo).
type Research interface {
	Whoami(ctx context.Context) (openseo.Account, error)
	Projects(ctx context.Context) ([]openseo.Project, error)
	ResearchKeywords(ctx context.Context, projectID string, seeds []string, m openseo.Market) ([]openseo.SeedResult, error)
	DomainKeywords(ctx context.Context, projectID, domain string, m openseo.Market) ([]openseo.Keyword, error)
}

// Metrics looks up paid keyword metrics for one workspace.
type Metrics interface {
	KeywordOverview(ctx context.Context, keywords []string, m dataforseo.Market) ([]dataforseo.KeywordMetrics, error)
}

// SearchQueries reports the queries a workspace's site was shown for.
type SearchQueries interface {
	// Queries returns the site's queries in [start, end], most clicks first.
	Queries(ctx context.Context, workspaceID uuid.UUID, start, end time.Time, limit int) ([]seodomain.Query, error)
}

// Service runs SEO use cases.
type Service struct {
	research func(ctx context.Context) Research
	queries  SearchQueries
	metrics  func(ctx context.Context, workspaceID uuid.UUID) Metrics
	repo     seorepo.Repository
	settings settingsrepo.Repository
	jobs     Enqueuer
	agent    Agent
	workDir  string
	now      func() time.Time
}

// NewService returns a Service.
func NewService(repo seorepo.Repository, settings settingsrepo.Repository, jobs Enqueuer, agent Agent, workDir string) *Service {
	return &Service{repo: repo, settings: settings, jobs: jobs, agent: agent, workDir: workDir, now: time.Now}
}

// WithResearch lets refreshes call OpenSEO directly. research returns
// nil while no API key is set; refreshes then go through the agent and
// the host's Claude Code OpenSEO plugin.
func (s *Service) WithResearch(research func(ctx context.Context) Research) *Service {
	s.research = research
	return s
}

// WithMetrics lets a refresh fill in volume and difficulty the pool is missing.
// metrics returns nil for a workspace without a connected, funded wallet.
func (s *Service) WithMetrics(metrics func(ctx context.Context, workspaceID uuid.UUID) Metrics) *Service {
	s.metrics = metrics
	return s
}

// WithClock replaces the clock, for tests.
func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

// WithSearchQueries lets a refresh find keywords the site already almost ranks
// for. Without it, or without Search Console figures, the step does nothing.
func (s *Service) WithSearchQueries(q SearchQueries) *Service {
	s.queries = q
	return s
}

func (s *Service) direct(ctx context.Context) Research {
	if s.research == nil {
		return nil
	}
	return s.research(ctx)
}

// Item is an opportunity to import.
type Item struct {
	Keyword    string
	Language   string
	Volume     int
	Difficulty int
	Intent     string
	Note       string
}

// Import adds items to the pool, skipping keywords already there, and
// returns how many were added.
func (s *Service) Import(ctx context.Context, workspaceID uuid.UUID, items []Item, source string) (int, error) {
	if len(items) > 500 {
		return 0, apperror.New(apperror.ValidationFailed, "import at most 500 keywords at a time")
	}
	added := 0
	for _, it := range items {
		o, err := seodomain.New(id.New(), workspaceID, it.Keyword, it.Language, it.Volume, it.Difficulty, it.Intent, it.Note, source, s.now())
		if err != nil {
			return added, apperror.Wrap(apperror.ValidationFailed, err, "keyword "+it.Keyword)
		}
		ok, err := s.repo.Add(ctx, o)
		if err != nil {
			return added, err
		}
		if ok {
			added++
		}
	}
	return added, nil
}

// Filter narrows a listing of the pool and picks its page.
type Filter = seorepo.Filter

// List returns a page of the pool, open first, best first, and the cursor
// of the next page ("" after the last).
func (s *Service) List(ctx context.Context, workspaceID uuid.UUID, f Filter) ([]seodomain.Opportunity, string, error) {
	return s.repo.List(ctx, workspaceID, f)
}

// SetStatus dismisses or reopens an opportunity. One that a run took
// meanwhile fails with Conflict instead of losing the story it went to.
func (s *Service) SetStatus(ctx context.Context, workspaceID, id uuid.UUID, status seodomain.Status) (seodomain.Opportunity, error) {
	o, err := s.repo.Get(ctx, workspaceID, id)
	if err != nil {
		return o, err
	}
	from := o.Status
	switch status {
	case seodomain.StatusDismissed:
		o.Dismiss(s.now())
	case seodomain.StatusOpen:
		o.Reopen(s.now())
	default:
		return o, apperror.New(apperror.ValidationFailed, "status must be open or dismissed")
	}
	return o, s.repo.Save(ctx, o, from)
}

// Next returns up to n open opportunities in language, best first.
func (s *Service) Next(ctx context.Context, workspaceID uuid.UUID, language string, n int, matches func(string) bool) ([]seodomain.Opportunity, error) {
	if n <= 0 {
		return nil, nil
	}
	f := Filter{Statuses: []seodomain.Status{seodomain.StatusOpen}, Language: language, Limit: n}
	if matches == nil {
		open, _, err := s.repo.List(ctx, workspaceID, f)
		return open, err
	}
	// Walk ranked pages until we fill the batch, even if the first page has no matches.
	f.Limit = 100
	var selected []seodomain.Opportunity
	for {
		rows, after, err := s.repo.List(ctx, workspaceID, f)
		if err != nil {
			return nil, err
		}
		for _, o := range rows {
			if matches(o.Keyword) {
				selected = append(selected, o)
			}
			if len(selected) == n {
				return selected, nil
			}
		}
		if after == "" {
			return selected, nil
		}
		f.After = after
	}
}

// Claim gives an open opportunity to a story and reports whether it did:
// false when it is no longer open (another run took it, or it was
// dismissed). Call it in the transaction that creates the story.
func (s *Service) Claim(ctx context.Context, workspaceID, opportunityID, storyID uuid.UUID) (bool, error) {
	o, err := s.repo.Get(ctx, workspaceID, opportunityID)
	if apperror.Is(err, apperror.NotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := o.Use(storyID, s.now()); apperror.Is(err, apperror.InvalidTransition) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	err = s.repo.Save(ctx, o, seodomain.StatusOpen)
	if apperror.Is(err, apperror.Conflict) {
		return false, nil
	}
	return err == nil, err
}

// Profile returns the workspace's SEO context.
func (s *Service) Profile(ctx context.Context, workspaceID uuid.UUID) (seodomain.Profile, error) {
	var p seodomain.Profile
	err := s.settings.Get(ctx, "seo:"+workspaceID.String(), &p)
	if apperror.Is(err, apperror.NotFound) {
		return seodomain.Profile{Country: "US", Language: "en"}, nil
	}
	return p, err
}

// SaveProfile stores the workspace's SEO context.
func (s *Service) SaveProfile(ctx context.Context, workspaceID, by uuid.UUID, p seodomain.Profile) (seodomain.Profile, error) {
	p.Domain = strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(p.Domain), "https://"), "http://"), "/")
	p.Country = strings.ToUpper(strings.TrimSpace(p.Country))
	if p.Language != "tr" && p.Language != "en" {
		return p, apperror.New(apperror.ValidationFailed, "language must be tr or en")
	}
	if len(p.Country) != 2 {
		return p, apperror.New(apperror.ValidationFailed, "country must be a two-letter code such as TR")
	}
	if len(p.Topics) > 2000 {
		return p, apperror.New(apperror.ValidationFailed, "topics are too long")
	}
	p.ProjectID = strings.TrimSpace(p.ProjectID)
	p.Seeds = cleanList(p.Seeds, func(s string) string { return strings.Join(strings.Fields(s), " ") })
	p.Competitors = cleanList(p.Competitors, func(s string) string {
		return strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "https://"), "http://"), "/")
	})
	switch {
	case len(p.Seeds) > seodomain.MaxSeeds:
		return p, apperror.New(apperror.ValidationFailed, fmt.Sprintf("at most %d seed keywords", seodomain.MaxSeeds))
	case len(p.Competitors) > seodomain.MaxCompetitors:
		return p, apperror.New(apperror.ValidationFailed, fmt.Sprintf("at most %d competitor domains", seodomain.MaxCompetitors))
	case p.MaxDifficulty < 0 || p.MaxDifficulty > 100:
		return p, apperror.New(apperror.ValidationFailed, "the difficulty ceiling must be 0–100")
	case p.MinVolume < 0:
		return p, apperror.New(apperror.ValidationFailed, "the volume floor must not be negative")
	}
	for _, c := range p.Competitors {
		if !strings.Contains(c, ".") || strings.ContainsAny(c, " /") {
			return p, apperror.New(apperror.ValidationFailed, "competitors are domains such as example.com: "+c)
		}
	}
	return p, s.settings.Put(ctx, "seo:"+workspaceID.String(), p, by, s.now())
}

// QueueRefresh queues a refresh from OpenSEO.
func (s *Service) QueueRefresh(ctx context.Context, workspaceID uuid.UUID, count int) (*jobdomain.Job, error) {
	j, _, err := s.queueRefresh(ctx, workspaceID, count, "")
	return j, err
}

// queueRefresh queues the job, reporting false when uniqueKey was taken.
func (s *Service) queueRefresh(ctx context.Context, workspaceID uuid.UUID, count int, uniqueKey string) (*jobdomain.Job, bool, error) {
	p, err := s.Profile(ctx, workspaceID)
	if err != nil {
		return nil, false, err
	}
	if s.direct(ctx) != nil {
		if p.ProjectID == "" {
			return nil, false, apperror.New(apperror.ValidationFailed, "choose the OpenSEO project in the SEO settings first")
		}
		if len(p.SeedList()) == 0 && len(p.Competitors) == 0 {
			return nil, false, apperror.New(apperror.ValidationFailed, "set seed keywords, topics or competitor domains first")
		}
	} else if p.Domain == "" && strings.TrimSpace(p.Topics) == "" {
		return nil, false, apperror.New(apperror.ValidationFailed, "set the site domain or topics first")
	}
	if count <= 0 || count > 50 {
		count = 20
	}
	payload, _ := json.Marshal(RefreshPayload{WorkspaceID: workspaceID, Count: count})
	return s.jobs.Enqueue(ctx, jobdomain.Spec{WorkspaceID: workspaceID, Queue: jobdomain.QueueAgent, Kind: KindRefresh,
		Payload: payload, MaxAttempts: 1, UniqueKey: uniqueKey})
}

// WeeklyCount is how many opportunities a weekly refresh asks for.
const WeeklyCount = 20

// TriggerDue queues the weekly refresh of every workspace that asked for one.
// A job's unique key names the workspace and the ISO week, so ticking all week
// queues it once, and a failed refresh is not retried until next week. A
// workspace whose profile cannot refresh (no project, no topics) is skipped.
func (s *Service) TriggerDue(ctx context.Context) (int, error) {
	keys, err := s.settings.Keys(ctx, "seo:")
	if err != nil {
		return 0, err
	}
	year, week := s.now().UTC().ISOWeek()
	n := 0
	for _, key := range keys {
		ws, err := uuid.Parse(strings.TrimPrefix(key, "seo:"))
		if err != nil {
			continue
		}
		p, err := s.Profile(ctx, ws)
		if err != nil || !p.Weekly {
			continue
		}
		unique := fmt.Sprintf("seo.refresh:%s:%d-W%02d", ws, year, week)
		_, queued, err := s.queueRefresh(ctx, ws, WeeklyCount, unique)
		switch {
		case apperror.Is(err, apperror.ValidationFailed):
			slog.DebugContext(ctx, "seo weekly refresh skipped", "workspace", ws, "err", err)
		case err != nil:
			return n, err
		case queued:
			n++
		}
	}
	return n, nil
}

var refreshSchema = json.RawMessage(`{
  "type": "object",
  "required": ["opportunities"],
  "properties": {
    "opportunities": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["keyword", "volume", "difficulty", "intent", "note"],
        "properties": {
          "keyword": {"type": "string"},
          "volume": {"type": "integer", "description": "monthly searches, 0 if unknown"},
          "difficulty": {"type": "integer", "description": "0-100, -1 if unknown"},
          "intent": {"type": "string"},
          "note": {"type": "string", "description": "why this is worth writing for"}
        }
      }
    }
  }
}`)

// Refresh runs a seo.refresh job: directly against OpenSEO's API when a
// key is set, else through the agent and the host's OpenSEO plugin.
func (s *Service) Refresh(ctx context.Context, p RefreshPayload) error {
	prof, err := s.Profile(ctx, p.WorkspaceID)
	if err != nil {
		return err
	}
	s.gaps(ctx, p.WorkspaceID, prof)
	if err := s.refresh(ctx, prof, p); err != nil {
		return err
	}
	s.enrich(ctx, p.WorkspaceID, prof)
	return nil
}

// Search Console windows and limits of the gap step.
const (
	gapDays        = 90 // the window queries are read over; a small site has too few impressions in a month
	gapLag         = 3  // days Search Console needs to settle
	gapRows        = 1000
	gapMax         = 10 // opportunities one step adds
	gapImpressions = 20 // shown at least this often in the window
)

// gaps adds the queries the site is shown for but ranks just off the first
// page for: a page already exists, so these are the cheapest keywords to win.
// It is best-effort: no Search Console connection or no figures yet leaves the
// pool as it was and never fails the refresh.
func (s *Service) gaps(ctx context.Context, ws uuid.UUID, prof seodomain.Profile) {
	if s.queries == nil {
		return
	}
	end := s.now().UTC().AddDate(0, 0, -gapLag)
	rows, err := s.queries.Queries(ctx, ws, end.AddDate(0, 0, -(gapDays-1)), end, gapRows)
	if err != nil {
		slog.WarnContext(ctx, "seo gaps: read queries", "err", err)
		return
	}
	known, err := s.repo.Keywords(ctx, ws)
	if err != nil {
		slog.WarnContext(ctx, "seo gaps: list keywords", "err", err)
		return
	}
	brand, _, _ := strings.Cut(prof.Domain, ".")
	var items []Item
	for _, c := range seodomain.StrikingDistance(rows, known, brand, gapImpressions, gapMax) {
		items = append(items, Item{Keyword: c.Keyword, Language: prof.Language, Volume: c.Volume, Difficulty: c.Difficulty, Note: c.Note})
	}
	if _, err := s.Import(ctx, ws, items, "search-console"); err != nil {
		slog.WarnContext(ctx, "seo gaps: import", "err", err)
	}
}

// enrichLimit bounds one step to about $0.03 (call fee plus per-keyword rate).
const enrichLimit = 100

// enrich asks for metrics of open opportunities that lack them. It is
// best-effort: a missing wallet, an exhausted allowance or a provider error
// leaves the pool as it was and never fails the refresh.
func (s *Service) enrich(ctx context.Context, ws uuid.UUID, prof seodomain.Profile) {
	if s.metrics == nil {
		return
	}
	m := s.metrics(ctx, ws)
	loc, ok := dataforseo.Locations[strings.ToUpper(prof.Country)]
	if m == nil || !ok {
		return
	}
	open, _, err := s.repo.List(ctx, ws, seorepo.Filter{Statuses: []seodomain.Status{seodomain.StatusOpen}, Language: prof.Language})
	if err != nil {
		slog.WarnContext(ctx, "seo metrics: list opportunities", "err", err)
		return
	}
	var (
		todo   []seodomain.Opportunity
		words  []string
		lookup = map[string]int{}
	)
	for _, o := range open {
		if !o.Unmeasured() || len(todo) == enrichLimit {
			continue
		}
		lookup[fold.String(o.Keyword)] = len(todo)
		todo, words = append(todo, o), append(words, o.Keyword)
	}
	if len(todo) == 0 {
		return
	}
	rows, err := m.KeywordOverview(ctx, words, dataforseo.Market{LocationCode: loc, LanguageCode: prof.Language})
	if err != nil {
		slog.WarnContext(ctx, "seo metrics: keyword overview", "err", err)
		return
	}
	for _, r := range rows {
		i, ok := lookup[fold.String(r.Keyword)]
		if !ok {
			continue
		}
		o := todo[i]
		volume, difficulty := -1, -1
		if r.Volume != nil {
			volume = *r.Volume
		}
		if r.Difficulty != nil {
			difficulty = *r.Difficulty
		}
		if o.Measure(volume, difficulty, r.Intent, s.now()) {
			if err := s.repo.SaveMetrics(ctx, o); err != nil {
				slog.WarnContext(ctx, "seo metrics: save", "err", err)
			}
		}
	}
}

func (s *Service) refresh(ctx context.Context, prof seodomain.Profile, p RefreshPayload) error {
	if r := s.direct(ctx); r != nil {
		return s.refreshDirect(ctx, r, prof, p)
	}
	known, err := s.repo.Keywords(ctx, p.WorkspaceID)
	if err != nil {
		return err
	}
	known = known[:min(len(known), 200)]
	prompt := fmt.Sprintf(`Find %d keyword opportunities with the OpenSEO tools for content in %s for searchers in %s.
Site: %s
Topics: %s

Use OpenSEO's research tools (for example get_search_opportunities, get_domain_keyword_suggestions, research_keywords or get_keyword_metrics) with the site's project when one exists. Keep usage modest: well under 1000 credits.
Prefer informational questions people search for that an educational article or short video can answer well, with real demand and achievable difficulty. Skip brand terms and anything already covered:
%s

Return the keywords in the content language as JSON.`,
		p.Count, map[string]string{"tr": "Turkish", "en": "English"}[prof.Language], prof.Country,
		cmp.Or(prof.Domain, "(none)"), cmp.Or(prof.Topics, "(derive them from the site)"), strings.Join(known, "; "))
	res, err := s.agent.Run(ctx, claude.Request{
		Dir: s.workDir, Prompt: prompt, JSONSchema: refreshSchema, UserSettings: true,
		Allowed: []string{"mcp__plugin_openseo_openseo", "mcp__openseo"}, Timeout: 15 * time.Minute,
	})
	if err != nil {
		return jobdomain.Permanent(fmt.Errorf("OpenSEO refresh: %w (is the OpenSEO plugin connected in this host's Claude Code?)", err))
	}
	var out struct {
		Opportunities []struct {
			Keyword    string `json:"keyword"`
			Volume     int    `json:"volume"`
			Difficulty int    `json:"difficulty"`
			Intent     string `json:"intent"`
			Note       string `json:"note"`
		} `json:"opportunities"`
	}
	if err := json.Unmarshal(res.Structured, &out); err != nil {
		return jobdomain.Permanent(err)
	}
	items := make([]Item, 0, len(out.Opportunities))
	for _, o := range out.Opportunities {
		items = append(items, Item{Keyword: o.Keyword, Language: prof.Language, Volume: o.Volume, Difficulty: o.Difficulty, Intent: o.Intent, Note: o.Note})
	}
	_, err = s.Import(ctx, p.WorkspaceID, items, "openseo")
	return err
}

func cleanList(in []string, norm func(string) string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range in {
		v = norm(v)
		if v == "" || seen[strings.ToLower(v)] {
			continue
		}
		seen[strings.ToLower(v)] = true
		out = append(out, v)
	}
	return out
}

// refreshDirect researches the profile's seeds and competitors with
// OpenSEO and imports the best new keywords.
func (s *Service) refreshDirect(ctx context.Context, r Research, prof seodomain.Profile, p RefreshPayload) error {
	if prof.ProjectID == "" {
		return jobdomain.Permanent(errors.New("choose the OpenSEO project in the SEO settings"))
	}
	market := openseo.Market{LocationCode: openseo.Locations[prof.Country], LanguageCode: prof.Language}
	var (
		cands    []seodomain.Candidate
		failures []string
	)
	if seeds := prof.SeedList(); len(seeds) > 0 {
		results, err := r.ResearchKeywords(ctx, prof.ProjectID, seeds, market)
		if err != nil {
			return jobdomain.Permanent(err)
		}
		for _, res := range results {
			if !res.OK {
				failures = append(failures, fmt.Sprintf("%q: %s", res.Seed, res.Error))
				continue
			}
			cands = append(cands, candidates(res.Rows, "seed “"+res.Seed+"”", true)...)
		}
	}
	for _, domain := range prof.Competitors {
		rows, err := r.DomainKeywords(ctx, prof.ProjectID, domain, market)
		if err != nil {
			failures = append(failures, domain+": "+err.Error())
			continue
		}
		cands = append(cands, candidates(rows, domain, false)...)
	}
	if len(cands) == 0 && len(failures) > 0 {
		return jobdomain.Permanent(errors.New("OpenSEO research failed: " + strings.Join(failures, "; ")))
	}
	known, err := s.repo.Keywords(ctx, p.WorkspaceID)
	if err != nil {
		return err
	}
	brand, _, _ := strings.Cut(prof.Domain, ".")
	terms := append(prof.SeedList(), strings.FieldsFunc(prof.Topics, func(r rune) bool { return r == ',' || r == '\n' || r == ';' })...)
	picks := seodomain.Pick(cands, known, brand, terms, p.Count, prof.Difficulty(), prof.MinVolume)
	items := make([]Item, 0, len(picks))
	for _, c := range picks {
		items = append(items, Item{Keyword: c.Keyword, Language: prof.Language, Volume: max(c.Volume, 0), Difficulty: c.Difficulty,
			Intent: c.Intent, Note: note(c)})
	}
	_, err = s.Import(ctx, p.WorkspaceID, items, "openseo")
	return err
}

func candidates(rows []openseo.Keyword, from string, seeded bool) []seodomain.Candidate {
	out := make([]seodomain.Candidate, 0, len(rows))
	for _, k := range rows {
		c := seodomain.Candidate{Keyword: k.Keyword, Volume: -1, Difficulty: -1, Intent: k.Intent, From: from, Seeded: seeded}
		if k.SearchVolume != nil {
			c.Volume = *k.SearchVolume
		}
		if k.KeywordDifficulty != nil {
			c.Difficulty = *k.KeywordDifficulty
		}
		out = append(out, c)
	}
	return out
}

func note(c seodomain.Candidate) string {
	parts := []string{"From " + c.From}
	if c.Volume >= 0 {
		parts = append(parts, fmt.Sprintf("%d searches/month", c.Volume))
	}
	if c.Difficulty >= 0 {
		parts = append(parts, fmt.Sprintf("difficulty %d", c.Difficulty))
	}
	return strings.Join(parts, " · ")
}

// OpenSEOStatus is the instance's OpenSEO connection as the SEO
// settings see it.
type OpenSEOStatus struct {
	Configured bool // an API key is set
	Account    *openseo.Account
	Projects   []openseo.Project
	Error      string
}

// OpenSEO checks the API key and lists its projects; both calls are free.
func (s *Service) OpenSEO(ctx context.Context) OpenSEOStatus {
	r := s.direct(ctx)
	if r == nil {
		return OpenSEOStatus{}
	}
	st := OpenSEOStatus{Configured: true}
	a, err := r.Whoami(ctx)
	if err != nil {
		st.Error = err.Error()
		return st
	}
	st.Account = &a
	if st.Projects, err = r.Projects(ctx); err != nil {
		st.Error = err.Error()
	}
	return st
}
