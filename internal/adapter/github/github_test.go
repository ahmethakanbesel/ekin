package github_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahmethakanbesel/ekin/internal/adapter/github"
)

func TestCommit(t *testing.T) {
	var calls []string
	var tree map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		calls = append(calls, r.Method+" "+r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		switch {
		case strings.HasSuffix(r.URL.Path, "/git/ref/heads/main"):
			_, _ = w.Write([]byte(`{"object":{"sha":"head"}}`))
		case strings.HasSuffix(r.URL.Path, "/git/commits/head"):
			_, _ = w.Write([]byte(`{"tree":{"sha":"basetree"}}`))
		case strings.HasSuffix(r.URL.Path, "/git/blobs"):
			_, _ = w.Write([]byte(`{"sha":"blob"}`))
		case strings.HasSuffix(r.URL.Path, "/git/trees"):
			_ = json.Unmarshal(raw, &tree)
			_, _ = w.Write([]byte(`{"sha":"newtree"}`))
		case strings.HasSuffix(r.URL.Path, "/git/commits"):
			_, _ = w.Write([]byte(`{"sha":"newcommit"}`))
		case strings.HasSuffix(r.URL.Path, "/git/refs/heads/main"):
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	sha, err := (&github.Client{BaseURL: srv.URL}).Commit(context.Background(), "tok", "o/site", "main", "blog: add post",
		[]github.File{{Path: "/marketing/src/content/blog/tr/x.md", Content: []byte("---")}, {Path: "marketing/public/blog/x/hero.jpg", Content: []byte{1}}})
	if err != nil || sha != "newcommit" {
		t.Fatalf("commit = %q %v", sha, err)
	}
	if tree["base_tree"] != "basetree" || len(tree["tree"].([]any)) != 2 {
		t.Fatalf("tree = %v", tree)
	}
	if calls[len(calls)-1] != "PATCH /repos/o/site/git/refs/heads/main" {
		t.Fatalf("calls = %v", calls)
	}
}

// fakeRepo answers the Git Data and pulls endpoints for o/site.
type fakeRepo struct {
	calls     []string
	openPulls string // the JSON list GET /pulls answers
	branchSet bool   // refs/heads/ekin/x already exists
	created   map[string]any
	moved     map[string]any
	pulled    map[string]any
	pullQuery string
	edited    map[string]any
}

func (f *fakeRepo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	raw, _ := io.ReadAll(r.Body)
	p := strings.TrimPrefix(r.URL.Path, "/repos/o/site")
	switch {
	case r.Method == http.MethodGet && p == "/pulls":
		f.pullQuery = r.URL.RawQuery
		_, _ = w.Write([]byte(cmpOr(f.openPulls, "[]")))
	case r.Method == http.MethodPost && p == "/pulls":
		_ = json.Unmarshal(raw, &f.pulled)
		_, _ = w.Write([]byte(`{"number":7,"html_url":"https://github.com/o/site/pull/7","state":"open"}`))
	case p == "/git/ref/heads/ekin/x":
		_, _ = w.Write([]byte(`{"object":{"sha":"branchtip"}}`))
	case p == "/git/commits/branchtip":
		_, _ = w.Write([]byte(`{"tree":{"sha":"branchtree"}}`))
	case r.Method == http.MethodPatch && p == "/pulls/3":
		_ = json.Unmarshal(raw, &f.edited)
		_, _ = w.Write([]byte(`{}`))
	case p == "/git/ref/heads/main":
		_, _ = w.Write([]byte(`{"object":{"sha":"head"}}`))
	case p == "/git/commits/head":
		_, _ = w.Write([]byte(`{"tree":{"sha":"basetree"}}`))
	case p == "/git/blobs":
		_, _ = w.Write([]byte(`{"sha":"blob"}`))
	case p == "/git/trees":
		_, _ = w.Write([]byte(`{"sha":"newtree"}`))
	case p == "/git/commits":
		_, _ = w.Write([]byte(`{"sha":"newcommit"}`))
	case r.Method == http.MethodPost && p == "/git/refs":
		_ = json.Unmarshal(raw, &f.created)
		if f.branchSet {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(`{"message":"Reference already exists"}`))
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{}`))
	case r.Method == http.MethodPatch && p == "/git/refs/heads/ekin/x":
		_ = json.Unmarshal(raw, &f.moved)
		_, _ = w.Write([]byte(`{}`))
	default:
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Not Found"}`))
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

var prInput = github.PullRequestInput{
	Repo: "o/site", Base: "main", Branch: "ekin/x", Title: "blog: add post", Body: "From Ekin.",
	Files: []github.File{{Path: "content/blog/en/x.md", Content: []byte("---")}},
}

func TestOpenPullRequest(t *testing.T) {
	f := &fakeRepo{}
	srv := httptest.NewServer(f)
	defer srv.Close()
	pr, err := (&github.Client{BaseURL: srv.URL}).OpenPullRequest(context.Background(), "tok", prInput)
	if err != nil {
		t.Fatal(err)
	}
	if pr != (github.PullRequest{Number: 7, URL: "https://github.com/o/site/pull/7", Branch: "ekin/x"}) {
		t.Fatalf("pr = %+v", pr)
	}
	if f.pullQuery != "base=main&head=o%3Aekin%2Fx&state=open" {
		t.Fatalf("pull lookup query = %q", f.pullQuery)
	}
	if f.created["ref"] != "refs/heads/ekin/x" || f.created["sha"] != "newcommit" {
		t.Fatalf("created ref = %v", f.created)
	}
	if f.pulled["head"] != "ekin/x" || f.pulled["base"] != "main" || f.pulled["title"] != "blog: add post" || f.pulled["body"] != "From Ekin." {
		t.Fatalf("pull request = %v", f.pulled)
	}
	for _, c := range f.calls {
		if strings.Contains(c, "refs/heads/main") && strings.HasPrefix(c, "PATCH") {
			t.Fatalf("the base branch moved: %v", f.calls)
		}
	}
}

func TestOpenPullRequestResumes(t *testing.T) {
	t.Run("an open pull request is returned as it is", func(t *testing.T) {
		f := &fakeRepo{openPulls: `[{"number":3,"html_url":"https://github.com/o/site/pull/3","state":"open"}]`}
		srv := httptest.NewServer(f)
		defer srv.Close()
		pr, err := (&github.Client{BaseURL: srv.URL}).OpenPullRequest(context.Background(), "tok", prInput)
		if err != nil || pr.Number != 3 || pr.URL != "https://github.com/o/site/pull/3" {
			t.Fatalf("pr = %+v %v", pr, err)
		}
		if len(f.calls) != 1 {
			t.Fatalf("wrote after finding the pull request: %v", f.calls)
		}
	})
	t.Run("an open pull request is updated with a commit on its branch", func(t *testing.T) {
		f := &fakeRepo{openPulls: `[{"number":3,"html_url":"https://github.com/o/site/pull/3","state":"open"}]`}
		srv := httptest.NewServer(f)
		defer srv.Close()
		in := prInput
		in.Update, in.Title, in.Body = true, "blog: update post", "Revised."
		pr, err := (&github.Client{BaseURL: srv.URL}).OpenPullRequest(context.Background(), "tok", in)
		if err != nil || pr.Number != 3 {
			t.Fatalf("pr = %+v %v", pr, err)
		}
		if f.moved["sha"] != "newcommit" || f.moved["force"] != nil {
			t.Fatalf("branch moved = %v, want a fast-forward to the new commit", f.moved)
		}
		if f.edited["title"] != "blog: update post" || f.edited["body"] != "Revised." {
			t.Fatalf("pull request edited = %v", f.edited)
		}
		for _, c := range f.calls {
			if strings.Contains(c, "heads/main") && !strings.HasPrefix(c, "GET") {
				t.Fatalf("the base branch moved: %v", f.calls)
			}
		}
	})
	t.Run("a branch left without a pull request moves to the new commit", func(t *testing.T) {
		f := &fakeRepo{branchSet: true}
		srv := httptest.NewServer(f)
		defer srv.Close()
		pr, err := (&github.Client{BaseURL: srv.URL}).OpenPullRequest(context.Background(), "tok", prInput)
		if err != nil || pr.Number != 7 {
			t.Fatalf("pr = %+v %v", pr, err)
		}
		if f.moved["sha"] != "newcommit" || f.moved["force"] != true {
			t.Fatalf("moved = %v", f.moved)
		}
	})
}

func TestOpenPullRequestRefusesBaseAsHead(t *testing.T) {
	in := prInput
	in.Branch = "main"
	if _, err := (&github.Client{BaseURL: "http://127.0.0.1:1"}).OpenPullRequest(context.Background(), "tok", in); err == nil {
		t.Fatal("opened a pull request from the base branch onto itself")
	}
}

func TestPullRequestState(t *testing.T) {
	for _, tc := range []struct {
		body string
		want github.PullState
	}{
		{`{"state":"open","merged":false}`, github.PullOpen},
		{`{"state":"closed","merged":true}`, github.PullMerged},
		{`{"state":"closed","merged":false}`, github.PullClosed},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/repos/o/site/pulls/7" {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(tc.body))
		}))
		got, err := (&github.Client{BaseURL: srv.URL}).PullRequestState(context.Background(), "tok", "o/site", 7)
		srv.Close()
		if err != nil || got != tc.want {
			t.Fatalf("%s: state = %q %v, want %q", tc.body, got, err, tc.want)
		}
	}
}

func TestErrorCarriesStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Not Found"}`))
	}))
	defer srv.Close()
	_, err := (&github.Client{BaseURL: srv.URL}).PullRequestState(context.Background(), "tok", "o/site", 9)
	var apiErr *github.Error
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound || apiErr.Message != "Not Found" {
		t.Fatalf("err = %v", err)
	}
}

func TestOpenPullRequestFromCommitWithDeletes(t *testing.T) {
	var tree map[string]any
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		raw, _ := io.ReadAll(r.Body)
		switch p := strings.TrimPrefix(r.URL.Path, "/repos/o/site"); {
		case r.Method == http.MethodGet && p == "/pulls":
			_, _ = w.Write([]byte(`[]`))
		case p == "/git/commits/base1":
			_, _ = w.Write([]byte(`{"tree":{"sha":"t1"}}`))
		case p == "/git/blobs":
			_, _ = w.Write([]byte(`{"sha":"blob"}`))
		case p == "/git/trees":
			_ = json.Unmarshal(raw, &tree)
			_, _ = w.Write([]byte(`{"sha":"newtree"}`))
		case p == "/git/commits":
			_, _ = w.Write([]byte(`{"sha":"c2"}`))
		case p == "/git/refs":
			_, _ = w.Write([]byte(`{}`))
		case p == "/pulls":
			_, _ = w.Write([]byte(`{"number":3,"html_url":"https://github.com/o/site/pull/3"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	in := github.PullRequestInput{Repo: "o/site", Base: "main", Branch: "ekin/fix", Title: "site: fix", From: "base1",
		Files: []github.File{{Path: "bin/run", Content: []byte("#!/bin/sh"), Executable: true}, {Path: "old.html", Delete: true}}}
	if _, err := (&github.Client{BaseURL: srv.URL}).OpenPullRequest(context.Background(), "tok", in); err != nil {
		t.Fatal(err)
	}
	for _, c := range calls {
		if strings.Contains(c, "/git/ref/heads/main") {
			t.Fatalf("read the base branch's tip instead of starting from the given commit: %v", calls)
		}
	}
	entries, _ := tree["tree"].([]any)
	if tree["base_tree"] != "t1" || len(entries) != 2 {
		t.Fatalf("tree = %v", tree)
	}
	exec, del := entries[0].(map[string]any), entries[1].(map[string]any)
	if exec["path"] != "bin/run" || exec["mode"] != "100755" || exec["sha"] != "blob" {
		t.Fatalf("executable entry = %v", exec)
	}
	if v, ok := del["sha"]; del["path"] != "old.html" || !ok || v != nil {
		t.Fatalf("delete entry = %v (sha must be null)", del)
	}
}

func TestChangedFilesAndTarball(t *testing.T) {
	download := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("tarball"))
	}))
	defer download.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/o/site/compare/a...b":
			_, _ = w.Write([]byte(`{"files":[{"filename":"x.md"},{"filename":"y.md","previous_filename":"z.md"}]}`))
		case "/repos/o/site/tarball/abc":
			http.Redirect(w, r, download.URL+"/file.tgz", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		}
	}))
	defer srv.Close()
	c := &github.Client{BaseURL: srv.URL}
	files, err := c.ChangedFiles(context.Background(), "tok", "o/site", "a", "b")
	if err != nil || strings.Join(files, ",") != "x.md,y.md,z.md" {
		t.Fatalf("changed files = %v, %v", files, err)
	}
	if files, _ := c.ChangedFiles(context.Background(), "tok", "o/site", "a", "a"); files != nil {
		t.Fatalf("same commit changed %v", files)
	}
	rc, err := c.Tarball(context.Background(), "tok", "o/site", "abc")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(rc)
	_ = rc.Close()
	if string(body) != "tarball" {
		t.Fatalf("tarball = %q", body)
	}
	var apiErr *github.Error
	if _, err := c.Tarball(context.Background(), "tok", "o/site", "missing"); !errors.As(err, &apiErr) || apiErr.Status != 404 {
		t.Fatalf("missing ref: %v", err)
	}
}

func TestTreeAndFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(401)
			return
		}
		switch {
		case r.URL.Path == "/repos/o/site/git/trees/main" && r.URL.Query().Get("recursive") == "1":
			_, _ = w.Write([]byte(`{"truncated":true,"tree":[{"path":"src","type":"tree"},{"path":"src/content/blog/a.md","type":"blob"},{"path":"public/x.jpg","type":"blob"}]}`))
		case r.URL.Path == "/repos/o/site/contents/src/content/blog/a.md" && r.URL.Query().Get("ref") == "main":
			// GitHub wraps base64 content at 60 columns.
			_, _ = w.Write([]byte(`{"type":"file","encoding":"base64","content":"LS0tCnRpdGxl\nOiBBCi0tLQ==\n"}`))
		case r.URL.Path == "/repos/o/site/contents/src":
			_, _ = w.Write([]byte(`{"type":"dir"}`))
		default:
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
		}
	}))
	defer srv.Close()
	c := &github.Client{BaseURL: srv.URL}
	ctx := context.Background()
	paths, truncated, err := c.Tree(ctx, "tok", "o/site", "main")
	if err != nil || !truncated || strings.Join(paths, ",") != "src/content/blog/a.md,public/x.jpg" {
		t.Fatalf("tree = %v, truncated %v, %v", paths, truncated, err)
	}
	got, err := c.File(ctx, "tok", "o/site", "main", "src/content/blog/a.md", 1000)
	if err != nil || string(got) != "---\ntitle: A\n---" {
		t.Fatalf("file = %q, %v", got, err)
	}
	if got, _ := c.File(ctx, "tok", "o/site", "main", "src/content/blog/a.md", 5); string(got) != "---\nt" {
		t.Fatalf("file cut to 5 bytes = %q", got)
	}
	if _, err := c.File(ctx, "tok", "o/site", "main", "src", 10); err == nil {
		t.Fatal("a directory read as a file")
	}
	var apiErr *github.Error
	if _, err := c.File(ctx, "tok", "o/site", "main", "missing.md", 10); !errors.As(err, &apiErr) || apiErr.Status != 404 {
		t.Fatalf("missing file = %v", err)
	}
}
