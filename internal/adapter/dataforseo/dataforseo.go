// Package dataforseo builds parameters for, and parses results of, the DataForSEO
// tools that o11 resells. It performs no I/O and spends nothing: submission goes
// through the usage service so every call is reserved and settled in the ledger.
package dataforseo

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// o11 tool IDs from its DataForSEO catalog.
const (
	ToolKeywordOverview = "dataforseo#labs/keyword-overview"
	ToolGoogleOrganic   = "dataforseo.google.serp.organic"
	ToolChatGPTSearch   = "dataforseo#ai/chatgpt-search"
	ToolGeminiSearch    = "dataforseo#ai/gemini-search"
)

// Engines maps the model ids a visibility check can list to the o11 tool that
// answers them. They share the provider/model shape of OpenRouter ids.
var Engines = map[string]string{
	"o11/chatgpt-search": ToolChatGPTSearch,
	"o11/gemini-search":  ToolGeminiSearch,
}

const maxPromptRunes = 2000

// Ceilings in micro-dollars: the catalog price with headroom for o11's fee.
const (
	// KeywordOverviewBase is $0.0126 per call; PerKeyword is $0.000126 per result.
	KeywordOverviewBase       int64 = 12_600
	KeywordOverviewPerKeyword int64 = 126
	// OrganicCeiling is $0.002 per call plus the 5% wallet fee, rounded up.
	OrganicCeiling int64 = 2_200
	// SearchCeiling covers an AI search answer, billed $0.0042 when captured.
	SearchCeiling int64 = 6_000
)

const (
	maxKeywords     = 700
	maxKeywordRunes = 80
	maxKeywordWords = 10
)

// Market is a DataForSEO location and language.
type Market struct {
	LocationCode int
	LanguageCode string
}

// Locations maps country codes to DataForSEO location codes.
var Locations = map[string]int{
	"TR": 2792, "US": 2840, "GB": 2826, "DE": 2276, "FR": 2250, "NL": 2528, "CA": 2124, "AU": 2036,
	"IE": 2372, "AZ": 2031, "CY": 2196, "AT": 2040, "CH": 2756, "BE": 2056, "SE": 2752, "ES": 2724, "IT": 2380,
}

// KeywordOverviewParams builds the call and its spending ceiling.
func KeywordOverviewParams(keywords []string, m Market) (map[string]any, int64, error) {
	clean := make([]string, 0, len(keywords))
	seen := map[string]bool{}
	for _, k := range keywords {
		k = strings.ToLower(strings.Join(strings.Fields(k), " "))
		if k == "" || seen[k] {
			continue
		}
		if utf8.RuneCountInString(k) > maxKeywordRunes || len(strings.Fields(k)) > maxKeywordWords {
			return nil, 0, fmt.Errorf("dataforseo: keyword %q exceeds %d characters or %d words", k, maxKeywordRunes, maxKeywordWords)
		}
		seen[k] = true
		clean = append(clean, k)
	}
	if len(clean) == 0 || len(clean) > maxKeywords {
		return nil, 0, fmt.Errorf("dataforseo: need 1 to %d keywords", maxKeywords)
	}
	if err := m.check(); err != nil {
		return nil, 0, err
	}
	p := map[string]any{"keywords": clean, "location_code": m.LocationCode, "language_code": m.LanguageCode}
	return p, KeywordOverviewBase + KeywordOverviewPerKeyword*int64(len(clean)), nil
}

// OrganicParams builds a live Google organic call for one keyword.
func OrganicParams(keyword string, m Market, depth int) (map[string]any, int64, error) {
	keyword = strings.Join(strings.Fields(keyword), " ")
	if keyword == "" {
		return nil, 0, errors.New("dataforseo: empty keyword")
	}
	if err := m.check(); err != nil {
		return nil, 0, err
	}
	if depth <= 0 || depth > 10 {
		depth = 10 // deeper pages are billed per extra 10 results
	}
	return map[string]any{"keyword": keyword, "location_code": m.LocationCode, "language_code": m.LanguageCode, "depth": depth}, OrganicCeiling, nil
}

func (m Market) check() error {
	if m.LocationCode <= 0 || len(m.LanguageCode) < 2 {
		return errors.New("dataforseo: location code and language code required")
	}
	return nil
}

// KeywordMetrics is one keyword's overview; nil means the provider gave none.
type KeywordMetrics struct {
	Keyword    string
	Volume     *int
	Difficulty *int
	CPC        *float64
	Intent     string
}

// Result is one organic result.
type Result struct {
	Rank   int
	Domain string
	URL    string
	Title  string
	Text   string
}

// items unwraps o11's result, which is either the DataForSEO envelope
// (tasks[].result[]) or the inner result array, into the result objects.
func results(raw json.RawMessage) ([]json.RawMessage, error) {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("dataforseo: empty result")
	}
	var env struct {
		Tasks []struct {
			StatusCode int               `json:"status_code"`
			StatusMsg  string            `json:"status_message"`
			Result     []json.RawMessage `json:"result"`
		} `json:"tasks"`
		Result []json.RawMessage `json:"result"`
	}
	if raw[0] == '[' {
		var arr []json.RawMessage
		if err := json.Unmarshal(raw, &arr); err != nil {
			return nil, err
		}
		return arr, nil
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, err
	}
	if env.Result != nil {
		return env.Result, nil
	}
	var out []json.RawMessage
	for _, t := range env.Tasks {
		if t.StatusCode != 0 && t.StatusCode != 20000 {
			return nil, fmt.Errorf("dataforseo: task failed (%d %s)", t.StatusCode, t.StatusMsg)
		}
		out = append(out, t.Result...)
	}
	if len(env.Tasks) == 0 {
		return nil, errors.New("dataforseo: unrecognised result")
	}
	return out, nil
}

// ParseKeywordOverview reads the Labs keyword overview result.
func ParseKeywordOverview(raw json.RawMessage) ([]KeywordMetrics, error) {
	rs, err := results(raw)
	if err != nil {
		return nil, err
	}
	type item struct {
		Keyword string `json:"keyword"`
		Info    struct {
			Volume *int     `json:"search_volume"`
			CPC    *float64 `json:"cpc"`
		} `json:"keyword_info"`
		Props struct {
			Difficulty *int `json:"keyword_difficulty"`
		} `json:"keyword_properties"`
		Intent struct {
			Main string `json:"main_intent"`
		} `json:"search_intent_info"`
	}
	var out []KeywordMetrics
	for _, r := range rs {
		var wrap struct {
			Items []item `json:"items"`
		}
		if json.Unmarshal(r, &wrap) != nil {
			continue
		}
		for _, it := range wrap.Items {
			if it.Keyword == "" {
				continue
			}
			out = append(out, KeywordMetrics{Keyword: it.Keyword, Volume: it.Info.Volume, Difficulty: it.Props.Difficulty, CPC: it.Info.CPC, Intent: it.Intent.Main})
		}
	}
	return out, nil
}

// MaxQuestions is how many "People also ask" questions a SERP keeps.
const MaxQuestions = 8

// ParseQuestions reads the "People also ask" questions of a live Google SERP, in
// order and without repeats. A SERP that shows none yields none. The shape
// follows DataForSEO's documentation (a people_also_ask item whose elements
// carry the question as their title); the captured fixtures have none, so it is
// tested on a constructed response.
func ParseQuestions(raw json.RawMessage) ([]string, error) {
	rs, err := results(raw)
	if err != nil {
		return nil, err
	}
	var out []string
	seen := map[string]bool{}
	for _, r := range rs {
		var wrap struct {
			Items []struct {
				Type  string `json:"type"`
				Items []struct {
					Title string `json:"title"`
				} `json:"items"`
			} `json:"items"`
		}
		if json.Unmarshal(r, &wrap) != nil {
			continue
		}
		for _, it := range wrap.Items {
			if it.Type != "people_also_ask" {
				continue
			}
			for _, q := range it.Items {
				q := strings.Join(strings.Fields(q.Title), " ")
				if q == "" || seen[strings.ToLower(q)] || len(out) == MaxQuestions {
					continue
				}
				seen[strings.ToLower(q)] = true
				out = append(out, q)
			}
		}
	}
	return out, nil
}

// ParseOrganic reads a live Google SERP, keeping organic results only.
func ParseOrganic(raw json.RawMessage) ([]Result, error) {
	rs, err := results(raw)
	if err != nil {
		return nil, err
	}
	var out []Result
	for _, r := range rs {
		var wrap struct {
			Items []struct {
				Type   string `json:"type"`
				Rank   int    `json:"rank_group"`
				Domain string `json:"domain"`
				URL    string `json:"url"`
				Title  string `json:"title"`
				Text   string `json:"description"`
			} `json:"items"`
		}
		if json.Unmarshal(r, &wrap) != nil {
			continue
		}
		for _, it := range wrap.Items {
			if it.Type == "organic" && it.URL != "" {
				out = append(out, Result{Rank: it.Rank, Domain: it.Domain, URL: it.URL, Title: it.Title, Text: it.Text})
			}
		}
	}
	return out, nil
}

// SearchParams builds an AI search call: what ChatGPT or Gemini answers a
// signed-out person asking prompt in a market. ChatGPT is made to search the web.
func SearchParams(tool, prompt string, m Market) (map[string]any, int64, error) {
	if tool != ToolChatGPTSearch && tool != ToolGeminiSearch {
		return nil, 0, fmt.Errorf("dataforseo: %q is not an AI search tool", tool)
	}
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || utf8.RuneCountInString(prompt) > maxPromptRunes {
		return nil, 0, fmt.Errorf("dataforseo: a prompt is 1 to %d characters", maxPromptRunes)
	}
	if err := m.check(); err != nil {
		return nil, 0, err
	}
	p := map[string]any{"keyword": prompt, "location_code": m.LocationCode, "language_code": m.LanguageCode}
	if tool == ToolChatGPTSearch {
		p["force_web_search"] = true
	}
	return p, SearchCeiling, nil
}

// Answer is an engine's reply.
type Answer struct {
	Model     string
	Text      string
	Citations []string // sources the answer cites, cleaned, each once
}

var markdownImage = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)

// ParseAnswer reads an AI search result. Images are dropped from the text, and
// tracking parameters and text fragments from the cited links.
func ParseAnswer(raw json.RawMessage) (Answer, error) {
	rs, err := results(raw)
	if err != nil {
		return Answer{}, err
	}
	for _, r := range rs {
		var res struct {
			Model    string `json:"model"`
			Markdown string `json:"markdown"`
			Sources  []struct {
				URL string `json:"url"`
			} `json:"sources"`
		}
		if json.Unmarshal(r, &res) != nil {
			continue
		}
		text := strings.TrimSpace(markdownImage.ReplaceAllString(res.Markdown, ""))
		if text == "" {
			continue
		}
		a := Answer{Model: res.Model, Text: text}
		seen := map[string]bool{}
		for _, src := range res.Sources {
			if u := cleanURL(src.URL); u != "" && !seen[u] {
				seen[u] = true
				a.Citations = append(a.Citations, u)
			}
		}
		return a, nil
	}
	return Answer{}, errors.New("dataforseo: the engine gave no answer")
}

func cleanURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	u.Fragment = ""
	q := u.Query()
	for k := range q {
		if strings.HasPrefix(k, "utm_") {
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}
