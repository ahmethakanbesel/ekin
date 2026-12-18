package site

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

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
		out = append(out, Related{URL: p.URL, Title: p.Title, Words: p.Words, Targets: containsAll(head, words)})
	}
	slices.SortStableFunc(out, func(a, b Related) int {
		switch {
		case a.Targets != b.Targets:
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
