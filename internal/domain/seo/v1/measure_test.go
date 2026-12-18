package seo

import (
	"testing"
	"time"
)

func TestMeasure(t *testing.T) {
	now := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name                       string
		o                          Opportunity
		volume, difficulty         int
		intent                     string
		changed                    bool
		wantVolume, wantDifficulty int
		wantIntent                 string
	}{
		{"fills unknowns", Opportunity{Difficulty: -1}, 1300, 31, "informational", true, 1300, 31, "informational"},
		{"unknown from provider keeps values", Opportunity{Volume: 50, Difficulty: 20, Intent: "commercial"}, -1, -1, "informational", false, 50, 20, "commercial"},
		{"difficulty above 100 is ignored", Opportunity{Difficulty: -1}, 10, 101, "", true, 10, -1, ""},
		{"a measured zero volume is kept", Opportunity{Volume: 90, Difficulty: 5}, 0, 5, "", true, 0, 5, ""},
		{"same values are no change", Opportunity{Volume: 10, Difficulty: 5}, 10, 5, "", false, 10, 5, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			o := tc.o
			if got := o.Measure(tc.volume, tc.difficulty, tc.intent, now); got != tc.changed {
				t.Fatalf("changed = %v", got)
			}
			if o.Volume != tc.wantVolume || o.Difficulty != tc.wantDifficulty || o.Intent != tc.wantIntent || (tc.changed && !o.UpdatedAt.Equal(now)) {
				t.Fatalf("%+v", o)
			}
		})
	}
}

func TestUnmeasured(t *testing.T) {
	for o, want := range map[Opportunity]bool{{Volume: 0, Difficulty: 10}: true, {Volume: 5, Difficulty: -1}: true, {Volume: 5, Difficulty: 0}: false} {
		if o.Unmeasured() != want {
			t.Fatalf("%+v", o)
		}
	}
}
