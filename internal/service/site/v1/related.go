package site

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	sitedomain "github.com/ahmethakanbesel/ekin/internal/domain/site/v1"
	siterepo "github.com/ahmethakanbesel/ekin/internal/repository/site/v1"
	"github.com/ahmethakanbesel/ekin/pkg/fold"
)

// Related is a page of the site that already covers a keyword.
type Related struct {
	URL   string
	Title string
	Words int
	// Targets is true when the page's title or main heading holds every word
	// of the keyword: it is written for the topic, and a new page on it would
	// compete with it for the same searches.
	Targets bool
	// Leads is true when the keyword's topic words all sit in the opening phrase
	// of the page's title or main heading, before its first question mark, colon
	// or dash. It is the page the keyword is about: "Vaka formülasyonu nedir? Adım
	// adım örnek" leads for "vaka formülasyonu nedir", while "Anamnez nedir?
	// Psikolojik anamnez formu" only mentions "psikoloji" and does not lead for it.
	// Changes to a page rest on this, because a wrong page is worse than none.
	Leads bool
}

// fillers are the words of a keyword that name no topic.
var fillers = map[string]bool{
	"nedir": true, "nasıl": true, "neden": true, "için": true, "ile": true, "veya": true, "nelerdir": true, "midir": true,
	"what": true, "how": true, "why": true, "the": true, "and": true, "for": true, "with": true, "are": true,
}

// opening is the first phrase of a title or heading.
func opening(s string) string {
	if i := strings.IndexAny(s, "?:|—–·"); i >= 0 {
		s = s[:i]
	}
	if i := strings.Index(s, " - "); i >= 0 {
		s = s[:i]
	}
	return s
}

// leads reports whether every topic word of the keyword sits in the opening
// phrase of the title or the main heading.
func leads(words []string, title string, h1 []string) bool {
	var topic []string
	for _, w := range words {
		if !fillers[w] {
			topic = append(topic, w)
		}
	}
	if len(topic) == 0 {
		return false
	}
	if containsAll(fold.String(opening(title)), topic) {
		return true
	}
	return len(h1) > 0 && containsAll(fold.String(opening(h1[0])), topic)
}

// minWord is the shortest keyword word that counts: shorter ones ("ve", "bir")
// say nothing about a topic.
const minWord = 3

// Related returns the pages of the latest crawl that already cover every word
// of keyword in their title, main heading, description and address together,
// pages that target it first. A page is only found when its title or address
// holds the keyword's longest word; one that mentions the topic only in its
// text or description is not seen. Words are compared folded and by containment, so an
// inflected form ("anksiyetenin") still matches its stem. Pages that redirect,
// fail, are not HTML or are noindex are skipped. It returns nothing for a
// keyword with no word long enough to compare. At most limit pages.
func (s *Service) Related(ctx context.Context, ws uuid.UUID, keyword string, limit int) ([]Related, error) {
	var words []string
	for _, w := range strings.Fields(fold.String(keyword)) {
		if len([]rune(w)) >= minWord {
			words = append(words, w)
		}
	}
	if len(words) == 0 || limit <= 0 {
		return nil, nil
	}
	// The repository narrows by one folded term in the address or title: the
	// longest word is the most selective.
	rarest := slices.MaxFunc(words, func(a, b string) int { return len([]rune(a)) - len([]rune(b)) })
	rows, _, err := s.repo.Pages(ctx, ws, siterepo.PageFilter{Query: rarest, Limit: siterepo.MaxListLimit})
	if err != nil {
		return nil, err
	}
	var out []Related
	for _, r := range rows {
		p := r.Page
		if !p.HTML() || p.Noindex {
			continue
		}
		head := fold.String(p.Title + " " + strings.Join(p.H1, " "))
		all := head + " " + fold.String(p.Description+" "+p.URL)
		if !containsAll(all, words) {
			continue
		}
		out = append(out, Related{URL: p.URL, Title: p.Title, Words: p.Words, Targets: containsAll(head, words), Leads: leads(words, p.Title, p.H1)})
	}
	slices.SortStableFunc(out, func(a, b Related) int {
		if a.Targets != b.Targets {
			if a.Targets {
				return -1
			}
			return 1
		}
		return strings.Compare(a.URL, b.URL)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func containsAll(haystack string, words []string) bool {
	for _, w := range words {
		if !strings.Contains(haystack, w) {
			return false
		}
	}
	return true
}

// Titles are the titles of the site's indexable pages from the latest crawl,
// at most limit, each once: what a planner reads to avoid writing what the site
// already says.
func (s *Service) Titles(ctx context.Context, ws uuid.UUID, limit int) ([]string, error) {
	rows, _, err := s.repo.Pages(ctx, ws, siterepo.PageFilter{Class: sitedomain.ClassOK, Limit: siterepo.MaxListLimit})
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, r := range rows {
		t := strings.TrimSpace(r.Title)
		if !r.HTML() || r.Noindex || t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}
