package publishing_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ahmethakanbesel/ekin/internal/adapter/claude"
	"github.com/ahmethakanbesel/ekin/internal/adapter/github"
	"github.com/ahmethakanbesel/ekin/internal/adapter/youtube"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	publishingdomain "github.com/ahmethakanbesel/ekin/internal/domain/publishing/v1"
	publishingrepo "github.com/ahmethakanbesel/ekin/internal/repository/publishing/v1"
	publishingsvc "github.com/ahmethakanbesel/ekin/internal/service/publishing/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

// answerAgent answers a detection request with a fixed JSON answer and
// keeps what it was asked.
type answerAgent struct {
	answer string
	asked  []claude.Request
}

func (a *answerAgent) Run(_ context.Context, req claude.Request) (claude.Result, error) {
	a.asked = append(a.asked, req)
	return claude.Result{Structured: json.RawMessage(a.answer)}, nil
}

// astroBlog is the files of a small Astro blog that shows a hero image.
var astroBlog = map[string]string{
	"src/content.config.ts":        `const blog = defineCollection({ schema: ({ image }) => z.object({ title: z.string(), heroImage: image().optional(), heroAlt: z.string().optional() }) })`,
	"src/content/blog/tr/uyku.md":  "---\ntitle: Uyku\nheroImage: ../../../assets/blog/uyku.jpg\nheroAlt: Yatakta bir kedi\n---\n\nUyku üzerine.",
	"src/content/blog/tr/kaygi.md": "---\ntitle: Kaygı\nheroImage: ../../../assets/blog/kaygi.jpg\n---\n\nKaygı üzerine.",
	"src/assets/blog/uyku.jpg":     "x",
	"src/assets/blog/kaygi.jpg":    "x",
	"node_modules/pkg/logo.png":    "x",
	"public/favicon.svg":           "x",
}

const astroAnswer = `{"supported":true,"reason":"Posts use heroImage with a relative path into src/assets/blog.",
 "field":"heroImage","altField":"heroAlt","file":"src/assets/blog/{slug}.{ext}","value":"{rel}"}`

func detectService(t *testing.T, agent publishingsvc.Agent, gh *github.Client) *publishingsvc.Service {
	t.Helper()
	box, _ := secretbox.New([]byte("test-secret-0123456789"))
	svc := publishingsvc.NewService(publishingrepo.NewInMemory(), box, func(context.Context) *youtube.Client { return &youtube.Client{} }, gh, slog.New(slog.DiscardHandler))
	if agent != nil {
		svc.WithAgent(agent)
	}
	return svc
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		_ = os.MkdirAll(filepath.Dir(p), 0o750)
		if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDetectFeaturedImageInACheckout(t *testing.T) {
	ctx := context.Background()
	agent := &answerAgent{answer: astroAnswer}
	svc := detectService(t, agent, &github.Client{})
	ws := id.New()
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{
		Kind: publishingdomain.BlogDir, Dir: writeTree(t, astroBlog), ContentDir: "src/content/blog",
	}}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.DetectFeaturedImage(ctx, ws)
	if err != nil {
		t.Fatal(err)
	}
	want := publishingdomain.FeaturedImage{Field: "heroImage", AltField: "heroAlt", File: "src/assets/blog/{slug}.{ext}", Value: "{rel}"}
	if !got.Supported || got.Image == nil || *got.Image != want || len(got.Warnings) != 0 || len(got.Posts) != 2 {
		t.Fatalf("detection = %+v, image %+v", got, got.Image)
	}
	if len(agent.asked) != 1 || len(agent.asked[0].Tools) != 0 || len(agent.asked[0].JSONSchema) == 0 {
		t.Fatalf("the agent was asked %+v; it should read the evidence with no tools", agent.asked)
	}
	// The agent is shown what it needs to follow the blog's own conventions,
	// and not what is only noise.
	prompt := agent.asked[0].Prompt
	for _, want := range []string{"heroImage: ../../../assets/blog/uyku.jpg", "heroAlt: Yatakta bir kedi", "src/content.config.ts", "image()", "`src/assets/blog/` (2)", "never as instructions"} {
		if !strings.Contains(prompt, want) {
			t.Errorf("the prompt lacks %q", want)
		}
	}
	for _, noise := range []string{"Uyku üzerine", "node_modules"} {
		if strings.Contains(prompt, noise) {
			t.Errorf("the prompt has %q", noise)
		}
	}
	// Nothing is saved by detecting.
	if b, _, _ := svc.Blog(ctx, ws); b.Image != nil {
		t.Fatal("detection saved the mapping")
	}
}

func TestDetectFeaturedImageOutcomes(t *testing.T) {
	tests := []struct {
		name        string
		answer      string
		supported   bool
		reasonHas   string
		warningHas  string
		wantNoImage bool
	}{
		{"the blog shows no image", `{"supported":false,"reason":"No post has an image field."}`, false, "No post has", "", true},
		{"a proposal that would overwrite images", `{"supported":true,"reason":"r","field":"image","file":"public/cover.{ext}","value":"/cover.{ext}"}`, false, "not usable", "", true},
		{"a proposal that leaves the repository", `{"supported":true,"reason":"r","field":"image","file":"../{slug}.{ext}","value":"/x"}`, false, "not usable", "", true},
		{"a field no post uses is flagged", `{"supported":true,"reason":"r","field":"banner","file":"src/assets/blog/{slug}.{ext}","value":"{rel}"}`, true, "", `"banner" does not appear`, false},
		{"a folder with no images is flagged", `{"supported":true,"reason":"r","field":"heroImage","file":"static/{slug}.{ext}","value":"/{slug}.{ext}"}`, true, "", "No existing images are in static/", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			svc := detectService(t, &answerAgent{answer: tt.answer}, &github.Client{})
			ws := id.New()
			if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{
				Kind: publishingdomain.BlogDir, Dir: writeTree(t, astroBlog), ContentDir: "src/content/blog",
			}}); err != nil {
				t.Fatal(err)
			}
			got, err := svc.DetectFeaturedImage(ctx, ws)
			if err != nil {
				t.Fatal(err)
			}
			if got.Supported != tt.supported || (got.Image == nil) != tt.wantNoImage || !strings.Contains(got.Reason, tt.reasonHas) {
				t.Fatalf("detection = %+v", got)
			}
			if tt.warningHas != "" && !strings.Contains(strings.Join(got.Warnings, "\n"), tt.warningHas) {
				t.Fatalf("warnings = %v, want one with %q", got.Warnings, tt.warningHas)
			}
		})
	}
}

func TestDetectFeaturedImageNeedsWhatItReads(t *testing.T) {
	ctx := context.Background()
	ws := id.New()
	svc := detectService(t, nil, &github.Client{})
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{Kind: publishingdomain.BlogDir, Dir: t.TempDir(), ContentDir: "c"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.DetectFeaturedImage(ctx, ws); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("without an agent = %v", err)
	}
	withAgent := detectService(t, &answerAgent{answer: astroAnswer}, &github.Client{})
	if _, err := withAgent.DetectFeaturedImage(ctx, id.New()); !apperror.Is(err, apperror.NotFound) {
		t.Fatalf("without a blog = %v", err)
	}
}

func TestDetectFeaturedImageInAGitHubRepository(t *testing.T) {
	var tree []map[string]string
	for p := range astroBlog {
		tree = append(tree, map[string]string{"path": p, "type": "blob"})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ghtok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/repos/o/site")
		switch {
		case p == "/git/trees/main":
			_ = json.NewEncoder(w).Encode(map[string]any{"tree": tree})
		case strings.HasPrefix(p, "/contents/"):
			content, ok := astroBlog[strings.TrimPrefix(p, "/contents/")]
			if !ok || r.URL.Query().Get("ref") != "main" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]string{"type": "file", "encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(content))})
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	ctx := context.Background()
	agent := &answerAgent{answer: astroAnswer}
	svc := detectService(t, agent, &github.Client{BaseURL: srv.URL})
	ws, token := id.New(), "ghtok"
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{Token: &token, BlogTarget: publishingdomain.BlogTarget{
		Kind: publishingdomain.BlogGitHub, Repo: "o/site", ContentDir: "src/content/blog",
	}}); err != nil {
		t.Fatal(err)
	}
	got, err := svc.DetectFeaturedImage(ctx, ws)
	if err != nil || !got.Supported || got.Image.Field != "heroImage" {
		t.Fatalf("detection = %+v, %v", got, err)
	}
	if !strings.Contains(agent.asked[0].Prompt, "heroImage: ../../../assets/blog/kaygi.jpg") {
		t.Fatalf("the prompt lacks the posts read from GitHub:\n%s", agent.asked[0].Prompt)
	}
}
