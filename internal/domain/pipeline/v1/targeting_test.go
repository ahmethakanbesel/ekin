package pipeline

import (
	"strings"
	"testing"
)

func TestKeywordTargeting(t *testing.T) {
	s, err := NewTargetedSEOSource("Guides", []string{"Cloud storage", "İŞ"}, []string{"Free"})
	if err != nil {
		t.Fatal(err)
	}
	snap := s.snapshot()
	s, err = sourceFromSnapshot(snap)
	if err != nil {
		t.Fatal(err)
	}
	snap.IncludeKeywords[0] = "other"
	match := s.KeywordFilter()
	for k, want := range map[string]bool{"cloud-storage tools": true, "İş planı": true, "free cloud storage": false, "other": false} {
		if match(k) != want {
			t.Errorf("match %q, want %v", k, want)
		}
	}
	old, err := NewSEOSource("Guides")
	if err != nil || old.KeywordFilter() != nil {
		t.Fatal("old sources should be unfiltered")
	}
	only, err := NewTargetedSEOSource("Guides", nil, []string{"jobs"})
	if err != nil || !only.KeywordFilter()("tools") || only.KeywordFilter()("jobs") {
		t.Fatal("exclusion-only filter")
	}
	for _, bad := range []string{"---", "a\nb", strings.Repeat("a", 121)} {
		if _, err := NewTargetedSEOSource("Guides", []string{bad}, nil); err == nil {
			t.Fatal(bad)
		}
	}
}
