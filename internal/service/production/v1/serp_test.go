package production_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	production "github.com/ahmethakanbesel/ekin/internal/service/production/v1"
	seosvc "github.com/ahmethakanbesel/ekin/internal/service/seo/v1"
	sitesvc "github.com/ahmethakanbesel/ekin/internal/service/site/v1"
)

func TestSERPReachesTheArticleDraft(t *testing.T) {
	tests := []struct {
		name    string
		video   bool
		serp    production.SERP
		wantMD  bool // both files reach the draft
		wantAsk bool // whether the briefing was asked for
	}{
		{name: "the ranking pages reach the article", serp: func(context.Context, uuid.UUID, string) (map[string]string, error) {
			return map[string]string{"serp.md": "# Search results\n1. **A**", "ranking-pages.md": "# The ranking pages, read\n## 1. A page"}, nil
		}, wantMD: true, wantAsk: true},
		{name: "a failed lookup drafts without them", serp: func(context.Context, uuid.UUID, string) (map[string]string, error) { return nil, errors.New("budget") }, wantAsk: true},
		{name: "nothing worth reading", serp: func(context.Context, uuid.UUID, string) (map[string]string, error) { return nil, nil }, wantAsk: true},
		{name: "no paid research configured"},
		{name: "a video is not briefed", video: true, serp: func(context.Context, uuid.UUID, string) (map[string]string, error) {
			return map[string]string{"serp.md": "# Search results"}, nil
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			f := newFixture(t)
			if _, err := f.seo.Import(ctx, f.ws, []seosvc.Item{{Keyword: "ruminasyon nedir", Language: "tr", Volume: 2400}}, "manual"); err != nil {
				t.Fatal(err)
			}
			var asked []string
			svc := f.hostWith(func(d *production.Deps) {
				if tt.serp != nil {
					d.SERP = func(ctx context.Context, ws uuid.UUID, kw string) (map[string]string, error) {
						asked = append(asked, kw)
						return tt.serp(ctx, ws, kw)
					}
				}
			})
			var outputs pipelinedomain.Outputs
			if tt.video {
				v, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
				outputs, _ = pipelinedomain.NewOutputs(&v, nil, "")
			} else {
				a, _ := pipelinedomain.NewArticleSpec(900, nil)
				outputs, _ = pipelinedomain.NewOutputs(nil, &a, "")
			}
			source, _ := pipelinedomain.NewSEOSource("Arama yapan yetişkinlere eğitici içerik.")
			p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
				t.Fatal(err)
			}
			f.drainOn(t, svc)
			dir := f.agent.prompts[len(f.agent.prompts)-1].Dir
			serp, err := os.ReadFile(filepath.Join(dir, "sources", "serp.md"))
			brief, _ := os.ReadFile(filepath.Join(dir, "BRIEF.md"))
			if got := err == nil; got != tt.wantMD || strings.Contains(string(brief), "sources/serp.md") != tt.wantMD {
				t.Fatalf("serp.md present = %v (%v), brief:\n%s", got, err, brief)
			}
			if tt.wantMD && !strings.Contains(string(serp), "**A**") {
				t.Fatalf("serp.md = %s", serp)
			}
			pages, err := os.ReadFile(filepath.Join(dir, "sources", "ranking-pages.md"))
			if got := err == nil; got != tt.wantMD || strings.Contains(string(brief), "sources/ranking-pages.md") != tt.wantMD {
				t.Fatalf("ranking-pages.md present = %v (%v), pages %s", got, err, pages)
			}
			if (len(asked) > 0) != tt.wantAsk || (tt.wantAsk && asked[0] != "ruminasyon nedir") {
				t.Fatalf("asked %v", asked)
			}
		})
	}
}

func TestRelatedPagesReachTheArticleBrief(t *testing.T) {
	tests := []struct {
		name    string
		video   bool
		related production.Related
		want    []string // in BRIEF.md
		wantNot string
	}{
		{name: "a page written for the topic warns of competing", related: func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) {
			return []sitesvc.Related{{URL: "https://acme.com/blog/x", Title: "Ruminasyon nedir", Words: 900, Targets: true}, {URL: "https://acme.com/blog/y", Words: 400}}, nil
		}, want: []string{"## The site already covers this", "- Ruminasyon nedir (https://acme.com/blog/x, about 900 words) — written for this topic", "- https://acme.com/blog/y (https://acme.com/blog/y, about 400 words)\n", "would compete with this article"}},
		{name: "related pages that do not target it do not warn", related: func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) {
			return []sitesvc.Related{{URL: "https://acme.com/blog/y", Title: "Y", Words: 400}}, nil
		}, want: []string{"- Y (https://acme.com/blog/y, about 400 words)\n", "link to them"}, wantNot: "would compete"},
		{name: "a failed lookup", related: func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) {
			return nil, errors.New("no crawl")
		}, wantNot: "The site already covers this"},
		{name: "nothing related", related: func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) { return nil, nil }, wantNot: "The site already covers this"},
		{name: "a video is not briefed", video: true, related: func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) {
			return []sitesvc.Related{{URL: "https://acme.com/blog/y", Words: 400}}, nil
		}, wantNot: "The site already covers this"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			f := newFixture(t)
			if _, err := f.seo.Import(ctx, f.ws, []seosvc.Item{{Keyword: "ruminasyon nedir", Language: "tr", Volume: 2400}}, "manual"); err != nil {
				t.Fatal(err)
			}
			var asked []string
			svc := f.hostWith(func(d *production.Deps) {
				d.Related = func(ctx context.Context, ws uuid.UUID, kw string, n int) ([]sitesvc.Related, error) {
					asked = append(asked, kw)
					return tt.related(ctx, ws, kw, n)
				}
			})
			var outputs pipelinedomain.Outputs
			if tt.video {
				v, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
				outputs, _ = pipelinedomain.NewOutputs(&v, nil, "")
			} else {
				a, _ := pipelinedomain.NewArticleSpec(900, nil)
				outputs, _ = pipelinedomain.NewOutputs(nil, &a, "")
			}
			source, _ := pipelinedomain.NewSEOSource("Arama yapan yetişkinlere eğitici içerik.")
			p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
				t.Fatal(err)
			}
			f.drainOn(t, svc)
			brief, _ := os.ReadFile(filepath.Join(f.agent.prompts[len(f.agent.prompts)-1].Dir, "BRIEF.md"))
			for _, w := range tt.want {
				if !strings.Contains(string(brief), w) {
					t.Fatalf("brief lacks %q:\n%s", w, brief)
				}
			}
			if tt.wantNot != "" && strings.Contains(string(brief), tt.wantNot) {
				t.Fatalf("brief has %q:\n%s", tt.wantNot, brief)
			}
			if tt.video == (len(asked) > 0) {
				t.Fatalf("asked %v for video=%v", asked, tt.video)
			}
		})
	}
}

func TestArticleDraftIsAuditedForTheReviewer(t *testing.T) {
	tests := []struct {
		name    string
		tail    string
		related []sitesvc.Related
		probe   map[string]int // status per probed address; absent answers 200
		want    []string
		wantNot []string
		probed  []string
	}{
		{name: "findings reach the revision's notes", tail: " Bkz. [x](https://made-up.example/study) [y](https://gone.example/a).",
			related: []sitesvc.Related{{URL: "https://acme.com/blog/x", Title: "X", Words: 900}},
			probe:   map[string]int{"https://gone.example/a": 404},
			want: []string{"done\n\nEkin's checks:\n- Links to made-up.example/study, which is in none of the sources",
				"- Links to gone.example/a, which is in none of the sources", `"ruminasyon nedir" is missing from the title, the opening, the description`,
				"- Links to none of the site's pages on this topic (such as https://acme.com/blog/x)", "- gone.example/a does not load (HTTP 404)."},
			wantNot: []string{"made-up.example/study does not load"},
			probed:  []string{"https://made-up.example/study", "https://gone.example/a"}},
		{name: "a draft far off the length asked for says so", tail: strings.Repeat(" uzun", 400),
			want: []string{"words; the brief asked for about 900."}},
		{name: "a draft with nothing to say has only the agent's notes", tail: "", wantNot: []string{"Ekin's checks:\n- Links"}, want: []string{"done"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			f := newFixture(t)
			f.agent.articleTail = tt.tail
			if _, err := f.seo.Import(ctx, f.ws, []seosvc.Item{{Keyword: "ruminasyon nedir", Language: "tr", Volume: 2400}}, "manual"); err != nil {
				t.Fatal(err)
			}
			var probed []string
			svc := f.hostWith(func(d *production.Deps) {
				d.Related = func(context.Context, uuid.UUID, string, int) ([]sitesvc.Related, error) { return tt.related, nil }
				d.Links = func(_ context.Context, address string) (int, error) {
					probed = append(probed, address)
					if status, ok := tt.probe[address]; ok {
						return status, nil
					}
					return 200, nil
				}
			})
			a, _ := pipelinedomain.NewArticleSpec(900, nil)
			outputs, _ := pipelinedomain.NewOutputs(nil, &a, "")
			source, _ := pipelinedomain.NewSEOSource("Arama yapan yetişkinlere eğitici içerik.")
			p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
				t.Fatal(err)
			}
			f.drainOn(t, svc)
			st := f.story(t)
			revs, err := f.svc.Revisions(ctx, f.ws, st.ID(), st.Lead().ID())
			if err != nil || len(revs) != 1 {
				t.Fatalf("revisions %v %v", revs, err)
			}
			notes := revs[0].Notes
			for _, w := range tt.want {
				if !strings.Contains(notes, w) {
					t.Fatalf("notes lack %q:\n%s", w, notes)
				}
			}
			for _, w := range tt.wantNot {
				if strings.Contains(notes, w) {
					t.Fatalf("notes have %q:\n%s", w, notes)
				}
			}
			if strings.Join(probed, ",") != strings.Join(tt.probed, ",") {
				t.Fatalf("probed %v, want %v", probed, tt.probed)
			}
		})
	}
}
