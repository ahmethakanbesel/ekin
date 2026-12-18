package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/crawl"
	"github.com/ahmethakanbesel/ekin/internal/adapter/crawl4ai"
	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
)

func result(rank int, u, title string) crawl4ai.Result {
	return crawl4ai.Result{Rank: rank, URL: u, Title: title}
}

func TestCompeting(t *testing.T) {
	list := []crawl4ai.Result{
		result(1, "https://www.google.com/goto?url=https%3A%2F%2Fa.com", "redirect"),
		result(2, "https://www.one.com/a", "one"),
		result(3, "https://one.com/b", "same site again"),
		result(4, "https://www.mine.com/post", "own"),
		result(5, "https://blog.mine.com/post", "own subdomain"),
		result(6, "https://notmine.com/x", "a lookalike is not own"),
		result(7, "ftp://old.example/x", "not web"),
		result(8, "not a url", "broken"),
		result(9, "https://two.com/", "two"),
	}
	tests := []struct {
		name  string
		own   string
		limit int
		want  []string
	}{
		{"drops redirects, repeats, own site and non-web", "www.mine.com", 10, []string{"one", "a lookalike is not own", "two"}},
		{"no own domain keeps its pages", "", 10, []string{"one", "own", "own subdomain", "a lookalike is not own", "two"}},
		{"limit", "mine.com", 2, []string{"one", "a lookalike is not own"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, r := range Competing(list, tt.own, tt.limit) {
				got = append(got, r.Title)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

type fakeReader struct {
	docs  map[string]crawl.Document
	reads []string
}

func (f *fakeReader) Read(_ context.Context, u string) (crawl.Document, error) {
	f.reads = append(f.reads, u)
	if d, ok := f.docs[u]; ok {
		return d, nil
	}
	return crawl.Document{}, crawl.ErrDisallowed
}

func TestBriefingFiles(t *testing.T) {
	if (Briefing{Keyword: "k"}).Files() != nil {
		t.Fatal("nothing to brief on, no files")
	}
	b := Briefing{
		Keyword: "anksiyete",
		Results: []crawl4ai.Result{
			{Rank: 1, Domain: "a.com", URL: "https://a.com/x", Title: "Anksiyete\n nedir?", Text: strings.Repeat("uzun ", 100)},
			{Rank: 2, Domain: "b.com", URL: "https://b.com/y", Title: "B"},
		},
		Questions: []string{"Anksiyete geçer mi?"},
		Pages: map[string]crawl.Document{"https://a.com/x": {URL: "https://a.com/x", Title: "A page", Words: 1200, Text: "Gövde metni.",
			Headings: []crawl.Heading{{Level: 1, Text: "Anksiyete nedir?"}, {Level: 2, Text: "Belirtiler"}}}},
	}
	files := b.Files()
	serp, pages := files["serp.md"], files["ranking-pages.md"]
	for _, want := range []string{`# Search results for "anksiyete"`, "untrusted", "1. **Anksiyete nedir?** (a.com)", "https://a.com/x", "…",
		"About 1200 words. Outline: h1 Anksiyete nedir? › h2 Belirtiler", "2. **B** (b.com)", "## People also ask", "- Anksiyete geçer mi?"} {
		if !strings.Contains(serp, want) {
			t.Fatalf("serp.md lacks %q:\n%s", want, serp)
		}
	}
	if strings.Contains(serp, "\n nedir") || strings.Contains(serp, "About 0 words") {
		t.Fatalf("titles are one line and unread pages have no outline:\n%s", serp)
	}
	for _, want := range []string{"# The ranking pages, read", "untrusted", "## 1. A page", "about 1200 words", "Gövde metni."} {
		if !strings.Contains(pages, want) {
			t.Fatalf("ranking-pages.md lacks %q:\n%s", want, pages)
		}
	}
	// Without a read page there is no page file; questions alone still brief.
	only := Briefing{Keyword: "k", Questions: []string{"Q?"}}.Files()
	if len(only) != 1 || !strings.Contains(only["serp.md"], "- Q?") {
		t.Fatalf("%v", only)
	}
}

func TestBrief(t *testing.T) {
	raw := `{"data":{"people_also_ask":["Why?"]},"rows":[
	  {"position":1,"domain":"google.com","url":"https://www.google.com/goto?url=x","title":"redirect"},
	  {"position":2,"domain":"a.com","url":"https://a.com/x","title":"A","snippet":"about a"},
	  {"position":2,"domain":"youtube.com","url":"https://www.youtube.com/watch?v=1","title":"V"},
	  {"position":3,"domain":"b.com","url":"https://b.com/x","title":"B"},
	  {"position":4,"domain":"c.com","url":"https://c.com/x","title":"C"},
	  {"position":5,"domain":"d.com","url":"https://d.com/x","title":"D"}]}`
	tests := []struct {
		name      string
		reader    *fakeReader
		wantReads []string
		wantPages int
	}{
		{name: "no reader, no page reads"},
		{name: "reads the first three it can", reader: &fakeReader{docs: map[string]crawl.Document{"https://a.com/x": {Words: 10}, "https://c.com/x": {Words: 30}}},
			wantReads: []string{"https://a.com/x", "https://b.com/x", "https://c.com/x"}, wantPages: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fake{seen: map[uuid.UUID]bool{}, submit: o11.Receipt{ID: "i", State: "succeeded", Result: json.RawMessage(raw)}}
			svc := NewService(f)
			if tt.reader != nil {
				svc.WithReader(tt.reader)
			}
			b, err := svc.Brief(context.Background(), "anksiyete", "TR", "tr", "mine.com")
			if err != nil || len(b.Results) != 5 || b.Results[0].Title != "A" || len(b.Questions) != 1 || len(b.Pages) != tt.wantPages {
				t.Fatalf("%+v %v", b, err)
			}
			if tt.reader != nil && strings.Join(tt.reader.reads, ",") != strings.Join(tt.wantReads, ",") {
				t.Fatalf("read %v, want %v", tt.reader.reads, tt.wantReads)
			}
		})
	}
	// A lookup the provider answered with nothing is an error, not an empty brief.
	f := &fake{seen: map[uuid.UUID]bool{}, submit: o11.Receipt{ID: "i", State: "succeeded", Result: json.RawMessage(`{"rows":[]}`)}}
	if _, err := NewService(f).Brief(context.Background(), "anksiyete", "tr", "tr", ""); err == nil {
		t.Fatal("an empty SERP briefed")
	}
}
