package crawl4ai

import (
	"encoding/json"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestParams(t *testing.T) {
	p, c, err := Params("  ruminasyon   nedir ", " TR", "TR")
	if err != nil || p["q"] != "ruminasyon nedir" || p["country"] != "tr" || p["language"] != "tr" || c != Ceiling {
		t.Fatal(p, c, err)
	}
	for name, args := range map[string][3]string{
		"no keyword":  {"  ", "tr", "tr"},
		"too long":    {strings.Repeat("a", 513), "tr", "tr"},
		"no country":  {"a", "", "tr"},
		"bad country": {"a", "turkey", "tr"},
		"no language": {"a", "tr", ""},
	} {
		if _, _, err := Params(args[0], args[1], args[2]); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestParse(t *testing.T) {
	many := make([]string, 12)
	for i := range many {
		many[i] = "question " + strconv.Itoa(i)
	}
	manyJSON, _ := json.Marshal(many)
	tests := []struct {
		name      string
		raw       string
		results   []string
		questions []string
		wantErr   bool
	}{
		{name: "rows and questions", raw: `{"data":{"people_also_ask":["A?"," a? ","B\n?",""]},"rows":[{"position":1,"domain":"a.com","url":"https://a.com/x","title":"A","snippet":"s"},{"position":2,"url":""},{"position":3,"url":"https://b.com/"}]}`,
			results: []string{"https://a.com/x", "https://b.com/"}, questions: []string{"A?", "B ?"}},
		{name: "questions are capped", raw: `{"data":{"people_also_ask":` + string(manyJSON) + `},"rows":[{"url":"https://a.com/"}]}`,
			results: []string{"https://a.com/"}, questions: many[:MaxQuestions]},
		{name: "no questions shown", raw: `{"data":{},"rows":[{"url":"https://a.com/"}]}`, results: []string{"https://a.com/"}},
		{name: "no rows", raw: `{"data":{"people_also_ask":["A?"]},"rows":[]}`, wantErr: true},
		{name: "rows without addresses", raw: `{"rows":[{"position":1,"url":""}]}`, wantErr: true},
		{name: "not JSON", raw: `oops`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(json.RawMessage(tt.raw))
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v", err)
			}
			var urls []string
			for _, r := range got.Results {
				urls = append(urls, r.URL)
			}
			if !slices.Equal(urls, tt.results) || !slices.Equal(got.Questions, tt.questions) {
				t.Fatalf("got %v %v, want %v %v", urls, got.Questions, tt.results, tt.questions)
			}
		})
	}
}

// A response captured through o11 on 2026-12-18 (trimmed).
func TestLiveShape(t *testing.T) {
	raw, err := os.ReadFile("testdata/serp.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(raw)
	if err != nil || len(got.Results) != 4 || len(got.Questions) != 4 {
		t.Fatal(got, err)
	}
	r := got.Results[0]
	if r.Rank != 1 || r.Domain != "youtube.com" || r.URL != "https://www.youtube.com/watch?v=mHRMiazbal0" || r.Title != "Ruminasyonun Belirtileri Nelerdir?" {
		t.Fatalf("%+v", r)
	}
	if got.Results[1].Domain != "seslisozluk.net" || got.Questions[0] != "Ruminasyon bozukluğu nasıl tedavi edilir?" {
		t.Fatalf("%+v", got)
	}
}
