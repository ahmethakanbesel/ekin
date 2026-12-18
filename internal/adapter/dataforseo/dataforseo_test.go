package dataforseo

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestKeywordOverviewParams(t *testing.T) {
	tr := Market{LocationCode: 2792, LanguageCode: "tr"}
	many := make([]string, 701)
	for i := range many {
		many[i] = strings.Repeat("a", i+1)
	}
	tests := []struct {
		name    string
		kw      []string
		m       Market
		n       int
		ceiling int64
		wantErr bool
	}{
		{"dedupes and normalises", []string{" Psikolog  Programı ", "psikolog programı", ""}, tr, 1, 12_726, false},
		{"too long", []string{strings.Repeat("a", 81)}, tr, 0, 0, true},
		{"too many words", []string{"a b c d e f g h i j k"}, tr, 0, 0, true},
		{"ten words ok", []string{"a b c d e f g h i j"}, tr, 1, 12_726, false},
		{"empty", []string{" "}, tr, 0, 0, true},
		{"too many", many, tr, 0, 0, true},
		{"no market", []string{"a"}, Market{}, 0, 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, c, err := KeywordOverviewParams(tc.kw, tc.m)
			if (err != nil) != tc.wantErr {
				t.Fatal(err)
			}
			if err == nil && (len(p["keywords"].([]string)) != tc.n || c != tc.ceiling) {
				t.Fatal(p, c)
			}
		})
	}
}

func TestOrganicParams(t *testing.T) {
	p, c, err := OrganicParams(" a  b ", Market{2792, "tr"}, 50)
	if err != nil || p["keyword"] != "a b" || p["depth"] != 10 || c != OrganicCeiling {
		t.Fatal(p, c, err)
	}
	if _, _, err := OrganicParams("", Market{2792, "tr"}, 10); err == nil {
		t.Fatal("empty keyword accepted")
	}
}

const overview = `{"items_count":2,"items":[
 {"keyword":"psikolog programı","keyword_info":{"search_volume":1300,"cpc":1.5},"keyword_properties":{"keyword_difficulty":31},"search_intent_info":{"main_intent":"commercial"}},
 {"keyword":"no data","keyword_info":{"search_volume":null}}]}`

func TestParseKeywordOverview(t *testing.T) {
	envelope := `{"tasks":[{"status_code":20000,"result":[` + overview + `]}]}`
	for name, raw := range map[string]string{"envelope": envelope, "array": `[` + overview + `]`} {
		t.Run(name, func(t *testing.T) {
			got, err := ParseKeywordOverview(json.RawMessage(raw))
			if err != nil || len(got) != 2 || *got[0].Volume != 1300 || *got[0].Difficulty != 31 || got[0].CPC == nil || got[1].Volume != nil || got[1].Difficulty != nil {
				t.Fatal(got, err)
			}
		})
	}
	if _, err := ParseKeywordOverview(json.RawMessage(`{"tasks":[{"status_code":40501,"status_message":"bad"}]}`)); err == nil {
		t.Fatal("failed task accepted")
	}
	for _, raw := range []string{``, `null`, `{}`} {
		if _, err := ParseKeywordOverview(json.RawMessage(raw)); err == nil {
			t.Fatalf("%q accepted", raw)
		}
	}
}

func TestParseOrganic(t *testing.T) {
	raw := `[{"items":[{"type":"featured_snippet","url":"x"},{"type":"organic","rank_group":1,"domain":"a.com","url":"https://a.com/","title":"A","description":"d"},{"type":"organic","rank_group":2,"url":""}]}]`
	got, err := ParseOrganic(json.RawMessage(raw))
	if err != nil || len(got) != 1 || got[0].Rank != 1 || got[0].Domain != "a.com" {
		t.Fatal(got, err)
	}
}

// Live responses captured through o11 on 2026-12-18 (trimmed).
func TestLiveShapes(t *testing.T) {
	raw, err := os.ReadFile("testdata/keyword_overview.json")
	if err != nil {
		t.Fatal(err)
	}
	kw, err := ParseKeywordOverview(raw)
	if err != nil || len(kw) != 4 {
		t.Fatal(kw, err)
	}
	by := map[string]KeywordMetrics{}
	for _, k := range kw {
		by[k.Keyword] = k
	}
	if a := by["anksiyete"]; a.Volume == nil || *a.Volume != 14800 || *a.Difficulty != 11 || a.Intent != "informational" {
		t.Fatal(a)
	}
	if p := by["psikolog"]; p.Volume != nil || p.Difficulty == nil {
		t.Fatal("missing volume must stay unknown", p)
	}
	raw, err = os.ReadFile("testdata/organic.json")
	if err != nil {
		t.Fatal(err)
	}
	res, err := ParseOrganic(raw)
	if err != nil || len(res) != 3 || res[0].Rank != 1 || res[0].URL == "" || res[0].Domain == "" {
		t.Fatal(res, err)
	}
	// An empty overview, as returned for an unknown keyword, is no rows and no error.
	if got, err := ParseKeywordOverview(json.RawMessage(`[{"items":null,"items_count":0}]`)); err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
}
