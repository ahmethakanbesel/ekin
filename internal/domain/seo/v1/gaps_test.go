package seo_test

import (
	"encoding/json"
	"testing"

	seodomain "github.com/ahmethakanbesel/ekin/internal/domain/seo/v1"
)

func TestStrikingDistance(t *testing.T) {
	queries := []seodomain.Query{
		{Text: "ruminasyon nedir", Impressions: 900, Clicks: 3, Position: 12},
		{Text: "kaygı ile endişe farkı", Impressions: 400, Clicks: 1, Position: 6},
		{Text: "kaygı ile endişe farkı", Impressions: 400, Clicks: 1, Position: 6},  // repeated
		{Text: "Farkı  endişe ile kaygı", Impressions: 300, Clicks: 0, Position: 9}, // same words
		{Text: "psisula randevu", Impressions: 800, Clicks: 40, Position: 8},        // brand
		{Text: "terapi", Impressions: 5000, Clicks: 2, Position: 15},                // one word
		{Text: "panik atak belirtileri", Impressions: 700, Clicks: 90, Position: 3}, // already near the top
		{Text: "uyku hijyeni nedir", Impressions: 600, Clicks: 0, Position: 45},     // far off
		{Text: "depresyon testi", Impressions: 20, Clicks: 0, Position: 10},         // too few impressions
		{Text: "obsesif düşünce nedir", Impressions: 500, Clicks: 1, Position: 30},  // edge, kept
		{Text: "zaten havuzda", Impressions: 900, Clicks: 0, Position: 10},          // known
	}
	tests := []struct {
		name  string
		known []string
		n     int
		want  []string
	}{
		{"ranked by what it would gain", []string{"Zaten Havuzda"}, 10,
			[]string{"ruminasyon nedir", "kaygı ile endişe farkı", "obsesif düşünce nedir"}},
		{"capped", []string{"zaten havuzda"}, 2, []string{"ruminasyon nedir", "kaygı ile endişe farkı"}},
		{"a keyword in the pool in another order is skipped", []string{"endişe kaygı ile farkı", "zaten havuzda"}, 10,
			[]string{"ruminasyon nedir", "obsesif düşünce nedir"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := seodomain.StrikingDistance(queries, tt.known, "psisula", 50, tt.n)
			if len(got) != len(tt.want) {
				t.Fatalf("got %+v, want %v", got, tt.want)
			}
			for i, w := range tt.want {
				if got[i].Keyword != w {
					t.Fatalf("rank %d = %q, want %q", i, got[i].Keyword, w)
				}
			}
		})
	}
	c := seodomain.StrikingDistance(queries[:1], nil, "", 50, 1)[0]
	if c.Volume != 900 || c.Difficulty != -1 || c.Note == "" {
		t.Fatalf("candidate = %+v", c)
	}
}

func TestProfileWeeklySurvivesStorage(t *testing.T) {
	raw, _ := json.Marshal(seodomain.Profile{Domain: "a.example", Weekly: true})
	var p seodomain.Profile
	if err := json.Unmarshal(raw, &p); err != nil || !p.Weekly {
		t.Fatalf("%s -> %+v %v", raw, p, err)
	}
	var old seodomain.Profile // a profile saved before the setting existed
	if err := json.Unmarshal([]byte(`{"domain":"a.example"}`), &old); err != nil || old.Weekly {
		t.Fatalf("%+v %v", old, err)
	}
}
