// Package conversion connects a workspace to PostHog, syncs daily counts of
// page views and goal events per page and traffic channel, and reports which
// channels (AI assistants among them) and pages produce conversions. Ekin keeps
// these daily aggregates only.
package conversion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/posthog"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	conversionrepo "github.com/ahmethakanbesel/ekin/internal/repository/conversion/v1"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

// KindSync is the job that syncs one workspace's counts.
const KindSync = "conversion.sync"

// SyncPayload addresses the workspace to sync.
type SyncPayload struct {
	WorkspaceID uuid.UUID `json:"workspaceId"`
}

// rowCap is the most rows one statement may return. PostHog refuses OFFSET on
// queries made with a personal API key, so a statement that reaches the cap is
// split by days instead of paged.
const rowCap = 10000

// Querier runs HogQL against one PostHog project (internal/adapter/posthog).
type Querier interface {
	Query(ctx context.Context, hogql string) (posthog.Result, error)
}

// Enqueuer is the part of the job service this package needs.
type Enqueuer interface {
	Enqueue(ctx context.Context, spec jobdomain.Spec) (*jobdomain.Job, bool, error)
}

// SiteURL returns the workspace's site address, if it has one.
type SiteURL func(ctx context.Context, workspaceID uuid.UUID) (string, bool)

// Service runs conversion analytics use cases.
type Service struct {
	repo   conversionrepo.Repository
	tx     db.TxManager
	box    *secretbox.Box
	client func(region, projectID, apiKey string) Querier
	jobs   Enqueuer
	site   SiteURL
	log    *slog.Logger
	now    func() time.Time
}

// Deps are the collaborators; Client, Site and Log are optional.
type Deps struct {
	Repo   conversionrepo.Repository
	Tx     db.TxManager
	Box    *secretbox.Box
	Client func(region, projectID, apiKey string) Querier
	Jobs   Enqueuer
	Site   SiteURL
	Log    *slog.Logger
}

// NewService returns a Service.
func NewService(d Deps) *Service {
	log := d.Log
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	client := d.Client
	if client == nil {
		client = func(region, projectID, apiKey string) Querier {
			return posthog.Client{Region: region, ProjectID: projectID, APIKey: apiKey}
		}
	}
	return &Service{repo: d.Repo, tx: d.Tx, box: d.Box, client: client, jobs: d.Jobs, site: d.Site, log: log, now: time.Now}
}

// WithClock replaces the clock, for tests.
func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

// Status is a workspace's PostHog connection as the settings show it. The key
// is never returned.
type Status struct {
	Connected     bool
	Region        string
	ProjectID     string
	Goals         []string
	SyncedThrough time.Time
	LastSyncAt    time.Time
	LastError     string
}

func statusOf(c *conversiondomain.Connection) Status {
	return Status{Connected: true, Region: c.Region(), ProjectID: c.ProjectID(), Goals: c.Goals(), SyncedThrough: c.SyncedThrough(),
		LastSyncAt: c.LastSyncAt(), LastError: c.LastError()}
}

// Status returns the connection, or a zero Status while there is none.
func (s *Service) Status(ctx context.Context, ws uuid.UUID) (Status, error) {
	c, err := s.repo.Connection(ctx, ws)
	if apperror.Is(err, apperror.NotFound) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, err
	}
	return statusOf(c), nil
}

// Input is what a person enters. An empty APIKey keeps the stored key.
type Input struct {
	Region    string
	ProjectID string
	APIKey    string //nolint:gosec // entered by a person, sealed before it is stored
	Goals     []string
}

// Save connects the workspace or changes its connection. It asks PostHog once
// whether the key can read the project before storing anything, and queues a
// sync. Another project drops the counts kept for the old one.
func (s *Service) Save(ctx context.Context, ws, by uuid.UUID, in Input) (Status, error) {
	in.Region, in.ProjectID, in.APIKey = strings.ToLower(strings.TrimSpace(in.Region)), strings.TrimSpace(in.ProjectID), strings.TrimSpace(in.APIKey)
	old, err := s.repo.Connection(ctx, ws)
	if err != nil && !apperror.Is(err, apperror.NotFound) {
		return Status{}, err
	}
	key := in.APIKey
	if key == "" {
		if old == nil {
			return Status{}, apperror.New(apperror.ValidationFailed, "enter a PostHog personal API key with the query:read scope")
		}
		if key, err = s.box.Open(old.SealedKey()); err != nil {
			return Status{}, err
		}
	}
	// Validate the shape before any network call; the checked goals are what a statement may carry.
	checked, err := conversiondomain.Connect(ws, in.Region, in.ProjectID, "x", in.Goals, by, s.now())
	if err != nil {
		return Status{}, err
	}
	in.Goals = checked.Goals()
	if err := s.verify(ctx, in.Region, in.ProjectID, key, in.Goals); err != nil {
		return Status{}, err
	}
	sealed := ""
	if in.APIKey != "" {
		sealed = s.box.Seal(in.APIKey)
	}
	var out Status
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.repo.Connection(ctx, ws)
		switch {
		case apperror.Is(err, apperror.NotFound):
			if c, err = conversiondomain.Connect(ws, in.Region, in.ProjectID, sealed, in.Goals, by, s.now()); err != nil {
				return err
			}
		case err != nil:
			return err
		default:
			restart, err := c.Reconfigure(in.Region, in.ProjectID, sealed, in.Goals, s.now())
			if err != nil {
				return err
			}
			if restart {
				if err := s.repo.ClearRows(ctx, ws); err != nil {
					return err
				}
			}
		}
		out = statusOf(c)
		return s.repo.PutConnection(ctx, c)
	})
	if err != nil {
		return Status{}, err
	}
	if err := s.enqueue(ctx, ws, ""); err != nil {
		s.log.WarnContext(ctx, "cannot queue a PostHog sync", slog.Any("error", err))
	}
	return out, nil
}

// verify makes the key prove it can read the project, with the same statements
// a sync runs, over yesterday only.
func (s *Service) verify(ctx context.Context, region, projectID, key string, goals []string) error {
	day := conversiondomain.Day(s.now()).Add(-24 * time.Hour)
	_, _, err := s.fetch(ctx, s.client(region, projectID, key), goals, day, day, true)
	var apiErr *posthog.Error
	switch {
	case err == nil:
		return nil
	case errors.As(err, &apiErr) && apiErr.Status >= 400 && apiErr.Status < 500:
		return apperror.New(apperror.ValidationFailed, "PostHog refused the key or project: "+apiErr.Detail)
	}
	return apperror.Wrap(apperror.ProviderUnavailable, err, "could not reach PostHog")
}

// Disconnect removes the connection and the counts kept from it.
func (s *Service) Disconnect(ctx context.Context, ws uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.repo.DeleteConnection(ctx, ws); err != nil {
			return err
		}
		return s.repo.ClearRows(ctx, ws)
	})
}

// SyncNow queues a sync of the workspace.
func (s *Service) SyncNow(ctx context.Context, ws uuid.UUID) error {
	if _, err := s.repo.Connection(ctx, ws); err != nil {
		return err
	}
	return s.enqueue(ctx, ws, "")
}

func (s *Service) enqueue(ctx context.Context, ws uuid.UUID, slot string) error {
	payload, _ := json.Marshal(SyncPayload{WorkspaceID: ws})
	spec := jobdomain.Spec{WorkspaceID: ws, Queue: jobdomain.QueueIO, Kind: KindSync, Payload: payload, MaxAttempts: 3,
		ConcurrencyKey: KindSync + ":" + ws.String()}
	if slot != "" {
		spec.UniqueKey = KindSync + ":" + ws.String() + ":" + slot
	}
	_, _, err := s.jobs.Enqueue(ctx, spec)
	return err
}

// TriggerDue queues the syncs that are due and returns how many.
func (s *Service) TriggerDue(ctx context.Context) (int, error) {
	all, err := s.repo.Connections(ctx)
	if err != nil {
		return 0, err
	}
	now := s.now()
	n := 0
	for _, c := range all {
		if !c.Due(now) {
			continue
		}
		if err := s.enqueue(ctx, c.WorkspaceID(), conversiondomain.Day(now).Format(time.DateOnly)); err != nil {
			s.log.WarnContext(ctx, "cannot queue a PostHog sync", slog.String("workspace", c.WorkspaceID().String()), slog.Any("error", err))
			continue
		}
		n++
	}
	return n, nil
}

// RunSync runs a conversion.sync job: it fetches the connection's window of days,
// replaces those days, and records the outcome. A refusal from PostHog is
// recorded on the connection and ends the job; the next scheduled sync tries again.
func (s *Service) RunSync(ctx context.Context, p SyncPayload) error {
	c, err := s.repo.Connection(ctx, p.WorkspaceID)
	if apperror.Is(err, apperror.NotFound) {
		return jobdomain.Permanent(err) // disconnected meanwhile
	}
	if err != nil {
		return err
	}
	start, end, ok := c.Window(s.now())
	if !ok {
		return nil
	}
	key, err := s.box.Open(c.SealedKey())
	if err != nil {
		return jobdomain.Permanent(err)
	}
	snapshot := c.Snapshot()
	pages, channels, err := s.fetch(ctx, s.client(c.Region(), c.ProjectID(), key), c.Goals(), start, end, false)
	if err != nil {
		if ctx.Err() != nil {
			return err
		}
		var apiErr *posthog.Error
		if errors.As(err, &apiErr) && apiErr.Status >= 400 && apiErr.Status < 500 && apiErr.Status != 429 {
			s.record(ctx, p.WorkspaceID, snapshot, func(c *conversiondomain.Connection) { c.Failed(err.Error(), s.now()) })
			return jobdomain.Permanent(err)
		}
		return err
	}
	own := s.ownHost(ctx, p.WorkspaceID)
	rows := append(conversiondomain.Aggregate(pages, own), conversiondomain.Aggregate(channels, own)...)
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		c, err := s.repo.Connection(ctx, p.WorkspaceID)
		if err != nil {
			return err
		}
		if c.Region() != snapshot.Region || c.ProjectID() != snapshot.ProjectID {
			return nil // another project was chosen meanwhile; its own sync runs
		}
		if err := s.repo.ReplaceRows(ctx, p.WorkspaceID, start, end, rows); err != nil {
			return err
		}
		c.Synced(end, s.now())
		return s.repo.PutConnection(ctx, c)
	})
}

func (s *Service) record(ctx context.Context, ws uuid.UUID, was conversiondomain.Snapshot, fn func(*conversiondomain.Connection)) {
	err := s.tx.WithinTx(context.WithoutCancel(ctx), func(ctx context.Context) error {
		c, err := s.repo.Connection(ctx, ws)
		if err != nil || c.Region() != was.Region || c.ProjectID() != was.ProjectID {
			return err
		}
		fn(c)
		return s.repo.PutConnection(ctx, c)
	})
	if err != nil {
		s.log.WarnContext(ctx, "cannot record the sync's outcome", slog.Any("error", err))
	}
}

func (s *Service) ownHost(ctx context.Context, ws uuid.UUID) string {
	if s.site == nil {
		return ""
	}
	raw, ok := s.site(ctx, ws)
	if !ok {
		return ""
	}
	if u, err := url.Parse(raw); err == nil && u.Hostname() != "" {
		return u.Hostname()
	}
	return raw
}

// attribution says where a visit's channel is read from.
type attribution struct{ referrer, utm string }

var (
	// A visit belongs to the channel its session started from.
	bySession = attribution{"session.$entry_referring_domain", "session.$entry_utm_source"}
	// The fallback reads each event's own referrer, which is the previous page
	// inside a session.
	byEvent = attribution{"properties.$referring_domain", "properties.utm_source"}
)

// fetch reads page rows (page views and goals per page and channel) and channel
// rows (sessions and goals per channel, on AllPages) for the days start
// through end.
func (s *Service) fetch(ctx context.Context, q Querier, goals []string, start, end time.Time, verify bool) (pages, channels []conversiondomain.Raw, err error) {
	for i, a := range []attribution{bySession, byEvent} {
		pages, channels, err = s.fetchWith(ctx, q, goals, start, end, verify, a)
		var apiErr *posthog.Error
		if err == nil || !errors.As(err, &apiErr) || apiErr.Status != 400 || i == 1 {
			return pages, channels, err
		}
		s.log.WarnContext(ctx, "PostHog rejected session attribution; reading event referrers", slog.String("detail", apiErr.Detail))
	}
	return pages, channels, err
}

func (s *Service) fetchWith(ctx context.Context, q Querier, goals []string, start, end time.Time, verify bool, a attribution) (pages, channels []conversiondomain.Raw, err error) {
	if pages, err = s.run(ctx, q, func(from, to time.Time) string { return pageStatement(goals, from, to, a) }, start, end, verify); err != nil {
		return nil, nil, err
	}
	if channels, err = s.run(ctx, q, func(from, to time.Time) string { return sessionStatement(from, to, a) }, start, end, verify); err != nil {
		return nil, nil, err
	}
	if goals = safeGoals(goals); len(goals) > 0 {
		more, err := s.run(ctx, q, func(from, to time.Time) string { return goalStatement(goals, from, to, a) }, start, end, verify)
		if err != nil {
			return nil, nil, err
		}
		channels = append(channels, more...)
	}
	return pages, channels, nil
}

func quote(events []string) string {
	q := make([]string, len(events))
	for i, e := range events {
		q[i] = "'" + e + "'" // validated by conversiondomain.ParseGoals: no quotes or backslashes
	}
	return strings.Join(q, ", ")
}

func window(start, end time.Time) string {
	return fmt.Sprintf("timestamp >= toDateTime('%s 00:00:00') AND timestamp < toDateTime('%s 00:00:00')",
		conversiondomain.Day(start).Format(time.DateOnly), conversiondomain.Day(end).AddDate(0, 0, 1).Format(time.DateOnly))
}

func pageStatement(goals []string, start, end time.Time, a attribution) string {
	events := quote(append([]string{conversiondomain.PageView}, safeGoals(goals)...))
	return fmt.Sprintf(`SELECT toString(toDate(timestamp)) AS day, coalesce(properties.$pathname, '') AS path,
 coalesce(%[1]s, '') AS referrer, coalesce(%[2]s, '') AS utm, event, count() AS n
FROM events WHERE %[3]s AND event IN (%[4]s)
GROUP BY day, path, referrer, utm, event ORDER BY day, path, referrer, utm, event`, a.referrer, a.utm, window(start, end), events)
}

// sessionStatement counts distinct sessions with a page view per channel and
// day, labelled with the Session pseudo-event on AllPages.
func sessionStatement(start, end time.Time, a attribution) string {
	return fmt.Sprintf(`SELECT toString(toDate(timestamp)) AS day, '*' AS path,
 coalesce(%[1]s, '') AS referrer, coalesce(%[2]s, '') AS utm, '$session' AS kind, count(DISTINCT $session_id) AS n
FROM events WHERE %[3]s AND event = '$pageview'
GROUP BY day, path, referrer, utm, kind ORDER BY day, referrer, utm`, a.referrer, a.utm, window(start, end))
}

// goalStatement counts each goal's events per channel and day, on AllPages.
func goalStatement(goals []string, start, end time.Time, a attribution) string {
	return fmt.Sprintf(`SELECT toString(toDate(timestamp)) AS day, '*' AS path,
 coalesce(%[1]s, '') AS referrer, coalesce(%[2]s, '') AS utm, event, count() AS n
FROM events WHERE %[3]s AND event IN (%[4]s)
GROUP BY day, path, referrer, utm, event ORDER BY day, referrer, utm, event`, a.referrer, a.utm, window(start, end), quote(goals))
}

// safeGoals drops any name a statement must not carry, as a second guard behind
// the domain's check.
func safeGoals(goals []string) []string {
	out := make([]string, 0, len(goals))
	for _, g := range goals {
		if !strings.ContainsAny(g, `'\`) && g != "" {
			out = append(out, g)
		}
	}
	return out
}

// run reads the statement for days start through end. A result that reaches
// the row cap may be cut short, so its days are read again in two halves; one
// day that still reaches the cap is an error, not a silent truncation. A
// verification reads one result only.
func (s *Service) run(ctx context.Context, q Querier, build func(from, to time.Time) string, start, end time.Time, verify bool) ([]conversiondomain.Raw, error) {
	res, err := q.Query(ctx, fmt.Sprintf("%s LIMIT %d", build(start, end), rowCap))
	if err != nil {
		return nil, err
	}
	if len(res.Rows) >= rowCap && !verify {
		from, to := conversiondomain.Day(start), conversiondomain.Day(end)
		if !to.After(from) {
			return nil, fmt.Errorf("PostHog returned %d or more rows for %s", rowCap, from.Format(time.DateOnly))
		}
		mid := from.AddDate(0, 0, int(to.Sub(from).Hours()/24)/2)
		head, err := s.run(ctx, q, build, from, mid, verify)
		if err != nil {
			return nil, err
		}
		tail, err := s.run(ctx, q, build, mid.AddDate(0, 0, 1), to, verify)
		if err != nil {
			return nil, err
		}
		return append(head, tail...), nil
	}
	out := make([]conversiondomain.Raw, 0, len(res.Rows))
	for _, r := range res.Rows {
		raw, err := parseRow(r)
		if err != nil {
			return nil, err
		}
		out = append(out, raw)
	}
	return out, nil
}

// parseRow reads day, path, referrer, utm, event, count.
func parseRow(r []json.RawMessage) (conversiondomain.Raw, error) {
	if len(r) != 6 {
		return conversiondomain.Raw{}, fmt.Errorf("unexpected PostHog row of %d columns", len(r))
	}
	text := func(raw json.RawMessage) string {
		var v string
		_ = json.Unmarshal(raw, &v) // null and other types read as empty
		return v
	}
	var n json.Number
	if err := json.Unmarshal(r[5], &n); err != nil {
		var f string
		if json.Unmarshal(r[5], &f) != nil {
			return conversiondomain.Raw{}, err
		}
		n = json.Number(f)
	}
	count, err := strconv.Atoi(n.String())
	if err != nil {
		f, ferr := n.Float64()
		if ferr != nil {
			return conversiondomain.Raw{}, err
		}
		count = int(f)
	}
	day, err := time.Parse(time.DateOnly, text(r[0]))
	if err != nil {
		return conversiondomain.Raw{}, fmt.Errorf("unexpected PostHog day %q", text(r[0]))
	}
	return conversiondomain.Raw{Date: day, Path: text(r[1]), Referrer: text(r[2]), UTMSource: text(r[3]), Event: text(r[4]), Count: count}, nil
}

// Overview is a workspace's channels and pages over a window of days.
type Overview struct {
	Connected  bool
	Goals      []string
	Start, End time.Time
	Channels   []conversiondomain.Summary // most visits first
	AI         conversiondomain.Summary   // every AI assistant together
	Pages      []conversiondomain.Summary // most views first, at most top
}

// Overview sums the last days up to yesterday.
func (s *Service) Overview(ctx context.Context, ws uuid.UUID, days, top int) (Overview, error) {
	c, err := s.repo.Connection(ctx, ws)
	if apperror.Is(err, apperror.NotFound) {
		return Overview{}, nil
	}
	if err != nil {
		return Overview{}, err
	}
	if days < 1 || days > 90 {
		days = 28
	}
	end := conversiondomain.Day(s.now()).AddDate(0, 0, -1)
	start := end.AddDate(0, 0, -(days - 1))
	o := Overview{Connected: true, Goals: c.Goals(), Start: start, End: end}
	chTotals, err := s.repo.Totals(ctx, ws, conversionrepo.ByChannel, []string{conversiondomain.AllPages}, start, end)
	if err != nil {
		return o, err
	}
	o.Channels = conversiondomain.Summarize(chTotals, o.Goals)
	o.AI = conversiondomain.Summary{Key: "ai", Goals: map[string]int{}}
	for _, ch := range o.Channels {
		if !conversiondomain.IsAI(ch.Key) {
			continue
		}
		o.AI.Views += ch.Views
		o.AI.Sessions += ch.Sessions
		for g, n := range ch.Goals {
			o.AI.Goals[g] += n
		}
	}
	pageTotals, err := s.repo.Totals(ctx, ws, conversionrepo.ByPath, nil, start, end)
	if err != nil {
		return o, err
	}
	pageTotals = slices.DeleteFunc(pageTotals, func(t conversiondomain.Total) bool { return t.Key == conversiondomain.AllPages })
	o.Pages = conversiondomain.Summarize(pageTotals, o.Goals)
	if top > 0 && len(o.Pages) > top {
		o.Pages = o.Pages[:top]
	}
	return o, nil
}

// Pages returns the views and goal counts of the given page paths or URLs over
// the last days, one summary per page that has any, for a published story.
func (s *Service) Pages(ctx context.Context, ws uuid.UUID, pages []string, days int) ([]conversiondomain.Summary, error) {
	c, err := s.repo.Connection(ctx, ws)
	if apperror.Is(err, apperror.NotFound) || len(pages) == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if days < 1 || days > 90 {
		days = 28
	}
	paths := make([]string, 0, len(pages))
	for _, p := range pages {
		if u, err := url.Parse(p); err == nil && u.Path != "" {
			p = u.Path
		}
		paths = append(paths, conversiondomain.NormalizePath(p))
	}
	end := conversiondomain.Day(s.now()).AddDate(0, 0, -1)
	totals, err := s.repo.Totals(ctx, ws, conversionrepo.ByPath, paths, end.AddDate(0, 0, -(days-1)), end)
	if err != nil {
		return nil, err
	}
	return conversiondomain.Summarize(totals, c.Goals()), nil
}

// CompareWindow is how many days before a page went live its figures are
// measured over (the same window Search Console uses).
const CompareWindow = 28

// Published is a page that went live at a moment.
type Published struct {
	URL string
	At  time.Time
}

// PagePerformance is a page's views and goal events before it went live
// against since. Days say how many days each side covers, so the sides compare
// per day.
type PagePerformance struct {
	URL        string
	At         time.Time
	Through    time.Time
	Goals      []string
	Before     conversiondomain.Summary
	After      conversiondomain.Summary
	BeforeDays int
	AfterDays  int
}

// Performance compares each page's CompareWindow days before it went live with
// the days since, through the last day synced. It returns nothing when PostHog
// is not connected or has not synced yet. A page's address matches with or
// without a trailing slash, and a page live since the last synced day has no
// days to compare yet.
func (s *Service) Performance(ctx context.Context, ws uuid.UUID, pages []Published) ([]PagePerformance, error) {
	c, err := s.repo.Connection(ctx, ws)
	if apperror.Is(err, apperror.NotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	through := c.SyncedThrough()
	if through.IsZero() || len(pages) == 0 {
		return nil, nil
	}
	through = conversiondomain.Day(through)
	sum := func(path string, from, to time.Time) (conversiondomain.Summary, error) {
		if to.Before(from) {
			return conversiondomain.Summary{Key: path, Goals: map[string]int{}}, nil
		}
		totals, err := s.repo.Totals(ctx, ws, conversionrepo.ByPath, []string{path}, from, to)
		if err != nil {
			return conversiondomain.Summary{}, err
		}
		for _, r := range conversiondomain.Summarize(totals, c.Goals()) {
			if r.Key == path {
				return r, nil
			}
		}
		return conversiondomain.Summary{Key: path, Goals: map[string]int{}}, nil
	}
	out := make([]PagePerformance, 0, len(pages))
	for _, p := range pages {
		path := p.URL
		if u, err := url.Parse(p.URL); err == nil && u.Path != "" {
			path = u.Path
		}
		path = conversiondomain.NormalizePath(path)
		at := conversiondomain.Day(p.At)
		before, err := sum(path, at.AddDate(0, 0, -CompareWindow), at.AddDate(0, 0, -1))
		if err != nil {
			return nil, err
		}
		after, err := sum(path, at, through)
		if err != nil {
			return nil, err
		}
		afterDays := int(through.Sub(at).Hours()/24) + 1
		out = append(out, PagePerformance{
			URL: p.URL, At: p.At, Through: through, Goals: c.Goals(),
			Before: before, After: after, BeforeDays: CompareWindow, AfterDays: max(afterDays, 0),
		})
	}
	return out, nil
}
