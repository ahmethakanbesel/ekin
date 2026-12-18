package conversion

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestClassify(t *testing.T) {
	tests := []struct{ referrer, utm, own, want string }{
		{"chatgpt.com", "", "", "chatgpt"},
		{"https://chatgpt.com/", "", "", "chatgpt"},
		{"chat.openai.com", "", "", "chatgpt"},
		{"www.perplexity.ai", "", "", "perplexity"},
		{"gemini.google.com", "", "", "gemini"},
		{"claude.ai", "", "", "claude"},
		{"copilot.microsoft.com", "", "", "copilot"},
		{"www.google.com", "", "", "google"},
		{"google.com.tr", "", "", "google"},
		{"mail.google.com", "", "", Other},
		{"fr.search.yahoo.com", "", "", "yahoo"},
		{"m.facebook.com", "", "", "facebook"},
		{"t.co", "", "", "x"},
		{"notgoogle.com", "", "", Other},
		{"example.org", "", "", Other},
		{"$direct", "", "", Direct},
		{"", "", "", Direct},
		{"", "newsletter", "", Campaign},
		{"", "chatgpt.com", "", "chatgpt"},                  // the browser stripped the referrer, the link names it
		{"example.org", "chatgpt.com", "", Other},           // a known referrer is not overridden by a tag on other sites
		{"acme.com", "", "https://www.acme.com/", Internal}, // the site's own pages
		{"blog.acme.com", "", "acme.com", Internal},
		{"evilacme.com", "", "acme.com", Other},
	}
	for _, tc := range tests {
		if got := Classify(tc.referrer, tc.utm, tc.own); got != tc.want {
			t.Errorf("Classify(%q, %q, %q) = %q, want %q", tc.referrer, tc.utm, tc.own, got, tc.want)
		}
	}
	for _, c := range []string{"chatgpt", "gemini"} {
		if !IsAI(c) {
			t.Fatal(c)
		}
	}
	if IsAI("google") || IsAI(Direct) {
		t.Fatal("search and direct are not AI")
	}
}

func TestNormalizePath(t *testing.T) {
	for in, want := range map[string]string{
		"": "/", "/": "/", "/blog/post/": "/blog/post", "/blog/post?utm=1#x": "/blog/post", "blog/x": "/blog/x", "//": "/", "/?a=1": "/",
	} {
		if got := NormalizePath(in); got != want {
			t.Errorf("NormalizePath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseGoals(t *testing.T) {
	got, err := ParseGoals([]string{" signup_completed ", "signup_completed", "", "demo request"})
	if err != nil || !slices.Equal(got, []string{"signup_completed", "demo request"}) {
		t.Fatal(got, err)
	}
	for name, in := range map[string][]string{
		"quote":     {"a'b"},
		"backslash": {`a\b`},
		"pageview":  {PageView},
		"too long":  {string(make([]byte, 101))},
		"leading":   {" -x"},
	} {
		if _, err := ParseGoals(in); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	many := make([]string, MaxGoals+1)
	for i := range many {
		many[i] = "e" + string(rune('a'+i))
	}
	if _, err := ParseGoals(many); err == nil {
		t.Error("too many goals accepted")
	}
}

func TestConnection(t *testing.T) {
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	ws := uuid.New()
	for _, tc := range []struct{ name, region, project string }{{"region", "ap", "1"}, {"project", "eu", "abc"}, {"empty project", "eu", ""}} {
		if _, err := Connect(ws, tc.region, tc.project, "sealed", nil, uuid.Nil, now); err == nil {
			t.Errorf("%s accepted", tc.name)
		}
	}
	if _, err := Connect(ws, "eu", "1", "", nil, uuid.Nil, now); err == nil {
		t.Error("no key accepted")
	}
	c, err := Connect(ws, "eu", "123", "sealed", []string{"signup"}, uuid.Nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if !c.Due(now) {
		t.Fatal("a new connection is due")
	}
	start, end, ok := c.Window(now)
	if !ok || !end.Equal(Day(now).Add(-day)) || !start.Equal(Day(now).Add(-Backfill)) {
		t.Fatalf("first window %v %v", start, end)
	}
	c.Synced(end, now)
	if c.Due(now.Add(time.Hour)) || !c.Due(now.Add(SyncEvery)) {
		t.Fatal("sync cadence")
	}
	later := now.Add(48 * time.Hour)
	start, end, ok = c.Window(later)
	if !ok || !start.Equal(Day(end).Add(-Settle+day)) && !start.Before(end) {
		t.Fatalf("settle window %v %v", start, end)
	}

	// Changing goals or the key keeps the figures; another project drops them.
	if restart, err := c.Reconfigure("eu", "123", "", []string{"purchase"}, later); err != nil || restart || c.SealedKey() != "sealed" || c.Goals()[0] != "purchase" || c.SyncedThrough().IsZero() {
		t.Fatalf("goals change: restart=%v err=%v", restart, err)
	}
	if restart, err := c.Reconfigure("eu", "999", "new", nil, later); err != nil || !restart || c.SealedKey() != "new" || !c.SyncedThrough().IsZero() || !c.Due(later) {
		t.Fatalf("project change: restart=%v err=%v", restart, err)
	}
	if _, err := c.Reconfigure("eu", "bad", "", nil, later); err == nil || c.ProjectID() != "999" {
		t.Fatal("an invalid change must leave the connection as it was")
	}
	back, err := Rehydrate(c.Snapshot())
	if err != nil || back.ProjectID() != "999" || back.SealedKey() != "new" {
		t.Fatal(back, err)
	}
	c.Failed("boom", later)
	if c.LastError() != "boom" || c.Due(later.Add(time.Hour)) {
		t.Fatal("a failed sync waits like a success")
	}
}

func TestAggregateAndSummarize(t *testing.T) {
	d := time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)
	raw := []Raw{
		{d, "/blog/a/", "chatgpt.com", "", PageView, 10},
		{d, "/blog/a", "chatgpt.com", "utm", PageView, 5}, // same page and channel: merged
		{d, "/blog/a", "chatgpt.com", "", "signup", 3},
		{d, "/blog/a", "www.google.com", "", PageView, 40},
		{d, "/blog/a", "www.google.com", "", "signup", 1},
		{d, "/blog/a", "www.google.com", "", "ignored_event", 9},
		{d, "/blog/a", "acme.com", "", PageView, 7},
		{d, "/blog/a", "", "", PageView, 0}, // nothing to count
	}
	rows := Aggregate(raw, "acme.com")
	if len(rows) != 6 {
		t.Fatalf("rows = %+v", rows)
	}
	var totals []Total
	for _, r := range rows {
		totals = append(totals, Total{Key: r.Channel, Event: r.Event, Count: r.Count})
	}
	sum := Summarize(totals, []string{"signup"})
	if len(sum) != 3 || sum[0].Key != "google" || sum[0].Views != 40 || sum[1].Key != "chatgpt" || sum[1].Views != 15 || sum[1].Conversions("signup") != 3 {
		t.Fatalf("summary = %+v", sum)
	}
	if got := sum[1].Rate("signup"); got != 0.2 {
		t.Fatalf("rate = %v", got)
	}
	if _, ok := sum[0].Goals["ignored_event"]; ok {
		t.Fatal("an event that is not a goal was counted")
	}
	if sum[2].Key != Internal || (Summary{}).Rate("x") != 0 {
		t.Fatalf("internal/zero views: %+v", sum[2])
	}
}

func TestSummarizeUsesSessionsForRates(t *testing.T) {
	totals := []Total{
		{"chatgpt", PageView, 30}, {"chatgpt", Session, 10}, {"chatgpt", "signup", 2},
		{"google", PageView, 100}, {"google", "signup", 5}, // no sessions known: views
	}
	sum := Summarize(totals, []string{"signup"})
	if len(sum) != 2 || sum[0].Key != "google" || sum[0].Visits() != 100 || sum[1].Sessions != 10 || sum[1].Visits() != 10 {
		t.Fatalf("%+v", sum)
	}
	if sum[1].Rate("signup") != 0.2 || sum[0].Rate("signup") != 0.05 {
		t.Fatalf("rates %v %v", sum[1].Rate("signup"), sum[0].Rate("signup"))
	}
}
