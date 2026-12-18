// Package crawl4ai builds parameters for, and parses results of, the Google
// search tool o11 resells from Crawl4AI. It performs no I/O and spends nothing:
// submission goes through the usage service so every call is reserved and settled
// in the ledger.
//
// It is used rather than DataForSEO's SERP tools because those answer every
// Turkish organic result with a Google redirect token (google.com/goto?url=…)
// that names no page, while this one returns the page addresses, the same ranking
// and the "People also ask" questions, for about $0.0005 a lookup.
package crawl4ai

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

// ToolGoogleSERP is the o11 tool ID.
const ToolGoogleSERP = "crawl4ai.google.serp.organic"

// Ceiling is the most one lookup may cost, in micro-USD: the price is variable
// ($0.001 per Crawl4AI credit, about half a credit a lookup), so it leaves
// room for a few.
const Ceiling int64 = 2_000

const (
	maxQuery = 512
	// MaxQuestions is how many "People also ask" questions a SERP keeps.
	MaxQuestions = 8
)

// Params builds the lookup for a keyword in a market: a two-letter country (gl)
// and an interface language (hl), and the spending ceiling.
func Params(keyword, country, language string) (map[string]any, int64, error) {
	keyword = strings.Join(strings.Fields(keyword), " ")
	country, language = strings.ToLower(strings.TrimSpace(country)), strings.ToLower(strings.TrimSpace(language))
	switch {
	case keyword == "":
		return nil, 0, errors.New("crawl4ai: empty keyword")
	case utf8.RuneCountInString(keyword) > maxQuery:
		return nil, 0, errors.New("crawl4ai: keyword is longer than 512 characters")
	case len(country) != 2:
		return nil, 0, errors.New("crawl4ai: a two-letter country is required")
	case len(language) < 2:
		return nil, 0, errors.New("crawl4ai: a language is required")
	}
	return map[string]any{"q": keyword, "country": country, "language": language}, Ceiling, nil
}

// Result is one organic result.
type Result struct {
	Rank   int
	Domain string
	URL    string
	Title  string
	Text   string
}

// SERP is a parsed Google results page.
type SERP struct {
	Results   []Result
	Questions []string
}

// Parse reads a lookup's result. Rows without an address are dropped, the
// questions are in order without repeats (at most MaxQuestions), and a page
// with no organic rows is an error: it means the provider had nothing, not that
// no one ranks.
func Parse(raw json.RawMessage) (SERP, error) {
	var env struct {
		Data struct {
			Questions []string `json:"people_also_ask"`
		} `json:"data"`
		Rows []struct {
			Rank   int    `json:"position"`
			Domain string `json:"domain"`
			URL    string `json:"url"`
			Title  string `json:"title"`
			Snip   string `json:"snippet"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return SERP{}, errors.New("crawl4ai: unreadable result")
	}
	var out SERP
	for _, r := range env.Rows {
		if r.URL == "" {
			continue
		}
		out.Results = append(out.Results, Result{Rank: r.Rank, Domain: r.Domain, URL: r.URL, Title: r.Title, Text: r.Snip})
	}
	if len(out.Results) == 0 {
		return SERP{}, errors.New("crawl4ai: no organic results")
	}
	seen := map[string]bool{}
	for _, q := range env.Data.Questions {
		q = strings.Join(strings.Fields(q), " ")
		if q == "" || seen[strings.ToLower(q)] || len(out.Questions) == MaxQuestions {
			continue
		}
		seen[strings.ToLower(q)] = true
		out.Questions = append(out.Questions, q)
	}
	return out, nil
}
