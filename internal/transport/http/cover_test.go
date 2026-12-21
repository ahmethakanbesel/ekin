package httptransport_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"testing"
	"time"

	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

// An article's featured image is served as the image it is, whatever its
// format, so the review can show it.
func TestArticleFeaturedImageIsServed(t *testing.T) {
	srv := newServer(t)
	owner := srv.signedIn(t, "owner@example.com")
	ws := owner.workspace("acme")
	ctx := context.Background()

	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	o, _ := pipelinedomain.NewOutputs(nil, &article, "")
	idea, _ := storydomain.NewIdea("Kaygı ve endişe", "açı", nil)
	st, err := storydomain.New(id.New(), storydomain.Plan{
		WorkspaceID: ws.Id, Origin: storydomain.OriginManual, Language: pipelinedomain.Turkish, Idea: idea, Outputs: o,
	}, id.New, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := srv.stories.Create(ctx, st); err != nil {
		t.Fatal(err)
	}
	lead := st.Lead()
	prefix := "test/" + id.New().String() + "/"
	artifacts := map[string]string{}
	for name, body := range map[string]string{"cover.png": "png-bytes", "cover.webp": "webp-bytes", storydomain.ArtifactCoverMeta: `{"alt":"x"}`} {
		if err := srv.blobs.Put(ctx, prefix+name, bytes.NewReader([]byte(body)), int64(len(body))); err != nil {
			t.Fatal(err)
		}
		artifacts[name] = prefix + name
	}
	_, _ = st.StartDrafting(lead.ID(), time.Now())
	rev, _ := st.Drafted(lead.ID(), artifacts, "s", "", storydomain.Measures{}, time.Now())
	if err := srv.stories.PutRevision(ctx, rev); err != nil {
		t.Fatal(err)
	}
	if err := srv.stories.Save(ctx, st); err != nil {
		t.Fatal(err)
	}
	deliverable := fmt.Sprintf("/api/v1/workspaces/%s/stories/%s/deliverables/%s", ws.Id, st.ID(), lead.ID())
	for name, want := range map[string]struct{ body, contentType string }{
		"cover.png":  {"png-bytes", "image/png"},
		"cover.webp": {"webp-bytes", "image/webp"},
		"cover.json": {`{"alt":"x"}`, "application/json"},
	} {
		res := owner.do("GET", deliverable+"/revisions/1/"+name, nil, nil)
		body, _ := io.ReadAll(res.Body)
		_ = res.Body.Close()
		if res.StatusCode != 200 || string(body) != want.body || res.Header.Get("Content-Type") != want.contentType {
			t.Errorf("%s = %d %q %s", name, res.StatusCode, body, res.Header.Get("Content-Type"))
		}
	}
}
