package research

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/dataforseo"
	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
)

func result(rank int, u, title string) dataforseo.Result {
	return dataforseo.Result{Rank: rank, URL: u, Title: title}
}

func TestCompeting(t *testing.T) {
	list := []dataforseo.Result{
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

func TestSERPMarkdown(t *testing.T) {
	if SERPMarkdown("k", nil) != "" {
		t.Fatal("no results, no briefing")
	}
	md := SERPMarkdown("anksiyete", []dataforseo.Result{{Rank: 1, Domain: "a.com", URL: "https://a.com/x", Title: "Anksiyete\n nedir?", Text: strings.Repeat("uzun ", 100)}})
	for _, want := range []string{`# Search results for "anksiyete"`, "untrusted", "1. **Anksiyete nedir?** (a.com)", "https://a.com/x", "…"} {
		if !strings.Contains(md, want) {
			t.Fatalf("missing %q in:\n%s", want, md)
		}
	}
	if strings.Contains(md, "\n nedir") {
		t.Fatal("titles are one line")
	}
}

func TestSERPBrief(t *testing.T) {
	raw := `[{"items":[
	  {"type":"organic","rank_group":1,"domain":"www.google.com","url":"https://www.google.com/goto?url=x","title":"redirect"},
	  {"type":"organic","rank_group":2,"domain":"a.com","url":"https://a.com/x","title":"A","description":"about a"},
	  {"type":"people_also_ask","items":[]}]}]`
	f := &fake{seen: map[uuid.UUID]bool{}, submit: o11.Receipt{ID: "i", State: "succeeded", Result: json.RawMessage(raw)}}
	md, err := NewService(f).SERPBrief(context.Background(), "anksiyete", tr, "mine.com")
	if err != nil || !strings.Contains(md, "**A** (a.com)") || strings.Contains(md, "redirect") {
		t.Fatalf("%q %v", md, err)
	}
}
