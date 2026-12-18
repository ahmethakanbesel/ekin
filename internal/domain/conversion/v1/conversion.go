// Package conversion models what PostHog tells Ekin about a workspace's
// visitors: daily page views and goal events per page and traffic channel,
// kept as aggregates only, and which channel each visit came from, including
// AI assistants. Ekin never keeps visitor-level events.
package conversion

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/pkg/timeutil"
)

// PageView is PostHog's page view event.
const PageView = "$pageview"

// Session is the pseudo-event that counts distinct sessions: stored on
// AllPages rows, per channel, where a session counts once however many pages it
// viewed. Page rows count page views instead.
const Session = "$session"

// AllPages is the path of rows that cover the whole site.
const AllPages = "*"

// Sync bounds.
const (
	Backfill  = 90 * 24 * time.Hour
	Settle    = 3 * 24 * time.Hour
	SyncEvery = 24 * time.Hour
	day       = 24 * time.Hour
	// MaxGoals bounds the events a workspace counts as conversions.
	MaxGoals = 10
)

// Day is t's UTC date at midnight.
func Day(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

var (
	projectPattern = regexp.MustCompile(`^[0-9]{1,12}$`)
	// eventPattern is what a goal event may be called. It keeps quotes and
	// backslashes out, so a name can sit in a query as a plain literal.
	eventPattern = regexp.MustCompile(`^[A-Za-z0-9_$][A-Za-z0-9_$.:\- ]{0,99}$`)
)

// ParseGoals checks the events counted as conversions.
func ParseGoals(in []string) ([]string, error) {
	var out []string
	for _, g := range in {
		g = strings.TrimSpace(g)
		if g == "" || slices.Contains(out, g) {
			continue
		}
		if !eventPattern.MatchString(g) || g == PageView {
			return nil, apperror.New(apperror.ValidationFailed, "a goal is a PostHog event name such as signup_completed")
		}
		out = append(out, g)
	}
	if len(out) > MaxGoals {
		return nil, apperror.New(apperror.ValidationFailed, "at most 10 goals")
	}
	return out, nil
}

// Connection is a workspace's PostHog project. The API key is sealed
// (pkg/secretbox); this type never sees it in clear.
type Connection struct {
	workspaceID   uuid.UUID
	region        string
	projectID     string
	sealedKey     string
	goals         []string
	connectedBy   uuid.UUID
	connectedAt   time.Time
	syncedThrough time.Time
	lastSyncAt    time.Time
	lastError     string
	updatedAt     time.Time
}

// Connect stores a connection. region is eu or us.
func Connect(ws uuid.UUID, region, projectID, sealedKey string, goals []string, by uuid.UUID, now time.Time) (*Connection, error) {
	if ws == uuid.Nil || sealedKey == "" {
		return nil, apperror.New(apperror.ValidationFailed, "workspace and API key are required")
	}
	if region != "eu" && region != "us" {
		return nil, apperror.New(apperror.ValidationFailed, "region must be eu or us")
	}
	if !projectPattern.MatchString(projectID) {
		return nil, apperror.New(apperror.ValidationFailed, "the project ID is the number in PostHog's project settings")
	}
	goals, err := ParseGoals(goals)
	if err != nil {
		return nil, err
	}
	now = timeutil.Normalize(now)
	return &Connection{workspaceID: ws, region: region, projectID: projectID, sealedKey: sealedKey, goals: goals,
		connectedBy: by, connectedAt: now, updatedAt: now}, nil
}

// Reconfigure changes the project, key and goals, and reports whether the
// figures kept so far belong to another project (and must be dropped).
// An empty sealedKey keeps the key.
func (c *Connection) Reconfigure(region, projectID, sealedKey string, goals []string, now time.Time) (restart bool, err error) {
	next, err := Connect(c.workspaceID, region, projectID, cmpOr(sealedKey, c.sealedKey), goals, c.connectedBy, now)
	if err != nil {
		return false, err
	}
	restart = region != c.region || projectID != c.projectID
	c.region, c.projectID, c.sealedKey, c.goals, c.updatedAt = next.region, next.projectID, next.sealedKey, next.goals, next.updatedAt
	if restart {
		c.syncedThrough, c.lastSyncAt, c.lastError = time.Time{}, time.Time{}, ""
	}
	return restart, nil
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Window is the days the next sync fetches, through yesterday.
func (c *Connection) Window(now time.Time) (start, end time.Time, ok bool) {
	today := Day(now)
	end = today.Add(-day)
	start = today.Add(-Backfill)
	if !c.syncedThrough.IsZero() {
		if again := Day(c.syncedThrough).Add(-Settle + day); again.After(start) {
			start = again
		}
	}
	return start, end, !start.After(end)
}

// Synced records a sync that fetched through end.
func (c *Connection) Synced(end, now time.Time) {
	now = timeutil.Normalize(now)
	c.syncedThrough, c.lastSyncAt, c.lastError, c.updatedAt = Day(end), now, "", now
}

// Failed records a failed sync; the next try waits SyncEvery.
func (c *Connection) Failed(reason string, now time.Time) {
	if len(reason) > 2000 {
		reason = reason[:2000]
	}
	now = timeutil.Normalize(now)
	c.lastSyncAt, c.lastError, c.updatedAt = now, reason, now
}

// Due reports whether a sync is due at now.
func (c *Connection) Due(now time.Time) bool {
	return c.lastSyncAt.IsZero() || !now.Before(c.lastSyncAt.Add(SyncEvery))
}

func (c *Connection) WorkspaceID() uuid.UUID   { return c.workspaceID }
func (c *Connection) Region() string           { return c.region }
func (c *Connection) ProjectID() string        { return c.projectID }
func (c *Connection) SealedKey() string        { return c.sealedKey }
func (c *Connection) Goals() []string          { return slices.Clone(c.goals) }
func (c *Connection) ConnectedBy() uuid.UUID   { return c.connectedBy }
func (c *Connection) ConnectedAt() time.Time   { return c.connectedAt }
func (c *Connection) SyncedThrough() time.Time { return c.syncedThrough }
func (c *Connection) LastSyncAt() time.Time    { return c.lastSyncAt }
func (c *Connection) LastError() string        { return c.lastError }
func (c *Connection) UpdatedAt() time.Time     { return c.updatedAt }

// Snapshot is a Connection's stored form.
type Snapshot struct {
	WorkspaceID, ConnectedBy                          uuid.UUID
	Region, ProjectID, SealedKey, LastError           string
	Goals                                             []string
	ConnectedAt, SyncedThrough, LastSyncAt, UpdatedAt time.Time
}

func (c *Connection) Snapshot() Snapshot {
	return Snapshot{WorkspaceID: c.workspaceID, ConnectedBy: c.connectedBy, Region: c.region, ProjectID: c.projectID,
		SealedKey: c.sealedKey, Goals: slices.Clone(c.goals), LastError: c.lastError, ConnectedAt: c.connectedAt,
		SyncedThrough: c.syncedThrough, LastSyncAt: c.lastSyncAt, UpdatedAt: c.updatedAt}
}

// Rehydrate rebuilds a stored Connection.
func Rehydrate(sn Snapshot) (*Connection, error) {
	c, err := Connect(sn.WorkspaceID, sn.Region, sn.ProjectID, sn.SealedKey, sn.Goals, sn.ConnectedBy, sn.ConnectedAt)
	if err != nil {
		return nil, apperror.New(apperror.InternalError, "stored PostHog connection is invalid")
	}
	c.lastError = sn.LastError
	c.syncedThrough, c.lastSyncAt, c.updatedAt = timeutil.Normalize(sn.SyncedThrough), timeutil.Normalize(sn.LastSyncAt), timeutil.Normalize(sn.UpdatedAt)
	return c, nil
}

// Channels a visit can come from.
const (
	Direct   = "direct"
	Internal = "internal" // navigation from another page of the site
	Campaign = "campaign" // a tagged link whose source is not a known site
	Other    = "other"
)

// aiHosts maps referring domains (and utm_source values) of AI assistants to a
// channel. Answer engines often strip the referrer, so these counts are a floor.
var aiHosts = map[string]string{
	"chatgpt.com": "chatgpt", "chat.openai.com": "chatgpt", "openai.com": "chatgpt",
	"perplexity.ai": "perplexity", "www.perplexity.ai": "perplexity",
	"gemini.google.com": "gemini", "bard.google.com": "gemini",
	"claude.ai":             "claude",
	"copilot.microsoft.com": "copilot", "copilot.com": "copilot",
	"grok.com": "grok", "x.ai": "grok",
	"chat.deepseek.com": "deepseek", "deepseek.com": "deepseek",
	"you.com": "you", "kagi.com": "kagi", "phind.com": "phind",
}

// AIChannels are the channels that are AI assistants.
var AIChannels = []string{"chatgpt", "perplexity", "gemini", "claude", "copilot", "grok", "deepseek", "you", "kagi", "phind"}

// IsAI reports whether a channel is an AI assistant.
func IsAI(channel string) bool { return slices.Contains(AIChannels, channel) }

// sites maps registrable names to their channel; a referring domain matches
// when it is the name or ends with "."+name.
var sites = []struct{ suffix, channel string }{
	{"google.", "google"}, {"bing.com", "bing"}, {"duckduckgo.com", "duckduckgo"}, {"yandex.", "yandex"},
	{"yahoo.com", "yahoo"}, {"ecosia.org", "ecosia"}, {"search.brave.com", "brave"}, {"baidu.com", "baidu"},
	{"youtube.com", "youtube"}, {"youtu.be", "youtube"}, {"linkedin.com", "linkedin"}, {"lnkd.in", "linkedin"},
	{"facebook.com", "facebook"}, {"instagram.com", "instagram"}, {"reddit.com", "reddit"},
	{"twitter.com", "x"}, {"x.com", "x"}, {"t.co", "x"},
}

func host(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if strings.Contains(s, "://") {
		if u, err := url.Parse(s); err == nil {
			s = u.Hostname()
		}
	}
	return strings.TrimPrefix(strings.TrimSuffix(s, "."), "www.")
}

// Classify names the channel of a visit from its entry referring domain and
// utm_source. own is the workspace site's domain: a visit referred by it is
// internal navigation.
func Classify(referrer, utmSource, own string) string {
	r, u, o := host(referrer), host(utmSource), host(own)
	if r == "$direct" {
		r = ""
	}
	if r != "" {
		if o != "" && (r == o || strings.HasSuffix(r, "."+o)) {
			return Internal
		}
		if c, ok := aiHosts[r]; ok {
			return c
		}
		for _, s := range sites {
			if strings.HasSuffix(s.suffix, ".") { // any country's domain: google.com, google.com.tr
				if strings.HasPrefix(r, s.suffix) {
					return s.channel
				}
				continue
			}
			if r == s.suffix || strings.HasSuffix(r, "."+s.suffix) {
				return s.channel
			}
		}
	}
	if c, ok := aiHosts[u]; ok && r == "" { // the browser stripped the referrer but the link names its source
		return c
	}
	switch {
	case r != "":
		return Other
	case u != "":
		return Campaign
	}
	return Direct
}

// NormalizePath reduces a page path to the key pages are stored under: no query
// or fragment, no trailing slash except the root.
func NormalizePath(p string) string {
	p = strings.TrimSpace(p)
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	if len(p) > 1 {
		p = strings.TrimRight(p, "/")
		if p == "" {
			p = "/"
		}
	}
	return p
}

// Raw is one PostHog result row before classification.
type Raw struct {
	Date      time.Time
	Path      string
	Referrer  string
	UTMSource string
	Event     string
	Count     int
}

// Row is one day's count of an event on a page from a channel.
type Row struct {
	Date    time.Time
	Path    string
	Channel string
	Event   string
	Count   int
}

type rowKey struct {
	day            int64
	path, ch, evnt string
}

// Aggregate classifies raw rows and merges those that fall on the same day,
// page, channel and event.
func Aggregate(raw []Raw, own string) []Row {
	idx := map[rowKey]int{}
	var out []Row
	for _, r := range raw {
		if r.Count <= 0 || r.Event == "" {
			continue
		}
		path := AllPages
		if r.Path != AllPages {
			path = NormalizePath(r.Path)
		}
		row := Row{Date: Day(r.Date), Path: path, Channel: Classify(r.Referrer, r.UTMSource, own), Event: r.Event, Count: r.Count}
		k := rowKey{row.Date.Unix(), row.Path, row.Channel, row.Event}
		if i, ok := idx[k]; ok {
			out[i].Count += row.Count
			continue
		}
		idx[k] = len(out)
		out = append(out, row)
	}
	return out
}

// Total is a count of an event under a key (a channel or a page).
type Total struct {
	Key   string
	Event string
	Count int
}

// Summary is what a channel or page did: its views, the sessions behind them
// (channel rows only), and each goal's count.
type Summary struct {
	Key      string
	Views    int
	Sessions int
	Goals    map[string]int
}

// Conversions is the count of one goal.
func (s Summary) Conversions(goal string) int { return s.Goals[goal] }

// Visits is what rates are taken against: sessions where known, else views.
func (s Summary) Visits() int {
	if s.Sessions > 0 {
		return s.Sessions
	}
	return s.Views
}

// Rate is a goal's conversions per visit, 0 without visits.
func (s Summary) Rate(goal string) float64 {
	if s.Visits() == 0 {
		return 0
	}
	return float64(s.Goals[goal]) / float64(s.Visits())
}

// Summarize groups totals by key, most visits first (then most conversions of
// the first goal, then key). Only the listed goals are counted.
func Summarize(totals []Total, goals []string) []Summary {
	byKey := map[string]*Summary{}
	var order []string
	for _, t := range totals {
		s, ok := byKey[t.Key]
		if !ok {
			s = &Summary{Key: t.Key, Goals: map[string]int{}}
			byKey[t.Key], order = s, append(order, t.Key)
		}
		switch {
		case t.Event == PageView:
			s.Views += t.Count
		case t.Event == Session:
			s.Sessions += t.Count
		case slices.Contains(goals, t.Event):
			s.Goals[t.Event] += t.Count
		}
	}
	out := make([]Summary, 0, len(order))
	for _, k := range order {
		out = append(out, *byKey[k])
	}
	slices.SortFunc(out, func(a, b Summary) int {
		switch {
		case a.Visits() != b.Visits():
			return b.Visits() - a.Visits()
		case len(goals) > 0 && a.Goals[goals[0]] != b.Goals[goals[0]]:
			return b.Goals[goals[0]] - a.Goals[goals[0]]
		}
		return strings.Compare(a.Key, b.Key)
	})
	return out
}
