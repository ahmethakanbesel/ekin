package publishing_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/github"
	"github.com/ahmethakanbesel/ekin/internal/adapter/youtube"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	publishingdomain "github.com/ahmethakanbesel/ekin/internal/domain/publishing/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
	publishingrepo "github.com/ahmethakanbesel/ekin/internal/repository/publishing/v1"
	productionsvc "github.com/ahmethakanbesel/ekin/internal/service/production/v1"
	publishingsvc "github.com/ahmethakanbesel/ekin/internal/service/publishing/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

// fakeGoogle answers like Google's OAuth and YouTube APIs. It records
// the privacy of the last upload and the last thumbnail sent, which it
// refuses (as for an unverified channel) when it reads "refuse".
func fakeGoogle(t *testing.T) (*httptest.Server, *string, *string) {
	t.Helper()
	privacy, thumbnail := new(string), new(string)
	mux := http.NewServeMux()
	var srv *httptest.Server
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"a","refresh_token":"r","expires_in":3600}`))
	})
	mux.HandleFunc("GET /api/channels", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"id":"UC1","snippet":{"title":"Psikoloji"}}]}`))
	})
	mux.HandleFunc("POST /upload/videos", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if strings.Contains(string(raw), `"privacyStatus":"unlisted"`) {
			*privacy = "unlisted"
		}
		w.Header().Set("Location", srv.URL+"/session")
	})
	mux.HandleFunc("PUT /session", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(`{"id":"vid9"}`)) })
	mux.HandleFunc("POST /upload/thumbnails/set", func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		*thumbnail = string(raw)
		if string(raw) == "refuse" {
			w.WriteHeader(403)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	})
	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, privacy, thumbnail
}

func newService(t *testing.T, google *httptest.Server) *publishingsvc.Service {
	t.Helper()
	box, _ := secretbox.New([]byte("test-secret-0123456789"))
	yt := &youtube.Client{ClientID: "id", ClientSecret: "s", RedirectURL: "https://k/cb"}
	if google != nil {
		yt.Endpoints = youtube.Endpoints{Auth: google.URL + "/auth", Token: google.URL + "/token", API: google.URL + "/api", Upload: google.URL + "/upload/videos"}
	}
	return publishingsvc.NewService(publishingrepo.NewInMemory(), box, func(context.Context) *youtube.Client { return yt }, &github.Client{}, slog.New(slog.DiscardHandler))
}

func request(t *testing.T, kind pipelinedomain.Kind, files map[string]string, lead *storydomain.Publication) productionsvc.PublishRequest {
	t.Helper()
	v, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 30*time.Second)
	a, _ := pipelinedomain.NewArticleSpec(900, nil)
	var o pipelinedomain.Outputs
	if kind == pipelinedomain.KindVideo {
		o, _ = pipelinedomain.NewOutputs(&v, nil, "")
	} else {
		o, _ = pipelinedomain.NewOutputs(nil, &a, "")
	}
	idea, _ := storydomain.NewIdea("Ruminasyon nedir", "x", nil)
	st, _ := storydomain.New(id.New(), storydomain.Plan{WorkspaceID: id.New(), Origin: storydomain.OriginManual,
		Language: pipelinedomain.Turkish, Idea: idea, Outputs: o}, id.New, time.Now())
	return productionsvc.PublishRequest{
		Story: st, Deliverable: st.Lead(), Lead: lead, TranslationKey: "abc12345",
		Open: func(_ context.Context, name string) (io.ReadCloser, int64, error) {
			c, ok := files[name]
			if !ok {
				return nil, 0, apperror.New(apperror.NotFound, name)
			}
			return io.NopCloser(strings.NewReader(c)), int64(len(c)), nil
		},
	}
}

func TestConnectAndUpload(t *testing.T) {
	ctx := context.Background()
	google, privacy, thumbnail := fakeGoogle(t)
	svc := newService(t, google)
	ws, user := id.New(), id.New()

	link, err := svc.ConnectURL(ctx, ws, user)
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(link)
	state := u.Query().Get("state")
	if _, err := svc.Callback(ctx, state+"x", "code"); err == nil {
		t.Fatal("tampered state accepted")
	}
	got, err := svc.Callback(ctx, state, "code")
	if err != nil || got != ws {
		t.Fatalf("callback = %v %v", got, err)
	}
	ch, ok, _ := svc.Channel(ctx, ws)
	if !ok || ch.Title != "Psikoloji" || ch.Privacy != publishingdomain.PrivacyPrivate || ch.SealedToken == "r" {
		t.Fatalf("channel = %+v", ch)
	}
	if _, err := svc.SetPrivacy(ctx, ws, publishingdomain.PrivacyUnlisted); err != nil {
		t.Fatal(err)
	}
	if ready, _ := svc.Video().Ready(ctx, ws); !ready {
		t.Fatal("video publisher not ready")
	}
	req := request(t, pipelinedomain.KindVideo, map[string]string{
		storydomain.ArtifactMetadata: `{"title":"Ruminasyon nedir? #shorts","description":"d","tags":["psikoloji"]}`,
		storydomain.ArtifactFinal:    "mp4", storydomain.ArtifactPoster: "jpg",
	}, nil)
	req.WorkspaceID = ws
	pub, err := svc.Video().Publish(ctx, req)
	if err != nil || pub.URL != "https://www.youtube.com/shorts/vid9" || *privacy != "unlisted" || *thumbnail != "jpg" {
		t.Fatalf("publish = %+v %v privacy=%s thumbnail=%q", pub, err, *privacy, *thumbnail)
	}

	// The picked variant goes out as the thumbnail; when YouTube refuses
	// it, the video is still published and the person is told.
	tests := []struct {
		name, image string
		warned      bool
	}{
		{"taken", "picked", false},
		{"refused", "refuse", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := request(t, pipelinedomain.KindVideo, map[string]string{
				storydomain.ArtifactMetadata: `{"title":"Ruminasyon","description":"d","tags":[]}`,
				storydomain.ArtifactFinal:    "mp4", storydomain.ArtifactPoster: "jpg", storydomain.ThumbnailArtifact(2): tt.image,
			}, nil)
			req.WorkspaceID, req.Thumbnail = ws, storydomain.ThumbnailArtifact(2)
			var warnings []string
			req.Warn = func(m string) { warnings = append(warnings, m) }
			if _, err := svc.Video().Publish(ctx, req); err != nil {
				t.Fatal(err)
			}
			if *thumbnail != tt.image || (len(warnings) > 0) != tt.warned {
				t.Fatalf("thumbnail = %q, warnings = %v", *thumbnail, warnings)
			}
		})
	}
	// Google's error redirect (e.g. access_denied) carries the state, so
	// the browser can go back to the right workspace.
	if got := svc.StateWorkspace(state); got != ws {
		t.Fatalf("state workspace = %v, want %v", got, ws)
	}
	if got := svc.StateWorkspace(state + "x"); got != uuid.Nil {
		t.Fatalf("forged state workspace = %v", got)
	}
	expired := newService(t, google).WithClock(func() time.Time { return time.Now().Add(time.Hour) })
	if _, err := expired.Callback(ctx, state, "code"); err == nil {
		t.Fatal("state from another key accepted")
	}
}

func TestArticleToLocalCheckout(t *testing.T) {
	ctx := context.Background()
	svc := newService(t, nil)
	ws := id.New()
	dir := t.TempDir()
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{
		Kind: publishingdomain.BlogDir, Dir: dir, ContentDir: "marketing/src/content/blog", SiteURL: "https://example.com", Author: "acme ekibi", DefaultLocale: "tr",
	}}); err != nil {
		t.Fatal(err)
	}
	body := "Giriş paragrafı.\n\n<YouTube id=\"vid9abcdef\" />\n\n## Bölüm\n\n" + strings.Repeat("kelime ", 200)
	article := "---\ntitle: \"Ruminasyon nedir\"\ndescription: \"" + strings.Repeat("açıklama ", 12) + "\"\nslug: ruminasyon-nedir\ntags: [ruminasyon]\n---\n\n" + body
	req := request(t, pipelinedomain.KindArticle, map[string]string{storydomain.ArtifactArticle: article},
		&storydomain.Publication{URL: "https://www.youtube.com/shorts/vid9abcdef", ExternalID: "vid9abcdef"})
	req.WorkspaceID = ws
	pub, err := svc.Article().Publish(ctx, req)
	if err != nil || pub.URL != "https://example.com/blog/ruminasyon-nedir/" {
		t.Fatalf("publish = %+v %v", pub, err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "marketing/src/content/blog/tr/ruminasyon-nedir.md"))
	if err != nil {
		t.Fatal(err)
	}
	post := string(raw)
	for _, want := range []string{"locale: tr", "author: acme ekibi", "translationKey: abc12345", "youtube-nocookie.com/embed/vid9abcdef", "177.78%", "## Bölüm"} {
		if !strings.Contains(post, want) {
			t.Errorf("post lacks %q:\n%s", want, post[:400])
		}
	}
	if strings.Contains(post, "<YouTube") || strings.Contains(post, "slug:") {
		t.Error("post kept the agent-only marker or slug field")
	}
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{Kind: publishingdomain.BlogGitHub, Repo: "bad", ContentDir: "x"}}); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("bad repo = %v", err)
	}
}

// fakeGitHub answers the calls opening and reading a pull request on
// o/site; merged and closed set what GET /pulls/7 reports.
func fakeGitHub(t *testing.T, merged, closed *bool) (*httptest.Server, *map[string]string) {
	t.Helper()
	opened := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ghtok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/repos/o/site")
		raw, _ := io.ReadAll(r.Body)
		switch {
		case r.Method == http.MethodGet && p == "/pulls":
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodPost && p == "/pulls":
			var body map[string]string
			_ = json.Unmarshal(raw, &body)
			opened = body
			_, _ = w.Write([]byte(`{"number":7,"html_url":"https://github.com/o/site/pull/7"}`))
		case r.Method == http.MethodGet && p == "/pulls/7":
			state := "open"
			if *closed || *merged {
				state = "closed"
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"number": 7, "state": state, "merged": *merged})
		case p == "/git/ref/heads/main":
			_, _ = w.Write([]byte(`{"object":{"sha":"head"}}`))
		case p == "/git/commits/head":
			_, _ = w.Write([]byte(`{"tree":{"sha":"basetree"}}`))
		case p == "/git/blobs", p == "/git/trees", p == "/git/commits":
			_, _ = w.Write([]byte(`{"sha":"x"}`))
		case r.Method == http.MethodPost && p == "/git/refs":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &opened
}

func TestArticleAsPullRequest(t *testing.T) {
	ctx := context.Background()
	var merged, closed bool
	gh, opened := fakeGitHub(t, &merged, &closed)
	box, _ := secretbox.New([]byte("test-secret-0123456789"))
	svc := publishingsvc.NewService(publishingrepo.NewInMemory(), box, func(context.Context) *youtube.Client { return &youtube.Client{} },
		&github.Client{BaseURL: gh.URL}, slog.New(slog.DiscardHandler))
	ws := id.New()
	token := "ghtok"
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{Token: &token, BlogTarget: publishingdomain.BlogTarget{
		Kind: publishingdomain.BlogGitHub, Repo: "o/site", Mode: publishingdomain.PublishPullRequest,
		ContentDir: "src/content/blog", SiteURL: "https://example.com", DefaultLocale: "tr",
	}}); err != nil {
		t.Fatal(err)
	}
	article := "---\ntitle: \"Ruminasyon nedir\"\ndescription: \"" + strings.Repeat("açıklama ", 12) + "\"\nslug: ruminasyon-nedir\ntags: [ruminasyon]\n---\n\n" + strings.Repeat("kelime ", 200)
	req := request(t, pipelinedomain.KindArticle, map[string]string{storydomain.ArtifactArticle: article}, nil)
	req.WorkspaceID = ws
	req.Revision = storydomain.Revision{Number: 2}
	pub, err := svc.Article().Publish(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	pr := pub.PullRequest
	if pub.URL != "https://example.com/blog/ruminasyon-nedir/" || pr == nil || pr.Repo != "o/site" || pr.Number != 7 ||
		pr.URL != "https://github.com/o/site/pull/7" || !strings.HasPrefix(pr.Branch, "ekin/ruminasyon-nedir-") {
		t.Fatalf("publication = %+v, pull request %+v", pub, pr)
	}
	o := *opened
	if o["base"] != "main" || o["head"] != pr.Branch || o["title"] != "blog: Ruminasyon nedir" ||
		!strings.Contains(o["body"], "revision 2") || !strings.Contains(o["body"], pub.URL) {
		t.Fatalf("opened = %v", o)
	}
	watcher, ok := svc.Article().(productionsvc.MergeWatcher)
	if !ok {
		t.Fatal("the article publisher does not read pull requests")
	}
	for _, tc := range []struct {
		merged, closed bool
		want           productionsvc.PullState
	}{{false, false, productionsvc.PullOpen}, {true, false, productionsvc.PullMerged}, {false, true, productionsvc.PullClosed}} {
		merged, closed = tc.merged, tc.closed
		if got, err := watcher.PullRequestState(ctx, ws, *pr); err != nil || got != tc.want {
			t.Fatalf("state = %q %v, want %q", got, err, tc.want)
		}
	}
	if _, err := watcher.PullRequestState(ctx, id.New(), *pr); err == nil {
		t.Fatal("read a pull request for a workspace without a blog target")
	}
}

// withCover adds a featured image to the revision the request publishes.
func withCover(req *productionsvc.PublishRequest, files map[string]string) {
	artifacts := map[string]string{}
	for name := range files {
		artifacts[name] = "blob/" + name
	}
	req.Revision = storydomain.Revision{Number: 1, Artifacts: artifacts}
}

func TestArticleFeaturedImage(t *testing.T) {
	article := "---\ntitle: \"Ruminasyon nedir\"\ndescription: \"" + strings.Repeat("açıklama ", 12) + "\"\nslug: ruminasyon-nedir\ntags: [ruminasyon]\n---\n\n" + strings.Repeat("kelime ", 200)
	cover := "\x89PNG-bytes"
	meta := `{"alt":"Bir kadın pencereden bakıyor","credit":"Ana on Pexels"}`
	tests := []struct {
		name    string
		image   *publishingdomain.FeaturedImage
		files   map[string]string
		wantImg string // the image's path in the checkout; "" for none
		want    []string
		reject  []string
	}{
		{
			name:    "public folder with alt and credit",
			image:   &publishingdomain.FeaturedImage{Field: "heroImage", AltField: "heroAlt", CreditField: "heroCredit", File: "public/blog/{slug}/cover.{ext}", Value: "/blog/{slug}/cover.{ext}"},
			files:   map[string]string{"cover.png": cover, storydomain.ArtifactCoverMeta: meta},
			wantImg: "public/blog/ruminasyon-nedir/cover.png",
			want:    []string{"heroImage: /blog/ruminasyon-nedir/cover.png", "heroAlt: Bir kadın pencereden bakıyor", "heroCredit: Ana on Pexels"},
		},
		{
			name:    "nested object",
			image:   &publishingdomain.FeaturedImage{Field: "cover.src", AltField: "cover.alt", File: "src/assets/{slug}.{ext}", Value: "../../assets/{slug}.{ext}"},
			files:   map[string]string{"cover.webp": cover, storydomain.ArtifactCoverMeta: meta},
			wantImg: "src/assets/ruminasyon-nedir.webp",
			want:    []string{"cover:\n    src: ../../assets/ruminasyon-nedir.webp\n    alt: Bir kadın pencereden bakıyor"},
			reject:  []string{"Ana on Pexels"},
		},
		{
			name:   "the blog takes no featured image",
			image:  nil,
			files:  map[string]string{"cover.png": cover},
			reject: []string{"image:", "cover"},
		},
		{
			name:   "the revision has no image",
			image:  &publishingdomain.FeaturedImage{Field: "image", File: "public/{slug}.{ext}", Value: "/{slug}.{ext}"},
			files:  map[string]string{},
			reject: []string{"image:"},
		},
		{
			name:   "the metadata alone is not an image",
			image:  &publishingdomain.FeaturedImage{Field: "image", File: "public/{slug}.{ext}", Value: "/{slug}.{ext}"},
			files:  map[string]string{storydomain.ArtifactCoverMeta: meta},
			reject: []string{"image:"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			svc := newService(t, nil)
			ws, dir := id.New(), t.TempDir()
			if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{
				Kind: publishingdomain.BlogDir, Dir: dir, ContentDir: "content/blog", SiteURL: "https://example.com", DefaultLocale: "tr", Image: tt.image,
			}}); err != nil {
				t.Fatal(err)
			}
			files := map[string]string{storydomain.ArtifactArticle: article}
			for k, v := range tt.files {
				files[k] = v
			}
			req := request(t, pipelinedomain.KindArticle, files, nil)
			req.WorkspaceID = ws
			withCover(&req, tt.files)
			if _, err := svc.Article().Publish(ctx, req); err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "content/blog/tr/ruminasyon-nedir.md"))
			if err != nil {
				t.Fatal(err)
			}
			post := string(raw)
			for _, w := range tt.want {
				if !strings.Contains(post, w) {
					t.Errorf("post lacks %q:\n%s", w, post)
				}
			}
			for _, r := range tt.reject {
				if strings.Contains(post, r) {
					t.Errorf("post has %q:\n%s", r, post)
				}
			}
			if tt.wantImg != "" {
				if got, err := os.ReadFile(filepath.Join(dir, tt.wantImg)); err != nil || string(got) != cover {
					t.Errorf("image at %s = %q, %v", tt.wantImg, got, err)
				}
			}
		})
	}
}

func TestArticlePullRequestCarriesFeaturedImage(t *testing.T) {
	ctx := context.Background()
	var merged, closed bool
	gh, opened := fakeGitHub(t, &merged, &closed)
	box, _ := secretbox.New([]byte("test-secret-0123456789"))
	svc := publishingsvc.NewService(publishingrepo.NewInMemory(), box, func(context.Context) *youtube.Client { return &youtube.Client{} },
		&github.Client{BaseURL: gh.URL}, slog.New(slog.DiscardHandler))
	ws, token := id.New(), "ghtok"
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{Token: &token, BlogTarget: publishingdomain.BlogTarget{
		Kind: publishingdomain.BlogGitHub, Repo: "o/site", Mode: publishingdomain.PublishPullRequest, ContentDir: "src/content/blog",
		SiteURL: "https://example.com", DefaultLocale: "tr",
		Image: &publishingdomain.FeaturedImage{Field: "image", File: "public/{slug}.{ext}", Value: "/{slug}.{ext}"},
	}}); err != nil {
		t.Fatal(err)
	}
	article := "---\ntitle: \"Ruminasyon nedir\"\ndescription: \"" + strings.Repeat("açıklama ", 12) + "\"\nslug: ruminasyon-nedir\ntags: [ruminasyon]\n---\n\n" + strings.Repeat("kelime ", 200)
	files := map[string]string{storydomain.ArtifactArticle: article, "cover.jpg": "jpeg", storydomain.ArtifactCoverMeta: `{"credit":"Ana on Pexels"}`}
	req := request(t, pipelinedomain.KindArticle, files, nil)
	req.WorkspaceID = ws
	withCover(&req, files)
	if _, err := svc.Article().Publish(ctx, req); err != nil {
		t.Fatal(err)
	}
	// With no field for the credit, the reviewer is told it in the pull request.
	if body := (*opened)["body"]; !strings.Contains(body, "Featured image: Ana on Pexels") {
		t.Fatalf("pull request body = %q", body)
	}
}

func TestTakesFeaturedImage(t *testing.T) {
	ctx := context.Background()
	svc := newService(t, nil)
	ws := id.New()
	if svc.TakesFeaturedImage(ctx, ws) {
		t.Fatal("a workspace without a blog takes featured images")
	}
	blog := publishingdomain.BlogTarget{Kind: publishingdomain.BlogDir, Dir: t.TempDir(), ContentDir: "content/blog"}
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: blog}); err != nil {
		t.Fatal(err)
	}
	if svc.TakesFeaturedImage(ctx, ws) {
		t.Fatal("a blog without a mapping takes featured images")
	}
	blog.Image = &publishingdomain.FeaturedImage{Field: "image", File: "public/{slug}.{ext}", Value: "/{slug}.{ext}"}
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: blog}); err != nil {
		t.Fatal(err)
	}
	if !svc.TakesFeaturedImage(ctx, ws) || svc.TakesFeaturedImage(ctx, id.New()) {
		t.Fatal("only the workspace with a mapping takes featured images")
	}
}

// revisingRequest is a request to publish the revision of an article
// that went live as slug on liveAt.
func revisingRequest(t *testing.T, ws uuid.UUID, article, slug string, liveAt time.Time) productionsvc.PublishRequest {
	t.Helper()
	req := request(t, pipelinedomain.KindArticle, map[string]string{storydomain.ArtifactArticle: article}, nil)
	req.WorkspaceID = ws
	st, d := req.Story, req.Story.Lead()
	fb, err := storydomain.NewFeedback([]storydomain.Note{{Text: "tighten", Scope: storydomain.ScopeAll}}, id.New(), liveAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []func() error{
		func() error { _, err := st.StartDrafting(d.ID(), liveAt); return err },
		func() error { _, err := st.Drafted(d.ID(), nil, "", "", storydomain.Measures{}, liveAt); return err },
		func() error { _, err := st.Approve(d.ID(), id.New(), id.New, liveAt); return err },
		func() error { return st.StartPublishing(d.ID(), id.New(), liveAt) },
		func() error {
			return st.Published(d.ID(), storydomain.Publication{URL: "https://example.com/blog/" + slug + "/", ExternalID: slug}, liveAt)
		},
		func() error { return st.Revise(d.ID(), fb, liveAt.Add(time.Hour)) },
		func() error { _, err := st.StartDrafting(d.ID(), liveAt.Add(time.Hour)); return err },
		func() error {
			_, err := st.Drafted(d.ID(), nil, "", "", storydomain.Measures{}, liveAt.Add(time.Hour))
			return err
		},
		func() error { _, err := st.Approve(d.ID(), id.New(), id.New, liveAt.Add(time.Hour)); return err },
		func() error { return st.StartPublishing(d.ID(), id.New(), liveAt.Add(time.Hour)) },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	return req
}

func TestRevisedArticleKeepsItsDateAndAddress(t *testing.T) {
	ctx := context.Background()
	svc := newService(t, nil)
	ws := id.New()
	dir := t.TempDir()
	if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{BlogTarget: publishingdomain.BlogTarget{
		Kind: publishingdomain.BlogDir, Dir: dir, ContentDir: "blog", SiteURL: "https://example.com", DefaultLocale: "tr",
	}}); err != nil {
		t.Fatal(err)
	}
	article := func(slug string) string {
		return "---\ntitle: \"Ruminasyon nedir\"\ndescription: \"" + strings.Repeat("açıklama ", 12) + "\"\nslug: " + slug + "\ntags: [ruminasyon]\n---\n\n" + strings.Repeat("kelime ", 200)
	}
	liveAt := time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name, slug string
		wantErr    string
	}{
		{name: "same address", slug: "ruminasyon-nedir"},
		{name: "another address is refused", slug: "yeni-adres", wantErr: "keeps its address"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := revisingRequest(t, ws, article(tt.slug), "ruminasyon-nedir", liveAt)
			pub, err := svc.Article().Publish(ctx, req)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("publish = %+v, %v; want error with %q", pub, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(filepath.Join(dir, "blog/tr/ruminasyon-nedir.md"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(raw), `pubDate: "2026-03-09"`) {
				t.Fatalf("a revision moved the publication date:\n%s", raw[:300])
			}
		})
	}
	// A new article is dated today, as before.
	fresh := request(t, pipelinedomain.KindArticle, map[string]string{storydomain.ArtifactArticle: article("baska-yazi")}, nil)
	fresh.WorkspaceID = ws
	if _, err := svc.Article().Publish(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "blog/tr/baska-yazi.md"))
	if want := `pubDate: "` + time.Now().Format("2006-01-02") + `"`; !strings.Contains(string(raw), want) {
		t.Fatalf("a new article lacks %q:\n%s", want, raw[:300])
	}
}

// pendingRevisionRequest is a request to publish the revision of an
// article whose pull request (#7 on branch) still waits to be merged.
func pendingRevisionRequest(t *testing.T, ws uuid.UUID, article, branch string) productionsvc.PublishRequest {
	t.Helper()
	req := request(t, pipelinedomain.KindArticle, map[string]string{storydomain.ArtifactArticle: article}, nil)
	req.WorkspaceID = ws
	st, d := req.Story, req.Story.Lead()
	at := time.Date(2026, 3, 9, 10, 0, 0, 0, time.UTC)
	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "tighten", Scope: storydomain.ScopeAll}}, id.New(), at)
	pr := storydomain.PullRequest{Repo: "o/site", Number: 7, URL: "https://github.com/o/site/pull/7", Branch: branch}
	for _, step := range []func() error{
		func() error { _, err := st.StartDrafting(d.ID(), at); return err },
		func() error { _, err := st.Drafted(d.ID(), nil, "", "", storydomain.Measures{}, at); return err },
		func() error { _, err := st.Approve(d.ID(), id.New(), id.New, at); return err },
		func() error { return st.StartPublishing(d.ID(), id.New(), at) },
		func() error {
			return st.Published(d.ID(), storydomain.Publication{URL: "https://example.com/blog/ruminasyon-nedir/", ExternalID: "ruminasyon-nedir", PullRequest: &pr}, at)
		},
		func() error { return st.Revise(d.ID(), fb, at) },
		func() error { _, err := st.StartDrafting(d.ID(), at); return err },
		func() error { _, err := st.Drafted(d.ID(), nil, "", "", storydomain.Measures{}, at); return err },
		func() error { _, err := st.Approve(d.ID(), id.New(), id.New, at); return err },
		func() error { return st.StartPublishing(d.ID(), id.New(), at) },
	} {
		if err := step(); err != nil {
			t.Fatal(err)
		}
	}
	return req
}

func TestRevisionGoesIntoTheOpenPullRequest(t *testing.T) {
	article := "---\ntitle: \"Ruminasyon nedir\"\ndescription: \"" + strings.Repeat("açıklama ", 12) + "\"\nslug: ruminasyon-nedir\ntags: [ruminasyon]\n---\n\n" + strings.Repeat("kelime ", 200)
	for _, tt := range []struct {
		name       string
		state      string // what GET /pulls/7 says
		merged     bool
		wantUpdate bool
	}{
		{name: "still open", state: "open", wantUpdate: true},
		{name: "merged meanwhile", state: "closed", merged: true},
		{name: "closed without merging", state: "closed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var calls []string
			var edited map[string]string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				p := strings.TrimPrefix(r.URL.Path, "/repos/o/site")
				calls = append(calls, r.Method+" "+p)
				raw, _ := io.ReadAll(r.Body)
				switch {
				case r.Method == http.MethodGet && p == "/pulls":
					if strings.Contains(r.URL.RawQuery, "ekin%2Fold-branch") {
						_, _ = w.Write([]byte(`[{"number":7,"html_url":"https://github.com/o/site/pull/7"}]`))
						return
					}
					_, _ = w.Write([]byte(`[]`))
				case r.Method == http.MethodGet && p == "/pulls/7":
					_ = json.NewEncoder(w).Encode(map[string]any{"number": 7, "state": tt.state, "merged": tt.merged})
				case r.Method == http.MethodPatch && p == "/pulls/7":
					_ = json.Unmarshal(raw, &edited)
					_, _ = w.Write([]byte(`{}`))
				case r.Method == http.MethodPost && p == "/pulls":
					_, _ = w.Write([]byte(`{"number":8,"html_url":"https://github.com/o/site/pull/8"}`))
				case strings.HasPrefix(p, "/git/ref/heads/"):
					_, _ = w.Write([]byte(`{"object":{"sha":"tip"}}`))
				case strings.HasPrefix(p, "/git/commits/tip"):
					_, _ = w.Write([]byte(`{"tree":{"sha":"tree"}}`))
				case p == "/git/blobs", p == "/git/trees", p == "/git/commits":
					_, _ = w.Write([]byte(`{"sha":"x"}`))
				case r.Method == http.MethodPost && p == "/git/refs":
					w.WriteHeader(http.StatusCreated)
					_, _ = w.Write([]byte(`{}`))
				case r.Method == http.MethodPatch && strings.HasPrefix(p, "/git/refs/heads/"):
					_, _ = w.Write([]byte(`{}`))
				default:
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()
			ctx := context.Background()
			box, _ := secretbox.New([]byte("test-secret-0123456789"))
			svc := publishingsvc.NewService(publishingrepo.NewInMemory(), box, func(context.Context) *youtube.Client { return &youtube.Client{} },
				&github.Client{BaseURL: srv.URL}, slog.New(slog.DiscardHandler))
			ws, token := id.New(), "ghtok"
			if _, err := svc.SaveBlog(ctx, ws, publishingsvc.BlogInput{Token: &token, BlogTarget: publishingdomain.BlogTarget{
				Kind: publishingdomain.BlogGitHub, Repo: "o/site", Mode: publishingdomain.PublishPullRequest,
				ContentDir: "src/content/blog", SiteURL: "https://example.com", DefaultLocale: "tr",
			}}); err != nil {
				t.Fatal(err)
			}
			pub, err := svc.Article().Publish(ctx, pendingRevisionRequest(t, ws, article, "ekin/old-branch"))
			if err != nil {
				t.Fatal(err)
			}
			updated := slices.Contains(calls, "PATCH /pulls/7")
			if updated != tt.wantUpdate {
				t.Fatalf("updated the open pull request = %v, want %v; calls %v", updated, tt.wantUpdate, calls)
			}
			if tt.wantUpdate {
				if pub.PullRequest == nil || pub.PullRequest.Number != 7 || pub.PullRequest.Branch != "ekin/old-branch" ||
					!slices.Contains(calls, "PATCH /git/refs/heads/ekin/old-branch") || slices.Contains(calls, "POST /pulls") {
					t.Fatalf("publication %+v, calls %v", pub.PullRequest, calls)
				}
				if edited["title"] != "blog: Ruminasyon nedir" || !strings.Contains(edited["body"], "publishes the article") {
					t.Fatalf("pull request edited = %v: its page is not live yet, so it is still a new article", edited)
				}
				return
			}
			if pub.PullRequest == nil || pub.PullRequest.Number != 8 || pub.PullRequest.Branch == "ekin/old-branch" {
				t.Fatalf("a new pull request was expected: %+v, calls %v", pub.PullRequest, calls)
			}
		})
	}
}
