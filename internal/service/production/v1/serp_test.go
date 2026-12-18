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
