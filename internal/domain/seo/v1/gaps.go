package seo

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// Query is what searchers typed to reach the site over a window, as Search
// Console reports it.
type Query struct {
	Text        string
	Clicks      int
	Impressions int
	Position    float64 // average position, 1 is the top
}

// Striking distance: a query ranking just below the first results is the
// cheapest traffic to win, because the site already has a page Google finds
// relevant. Above NearTop a page is doing its job; below FarOff it is not
// really competing.
const (
	NearTop = 4.0
	FarOff  = 30.0
)

// StrikingDistance picks up to n queries the site shows for but ranks
// between NearTop and FarOff for, with at least minImpressions in the window.
// Queries already in the pool (known, any status, any word order), brand
// queries and queries too short to be a topic are skipped. The ones that
// would gain most come first: more impressions, nearer the top.
func StrikingDistance(queries []Query, known []string, brand string, minImpressions, n int) []Candidate {
	seen := map[string]bool{}
	for _, k := range known {
		seen[wordKey(k)] = true
	}
	brand = strings.ToLower(strings.TrimSpace(brand))
	type scored struct {
		q     Query
		score float64
	}
	var list []scored
	for _, q := range queries {
		q.Text = strings.Join(strings.Fields(q.Text), " ")
		key := wordKey(q.Text)
		switch {
		case key == "" || seen[key]:
			continue
		case len(strings.Fields(q.Text)) < 2:
			continue
		case brand != "" && strings.Contains(lower(q.Text), brand):
			continue
		case q.Impressions < minImpressions || q.Position <= NearTop || q.Position > FarOff:
			continue
		}
		seen[key] = true
		list = append(list, scored{q, float64(q.Impressions) * NearTop / q.Position})
	}
	slices.SortStableFunc(list, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.score, a.score), strings.Compare(a.q.Text, b.q.Text))
	})
	out := make([]Candidate, 0, min(n, len(list)))
	for _, s := range list[:min(n, len(list))] {
		out = append(out, Candidate{Keyword: s.q.Text, Volume: s.q.Impressions, Difficulty: -1, From: "search console",
			Note: fmt.Sprintf("Search Console: shown %d times at position %.0f, %d clicks. A page already ranks, so a better answer can reach the first page.",
				s.q.Impressions, s.q.Position, s.q.Clicks)})
	}
	return out
}
