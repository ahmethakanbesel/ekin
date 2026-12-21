package story_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	story "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

var now = time.Date(2026, 10, 13, 9, 0, 0, 0, time.UTC)

func outputs(t *testing.T, video, article bool, lead pipelinedomain.Kind, translations ...pipelinedomain.Language) pipelinedomain.Outputs {
	t.Helper()
	var v *pipelinedomain.VideoSpec
	var a *pipelinedomain.ArticleSpec
	if video {
		spec, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 45*time.Second)
		v = &spec
	}
	if article {
		spec, _ := pipelinedomain.NewArticleSpec(900, translations)
		a = &spec
	}
	o, err := pipelinedomain.NewOutputs(v, a, lead)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

func newStory(t *testing.T, o pipelinedomain.Outputs) *story.Story {
	t.Helper()
	idea, err := story.NewIdea("Kaygı ile endişe arasındaki fark", "Bedensel belirtiler üzerinden.", []string{"kaygı", "Kaygı", " endişe "})
	if err != nil {
		t.Fatal(err)
	}
	if len(idea.Keywords) != 2 {
		t.Fatalf("keywords not deduplicated: %v", idea.Keywords)
	}
	s, err := story.New(id.New(), story.Plan{
		WorkspaceID: id.New(), Origin: story.OriginSchedule, Language: pipelinedomain.Turkish,
		Idea: idea, Outputs: o,
	}, id.New, now)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFingerprint(t *testing.T) {
	tests := map[string]string{
		"Kaygı İLE Endişe: Fark?":     "kaygi ile endise fark",
		"  Çocuklarda öfke -- nöbeti": "cocuklarda ofke nobeti",
		"Alâkalı kâr":                 "alakali kar",
	}
	for in, want := range tests {
		if got := story.Fingerprint(in); got != want {
			t.Errorf("Fingerprint(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestVideoLifecycle(t *testing.T) {
	s := newStory(t, outputs(t, true, true, pipelinedomain.KindVideo, pipelinedomain.English))
	ds := s.Deliverables()
	video, article := ds[0], ds[1]
	if video.Role() != story.RoleLead || video.Status() != story.StatusQueued || article.Status() != story.StatusWaiting || article.SourceID() != video.ID() {
		t.Fatalf("initial = %+v / %+v", video, article)
	}
	if _, err := s.StartDrafting(article.ID(), now); !apperror.Is(err, apperror.InvalidTransition) {
		t.Fatalf("derived drafted early: %v", err)
	}
	if fb, err := s.StartDrafting(video.ID(), now); err != nil || fb != nil {
		t.Fatalf("start = %v, %v", fb, err)
	}
	if _, err := s.StartDrafting(video.ID(), now); err != nil || video.Status() != story.StatusDrafting {
		t.Fatalf("restart an interrupted draft = %s, %v", video.Status(), err)
	}
	rev, err := s.Drafted(video.ID(), map[string]string{"workdir.tar.gz": "k1"}, "sess-1", "", story.Measures{}, now)
	if err != nil || rev.Number != 1 || video.Status() != story.StatusRendering || video.Session() != "sess-1" {
		t.Fatalf("drafted = %+v %s %v", rev, video.Status(), err)
	}
	if err := s.Rendered(video.ID(), 0, now); err != nil || video.Status() != story.StatusReview || s.Status() != story.StatusReview {
		t.Fatalf("rendered = %s %v", video.Status(), err)
	}

	at := 12.5
	fb, _ := story.NewFeedback([]story.Note{{Text: "Make the hook faster", Scope: story.ScopeScript, AtSeconds: &at}}, id.New(), now)
	if err := s.RequestChanges(video.ID(), fb, now); err != nil {
		t.Fatal(err)
	}
	got, _ := s.StartDrafting(video.ID(), now)
	if got == nil || len(got.Notes) != 1 || got.Notes[0].Text != "Make the hook faster" {
		t.Fatalf("feedback lost: %v", got)
	}
	rev, _ = s.Drafted(video.ID(), nil, "", "", story.Measures{}, now)
	if rev.Number != 2 || rev.Feedback == nil || video.PendingFeedback() != nil || video.Session() != "sess-1" {
		t.Fatalf("revision 2 = %+v", rev)
	}
	_ = s.Rendered(video.ID(), 0, now)

	queued, err := s.Approve(video.ID(), id.New(), id.New, now)
	if err != nil || video.Status() != story.StatusFinalizing || len(queued) != 0 || article.Status() != story.StatusWaiting {
		t.Fatalf("approve = %v %v", queued, err)
	}
	if _, err := s.ReleaseDerived(video.ID(), now); !apperror.Is(err, apperror.InvalidTransition) {
		t.Fatalf("released before the final render: %v", err)
	}
	_ = s.Rendered(video.ID(), 0, now)
	if video.Status() != story.StatusReady {
		t.Fatalf("final render = %s", video.Status())
	}
	if err := s.StartPublishing(video.ID(), id.New(), now); err != nil {
		t.Fatal(err)
	}
	if err := s.Published(video.ID(), story.Publication{URL: "https://youtu.be/x", ExternalID: "x"}, now); err != nil || video.Status() != story.StatusPublished {
		t.Fatalf("published = %v", err)
	}
	queued, err = s.ReleaseDerived(video.ID(), now)
	if err != nil || len(queued) != 1 || queued[0].ID() != article.ID() || article.Status() != story.StatusQueued {
		t.Fatalf("release = %v %v", queued, err)
	}

	// The derived article: approval adds its English translation.
	_, _ = s.StartDrafting(article.ID(), now)
	_, _ = s.Drafted(article.ID(), nil, "", "", story.Measures{}, now)
	if article.Status() != story.StatusReview {
		t.Fatalf("article skips rendering: %s", article.Status())
	}
	queued, _ = s.Approve(article.ID(), id.New(), id.New, now)
	if article.Status() != story.StatusReady || len(queued) != 1 || queued[0].Role() != story.RoleTranslation || queued[0].Language() != pipelinedomain.English {
		t.Fatalf("translations = %+v", queued)
	}
	tr := queued[0]
	_, _ = s.StartDrafting(tr.ID(), now)
	_, _ = s.Drafted(tr.ID(), nil, "", "", story.Measures{}, now)
	if more, _ := s.Approve(tr.ID(), id.New(), id.New, now); len(more) != 0 {
		t.Fatalf("a translation spawned translations: %d", len(more))
	}

	back, err := story.Rehydrate(s.Snapshot())
	if err != nil || len(back.Deliverables()) != 3 {
		t.Fatalf("rehydrate = %v", err)
	}
	if back.Snapshot().Deliverables[0].Published.URL != "https://youtu.be/x" {
		t.Fatal("publication lost")
	}
}

func TestFailRetryAndReject(t *testing.T) {
	s := newStory(t, outputs(t, true, true, pipelinedomain.KindVideo))
	video := s.Lead()
	_, _ = s.StartDrafting(video.ID(), now)
	_, _ = s.Drafted(video.ID(), nil, "", "", story.Measures{}, now)
	if err := s.Fail(video.ID(), "chrome crashed", now); err != nil {
		t.Fatal(err)
	}
	if s.Status() != story.StatusFailed || video.FailedStep() != story.StatusRendering {
		t.Fatalf("failed = %s / %s", s.Status(), video.FailedStep())
	}
	next, err := s.Retry(video.ID(), now)
	if err != nil || next != story.StatusRendering || video.Failure() != "" {
		t.Fatalf("retry = %s %v", next, err)
	}
	_ = s.Rendered(video.ID(), 0, now)
	if err := s.Reject(video.ID(), now); err != nil {
		t.Fatal(err)
	}
	for _, d := range s.Deliverables() {
		if d.Status() != story.StatusRejected {
			t.Fatalf("%s left %s after the lead was rejected", d.Kind(), d.Status())
		}
	}
	if err := s.Fail(video.ID(), "x", now); !apperror.Is(err, apperror.InvalidTransition) {
		t.Fatalf("fail rejected = %v", err)
	}
}

// readyArticle returns a story whose article lead is approved and ready
// to publish.
func readyArticle(t *testing.T) (*story.Story, *story.Deliverable) {
	t.Helper()
	s := newStory(t, outputs(t, false, true, ""))
	article := s.Lead()
	_, _ = s.StartDrafting(article.ID(), now)
	_, _ = s.Drafted(article.ID(), nil, "", "", story.Measures{}, now)
	if _, err := s.Approve(article.ID(), id.New(), id.New, now); err != nil || article.Status() != story.StatusReady {
		t.Fatalf("approve = %s %v", article.Status(), err)
	}
	return s, article
}

func TestStartPublishingBelongsToOneJob(t *testing.T) {
	first, second := id.New(), id.New()
	tests := []struct {
		name    string
		starts  []uuid.UUID // earlier StartPublishing calls, in order
		job     uuid.UUID
		wantErr apperror.Code
	}{
		{name: "ready", job: first},
		{name: "the same job resumes its cut-short attempt", starts: []uuid.UUID{first}, job: first},
		{name: "another job is refused", starts: []uuid.UUID{first}, job: second, wantErr: apperror.InvalidTransition},
		{name: "no job", job: uuid.Nil, wantErr: apperror.ValidationFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, article := readyArticle(t)
			for _, j := range tt.starts {
				if err := s.StartPublishing(article.ID(), j, now); err != nil {
					t.Fatal(err)
				}
			}
			err := s.StartPublishing(article.ID(), tt.job, now)
			if tt.wantErr != "" {
				if !apperror.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %s", err, tt.wantErr)
				}
				return
			}
			if err != nil || article.Status() != story.StatusPublishing || article.PublishJob() != tt.job {
				t.Fatalf("start = %v, %s by %s", err, article.Status(), article.PublishJob())
			}
			if back, err := story.Rehydrate(s.Snapshot()); err != nil || back.Lead().PublishJob() != tt.job {
				t.Fatalf("publishing job not kept: %v", err)
			}
		})
	}
}

func TestAbandonFailsOnlyAWaitingDeliverable(t *testing.T) {
	publisher, other := id.New(), id.New()
	tests := []struct {
		name     string
		setup    func(s *story.Story, d *story.Deliverable) // from a queued video lead
		step     story.Step
		job      uuid.UUID
		want     bool
		wantStep story.Status // the step a retry resumes
	}{
		{name: "draft never started", step: story.StepDraft, want: true, wantStep: story.StatusQueued},
		{name: "draft cut short", setup: drafting, step: story.StepDraft, want: true, wantStep: story.StatusDrafting},
		{name: "preview render", setup: rendering, step: story.StepPreview, want: true, wantStep: story.StatusRendering},
		{name: "final render", setup: finalizing, step: story.StepFinal, want: true, wantStep: story.StatusFinalizing},
		{name: "publication", setup: publishing(publisher), step: story.StepPublish, job: publisher, want: true, wantStep: story.StatusPublishing},
		{name: "another job's publication", setup: publishing(publisher), step: story.StepPublish, job: other},
		{name: "draft moved on to rendering", setup: rendering, step: story.StepDraft},
		{name: "render of a deliverable in review", setup: inReview, step: story.StepPreview},
		{name: "preview job, final render running", setup: finalizing, step: story.StepPreview},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStory(t, outputs(t, true, false, ""))
			d := s.Lead()
			if tt.setup != nil {
				tt.setup(s, d)
			}
			before := d.Status()
			got, err := s.Abandon(d.ID(), tt.step, tt.job, "worker lease expired", now)
			if err != nil || got != tt.want {
				t.Fatalf("abandon = %v, %v; want %v", got, err, tt.want)
			}
			if !tt.want {
				if d.Status() != before {
					t.Fatalf("left alone, yet %s became %s", before, d.Status())
				}
				return
			}
			if d.Status() != story.StatusFailed || d.Failure() != "worker lease expired" || d.FailedStep() != tt.wantStep {
				t.Fatalf("abandoned = %s %q at %s", d.Status(), d.Failure(), d.FailedStep())
			}
			if _, err := s.Retry(d.ID(), now); err != nil {
				t.Fatalf("retry = %v", err)
			}
		})
	}
}

func drafting(s *story.Story, d *story.Deliverable) { _, _ = s.StartDrafting(d.ID(), now) }

func rendering(s *story.Story, d *story.Deliverable) {
	drafting(s, d)
	_, _ = s.Drafted(d.ID(), nil, "", "", story.Measures{}, now)
}

func inReview(s *story.Story, d *story.Deliverable) {
	rendering(s, d)
	_ = s.Rendered(d.ID(), 0, now)
}

func finalizing(s *story.Story, d *story.Deliverable) {
	inReview(s, d)
	_, _ = s.Approve(d.ID(), id.New(), id.New, now)
}

func publishing(job uuid.UUID) func(s *story.Story, d *story.Deliverable) {
	return func(s *story.Story, d *story.Deliverable) {
		finalizing(s, d)
		_ = s.Rendered(d.ID(), 0, now)
		_ = s.StartPublishing(d.ID(), job, now)
	}
}

func TestMeasuresFollowTheLatestRevision(t *testing.T) {
	s := newStory(t, outputs(t, true, false, pipelinedomain.KindVideo))
	video := s.Lead()
	editor := id.New()
	check := func(step string, rev story.Revision, want story.Measures) {
		t.Helper()
		if rev.Measures != want || video.Measures() != want {
			t.Fatalf("%s: revision %+v, deliverable %+v, want %+v", step, rev.Measures, video.Measures(), want)
		}
	}

	_, _ = s.StartDrafting(video.ID(), now)
	ema := story.Narrator{Engine: "ema", Voice: "ema"}
	rev, _ := s.Drafted(video.ID(), nil, "", "", story.Measures{Duration: time.Hour, Words: 112, Narrator: ema}, now)
	check("drafted", rev, story.Measures{Words: 112, Narrator: ema}) // the length comes from the render
	_ = s.Rendered(video.ID(), 0, now)                               // not measured: nothing changes
	check("unmeasured render", rev, story.Measures{Words: 112, Narrator: ema})

	fb, _ := story.NewFeedback([]story.Note{{Text: "Shorter", Scope: story.ScopeScript}}, editor, now)
	_ = s.RequestChanges(video.ID(), fb, now)
	_, _ = s.StartDrafting(video.ID(), now)
	eleven := story.Narrator{Engine: "elevenlabs", Voice: "JBFqnCBsd6RMkjVDRZzb", Model: "eleven_multilingual_v2"}
	rev, _ = s.Drafted(video.ID(), nil, "", "", story.Measures{Words: 120, Narrator: eleven}, now)
	check("redrafted", rev, story.Measures{Words: 120, Narrator: eleven})
	_ = s.Rendered(video.ID(), 47*time.Second, now)
	if want := (story.Measures{Duration: 47 * time.Second, Words: 120, Narrator: eleven}); video.Measures() != want {
		t.Fatalf("rendered = %+v, want %+v", video.Measures(), want)
	}

	// A metadata edit keeps the picture, so the length carries over.
	rev, _ = s.Edited(video.ID(), nil, editor, nil, 120, now)
	check("metadata edit", rev, story.Measures{Duration: 47 * time.Second, Words: 120, Narrator: eleven})

	// A narration edit goes back to the agent: the length is unknown
	// until the next render; the voice stays until it reads it again.
	retime, _ := story.NewFeedback([]story.Note{{Text: "re-time", Scope: story.ScopeScript}}, editor, now)
	rev, _ = s.Edited(video.ID(), nil, editor, &retime, 98, now)
	check("narration edit", rev, story.Measures{Words: 98, Narrator: eleven})

	back, err := story.Rehydrate(s.Snapshot())
	if err != nil || back.Lead().Measures() != (story.Measures{Words: 98, Narrator: eleven}) {
		t.Fatalf("rehydrated measures = %+v, %v", back.Lead().Measures(), err)
	}
}

func TestNewFeedback(t *testing.T) {
	neg, at3, at9 := -1.0, 3.0, 9.0
	many := make([]story.Note, story.MaxFeedbackNotes+1)
	for i := range many {
		many[i] = story.Note{Text: "ok"}
	}
	tests := []struct {
		name  string
		notes []story.Note
		ok    bool
		// The texts in the order kept, when ok.
		order []string
	}{
		{"one note", []story.Note{{Text: "ok"}}, true, []string{"ok"}},
		{"no notes", nil, false, nil},
		{"blank note", []story.Note{{Text: "ok"}, {Text: "  ", Scope: story.ScopeAll}}, false, nil},
		{"unknown scope", []story.Note{{Text: "ok", Scope: story.Scope("tone")}}, false, nil},
		{"negative time", []story.Note{{Text: "ok", Scope: story.ScopeVisuals, AtSeconds: &neg}}, false, nil},
		{"too long", []story.Note{{Text: strings.Repeat("a", story.MaxFeedbackRunes+1)}}, false, nil},
		{"too many", many, false, nil},
		{"at the limit", many[:story.MaxFeedbackNotes], true, nil},
		{
			"untimed first, then by time",
			[]story.Note{{Text: "late", AtSeconds: &at9}, {Text: "whole"}, {Text: "early", AtSeconds: &at3}, {Text: "tone"}},
			true, []string{"whole", "tone", "early", "late"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fb, err := story.NewFeedback(tt.notes, uuid.Nil, now)
			if (err == nil) != tt.ok {
				t.Fatalf("NewFeedback = %v, want ok %v", err, tt.ok)
			}
			if err != nil {
				return
			}
			for _, n := range fb.Notes {
				if n.Scope == "" {
					t.Error("empty scope not defaulted")
				}
			}
			if tt.order != nil {
				got := make([]string, len(fb.Notes))
				for i, n := range fb.Notes {
					got[i] = n.Text
				}
				if !slices.Equal(got, tt.order) {
					t.Errorf("order = %v, want %v", got, tt.order)
				}
			}
		})
	}
}

// Feedback stored before it carried several notes reads as one note.
func TestFeedbackJSON(t *testing.T) {
	by := uuid.MustParse("01a14343-5400-7c50-a726-d5f8ab86553c")
	tests := []struct {
		name  string
		raw   string
		notes []story.Note
	}{
		{
			"legacy single note",
			`{"text":"Slow the voice down","scope":"voice","atSeconds":21.5,"by":"` + by.String() + `","at":"2026-10-13T09:00:00Z"}`,
			[]story.Note{{Text: "Slow the voice down", Scope: story.ScopeVoice, AtSeconds: ptr(21.5)}},
		},
		{
			"legacy without a time or scope",
			`{"text":"Shorter","by":"` + by.String() + `","at":"2026-10-13T09:00:00Z"}`,
			[]story.Note{{Text: "Shorter", Scope: story.ScopeAll}},
		},
		{
			"notes",
			`{"notes":[{"text":"Tighter intro","scope":"all"},{"text":"Wrong chart","scope":"visuals","atSeconds":14.2}],"by":"` + by.String() + `","at":"2026-10-13T09:00:00Z"}`,
			[]story.Note{{Text: "Tighter intro", Scope: story.ScopeAll}, {Text: "Wrong chart", Scope: story.ScopeVisuals, AtSeconds: ptr(14.2)}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var fb story.Feedback
			if err := json.Unmarshal([]byte(tt.raw), &fb); err != nil {
				t.Fatal(err)
			}
			if fb.By != by || !fb.At.Equal(now) {
				t.Fatalf("by, at = %v, %v", fb.By, fb.At)
			}
			if !slices.EqualFunc(fb.Notes, tt.notes, sameNote) {
				t.Fatalf("notes = %+v, want %+v", fb.Notes, tt.notes)
			}
			// It writes the new shape and reads it back the same.
			raw, _ := json.Marshal(fb)
			var back story.Feedback
			if err := json.Unmarshal(raw, &back); err != nil || !slices.EqualFunc(back.Notes, tt.notes, sameNote) {
				t.Fatalf("round trip %s = %+v, %v", raw, back.Notes, err)
			}
		})
	}
}

func sameNote(a, b story.Note) bool {
	return a.Text == b.Text && a.Scope == b.Scope &&
		(a.AtSeconds == nil) == (b.AtSeconds == nil) && (a.AtSeconds == nil || *a.AtSeconds == *b.AtSeconds)
}

func ptr[T any](v T) *T { return &v }

// A story that reviews scripts first stops each video at its script:
// changes revise the script, approval builds the video, which is then
// reviewed and approved as usual.
func TestScriptReviewLifecycle(t *testing.T) {
	idea, _ := story.NewIdea("Kaygı", "açı", nil)
	s, err := story.New(id.New(), story.Plan{
		WorkspaceID: id.New(), Origin: story.OriginAdHoc, Language: pipelinedomain.Turkish, Idea: idea,
		Outputs: outputs(t, true, true, pipelinedomain.KindVideo),
		Brief:   story.Brief{Production: pipelinedomain.Production{ReviewAt: pipelinedomain.ReviewScript}},
	}, id.New, now)
	if err != nil {
		t.Fatal(err)
	}
	v := s.Lead()
	step := func(name string, err error, wantStatus story.Status, wantScript bool) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if v.Status() != wantStatus || s.AtScript(v.ID()) != wantScript {
			t.Fatalf("%s: status %s at script %v, want %s %v", name, v.Status(), s.AtScript(v.ID()), wantStatus, wantScript)
		}
	}
	step("new", nil, story.StatusQueued, true)

	_, err = s.StartDrafting(v.ID(), now)
	rev, _ := s.Drafted(v.ID(), nil, "s1", "", story.Measures{Words: 80}, now)
	step("script drafted", err, story.StatusReview, true)
	if rev.Stage != story.StageScript {
		t.Fatalf("script revision stage = %q", rev.Stage)
	}

	fb, _ := story.NewFeedback([]story.Note{{Text: "Girişi kısalt", Scope: story.ScopeScript}}, id.New(), now)
	if _, err := s.Edited(v.ID(), nil, id.New(), &fb, 70, now); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("re-timing an unnarrated script: err = %v", err)
	}
	edit, err := s.Edited(v.ID(), nil, id.New(), nil, 70, now)
	step("script edited", err, story.StatusReview, true)
	if edit.Stage != story.StageScript {
		t.Fatalf("edited script revision stage = %q", edit.Stage)
	}

	step("changes requested", s.RequestChanges(v.ID(), fb, now), story.StatusQueued, true)
	_, _ = s.StartDrafting(v.ID(), now)
	_, err = s.Drafted(v.ID(), nil, "s1", "", story.Measures{}, now)
	step("script revised", err, story.StatusReview, true)

	queued, err := s.Approve(v.ID(), id.New(), id.New, now)
	step("script approved", err, story.StatusQueued, false)
	if len(queued) != 0 || !v.ApprovedAt().IsZero() || v.ScriptApprovedAt().IsZero() {
		t.Fatalf("script approval queued %d, approved at %v", len(queued), v.ApprovedAt())
	}

	_, _ = s.StartDrafting(v.ID(), now)
	rev, err = s.Drafted(v.ID(), nil, "s1", "", story.Measures{}, now)
	step("video drafted", err, story.StatusRendering, false)
	if rev.Stage != story.StageFull {
		t.Fatalf("video revision stage = %q", rev.Stage)
	}
	step("rendered", s.Rendered(v.ID(), 0, now), story.StatusReview, false)
	_, err = s.Approve(v.ID(), id.New(), id.New, now)
	step("video approved", err, story.StatusFinalizing, false)

	// An article never stops at a script.
	if a := s.Deliverables()[1]; s.AtScript(a.ID()) {
		t.Fatal("the article is at a script stage")
	}
}

func TestRenderCovers(t *testing.T) {
	tests := []struct {
		name   string
		got    story.Render
		want   story.Render
		covers bool
	}{
		{name: "same", got: story.Render{Scale: 1, FPS: 30}, want: story.Render{Scale: 1, FPS: 30}, covers: true},
		{name: "sharper", got: story.Render{Scale: 1, FPS: 30}, want: story.Render{Scale: 2.0 / 3, FPS: 30}, covers: true},
		{name: "softer", got: story.Render{Scale: 0.5, FPS: 30}, want: story.Render{Scale: 1, FPS: 30}},
		{name: "fewer frames", got: story.Render{Scale: 1, FPS: 15}, want: story.Render{Scale: 1, FPS: 30}},
		{name: "more frames", got: story.Render{Scale: 1, FPS: 30}, want: story.Render{Scale: 1, FPS: 60}},
		{name: "unknown", want: story.Render{Scale: 0.5, FPS: 30}},
		{name: "unknown frame rate", got: story.Render{Scale: 1}, want: story.Render{Scale: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.got.Covers(tt.want); got != tt.covers {
				t.Fatalf("%+v.Covers(%+v) = %v, want %v", tt.got, tt.want, got, tt.covers)
			}
		})
	}
}

func TestNewAnnotation(t *testing.T) {
	by := id.New()
	at := time.Date(2026, 10, 17, 9, 30, 0, 123456789, time.FixedZone("TRT", 3*3600))
	tests := []struct {
		name, text string
		by         uuid.UUID
		want       story.Annotation
		code       apperror.Code
	}{
		{name: "trimmed", text: "  Sesi Ali onayladı \n", by: by,
			want: story.Annotation{Text: "Sesi Ali onayladı", By: by, At: time.Date(2026, 10, 17, 6, 30, 0, 123000000, time.UTC)}},
		{name: "blank removes the note", text: " \n\t", by: by},
		{name: "blank needs no author", text: ""},
		{name: "at the limit", text: strings.Repeat("ş", story.MaxAnnotationRunes), by: by,
			want: story.Annotation{Text: strings.Repeat("ş", story.MaxAnnotationRunes), By: by, At: time.Date(2026, 10, 17, 6, 30, 0, 123000000, time.UTC)}},
		{name: "too long", text: strings.Repeat("ş", story.MaxAnnotationRunes+1), by: by, code: apperror.ValidationFailed},
		{name: "no author", text: "not", code: apperror.ValidationFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := story.NewAnnotation(tt.text, tt.by, at)
			if tt.code != "" {
				if !apperror.Is(err, tt.code) {
					t.Fatalf("NewAnnotation() error = %v, want %s", err, tt.code)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("NewAnnotation() = %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

var pullRequest = story.PullRequest{Repo: "o/site", Number: 7, URL: "https://github.com/o/site/pull/7", Branch: "ekin/x"}

// mergingArticle returns a story whose article lead went out as a pull
// request that is not merged yet.
func mergingArticle(t *testing.T) (*story.Story, *story.Deliverable) {
	t.Helper()
	s, article := readyArticle(t)
	if err := s.StartPublishing(article.ID(), id.New(), now); err != nil {
		t.Fatal(err)
	}
	pr := pullRequest
	if err := s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x", PullRequest: &pr}, now); err != nil {
		t.Fatal(err)
	}
	return s, article
}

func TestPullRequestLifecycle(t *testing.T) {
	s, article := mergingArticle(t)
	if article.Status() != story.StatusMerging || s.Status() != story.StatusMerging {
		t.Fatalf("after opening the pull request: %s, story %s", article.Status(), s.Status())
	}
	if pub := article.Publication(); pub == nil || pub.PullRequest == nil || *pub.PullRequest != pullRequest {
		t.Fatalf("publication = %+v", pub)
	}
	back, err := story.Rehydrate(s.Snapshot())
	if err != nil || back.Lead().Status() != story.StatusMerging || back.Lead().Publication().PullRequest.Number != 7 {
		t.Fatalf("rehydrated merging article: %v", err)
	}
	if _, err := s.ReleaseDerived(article.ID(), now); !apperror.Is(err, apperror.InvalidTransition) {
		t.Fatalf("released derived deliverables before the merge: %v", err)
	}
	merged := now.Add(26 * time.Hour)
	if err := s.Merged(article.ID(), merged); err != nil {
		t.Fatal(err)
	}
	if article.Status() != story.StatusPublished || !article.Publication().At.Equal(merged) || article.Publication().PullRequest == nil {
		t.Fatalf("after the merge: %s at %v", article.Status(), article.Publication().At)
	}
	if err := s.Merged(article.ID(), merged); !apperror.Is(err, apperror.InvalidTransition) {
		t.Fatalf("merged twice: %v", err)
	}
}

func TestClosedPullRequestRetriesWithANewOne(t *testing.T) {
	s, article := mergingArticle(t)
	if err := s.Fail(article.ID(), "the pull request was closed without merging", now); err != nil {
		t.Fatal(err)
	}
	if article.Status() != story.StatusFailed || article.FailedStep() != story.StatusMerging {
		t.Fatalf("closed = %s / %s", article.Status(), article.FailedStep())
	}
	next, err := s.Retry(article.ID(), now)
	if err != nil || next != story.StatusReady || article.Publication() != nil {
		t.Fatalf("retry = %s %v, publication %+v", next, err, article.Publication())
	}
	if err := s.StartPublishing(article.ID(), id.New(), now); err != nil {
		t.Fatalf("publish again after the retry: %v", err)
	}
}

func TestPublishedValidatesPullRequest(t *testing.T) {
	for name, pr := range map[string]story.PullRequest{
		"no repository": {Number: 7, URL: "https://github.com/o/site/pull/7"},
		"no number":     {Repo: "o/site", URL: "https://github.com/o/site/pull/7"},
		"no URL":        {Repo: "o/site", Number: 7},
	} {
		t.Run(name, func(t *testing.T) {
			s, article := readyArticle(t)
			_ = s.StartPublishing(article.ID(), id.New(), now)
			err := s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", PullRequest: &pr}, now)
			if !apperror.Is(err, apperror.ValidationFailed) || article.Status() != story.StatusPublishing {
				t.Fatalf("err = %v, status %s", err, article.Status())
			}
		})
	}
}

func TestRehydrateRefusesMergingWithoutPullRequest(t *testing.T) {
	s, _ := mergingArticle(t)
	snap := s.Snapshot()
	snap.Deliverables[0].Published.PullRequest = nil
	if _, err := story.Rehydrate(snap); err == nil {
		t.Fatal("rehydrated a merging deliverable without its pull request")
	}
}

func TestChangeLifecycle(t *testing.T) {
	idea, _ := story.NewIdea("Fix missing descriptions", "", nil)
	findings := []story.Finding{{ID: id.New(), Rule: "description_missing", Severity: "warning", URL: "https://example.com/a"}}
	plan := story.Plan{WorkspaceID: id.New(), Origin: story.OriginAdHoc, Language: pipelinedomain.English, Idea: idea,
		Outputs: pipelinedomain.NewChangeOutputs(), Brief: story.Brief{Findings: findings}}
	s, err := story.New(id.New(), plan, id.New, now)
	if err != nil {
		t.Fatal(err)
	}
	d := s.Lead()
	if len(s.Deliverables()) != 1 || !d.IsChange() || d.Status() != story.StatusQueued || d.Video() != nil || d.Article() != nil {
		t.Fatalf("change story: %d deliverables, lead %s %s", len(s.Deliverables()), d.Kind(), d.Status())
	}
	drafting(s, d)
	if _, err := s.Drafted(d.ID(), map[string]string{story.ArtifactPatch: "k"}, "sess", "", story.Measures{}, now); err != nil {
		t.Fatal(err)
	}
	if d.Status() != story.StatusReview {
		t.Fatalf("a drafted change is %s, want review (no render)", d.Status())
	}
	queued, err := s.Approve(d.ID(), id.New(), id.New, now)
	if err != nil || len(queued) != 0 || d.Status() != story.StatusReady {
		t.Fatalf("approve: %v, %d queued, %s", err, len(queued), d.Status())
	}
	back, err := story.Rehydrate(s.Snapshot())
	if err != nil || !back.Lead().IsChange() || len(back.Brief().Findings) != 1 || back.Brief().Findings[0] != findings[0] {
		t.Fatalf("rehydrated change: %v %+v", err, back.Brief().Findings)
	}

	plan.Outputs = outputs(t, false, true, "")
	if _, err := story.New(id.New(), plan, id.New, now); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("an article fixing findings: %v", err)
	}
	plan.Outputs = pipelinedomain.NewChangeOutputs()
	plan.Brief.Findings = make([]story.Finding, story.MaxFindings+1)
	if _, err := story.New(id.New(), plan, id.New, now); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("too many findings: %v", err)
	}
}

func TestLivePages(t *testing.T) {
	tests := []struct {
		name    string
		publish *story.Publication // nil leaves the article unpublished
		want    []string
	}{
		{name: "nothing live yet"},
		{name: "a published article", publish: &story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x"}, want: []string{"https://example.com/blog/x/"}},
		{name: "a non-web address is not a page", publish: &story.Publication{URL: "youtube:abc", ExternalID: "abc"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, article := readyArticle(t)
			if tt.publish != nil {
				if err := s.StartPublishing(article.ID(), id.New(), now); err != nil {
					t.Fatal(err)
				}
				if err := s.Published(article.ID(), *tt.publish, now); err != nil {
					t.Fatal(err)
				}
			}
			var got []string
			for _, p := range s.LivePages() {
				got = append(got, p.URL)
				if !p.At.Equal(now) {
					t.Fatalf("%s went live at %v, want %v", p.URL, p.At, now)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("LivePages() = %v, want %v", got, tt.want)
			}
		})
	}
}

// publishedArticle is an article that went live directly, at `now`.
func publishedArticle(t *testing.T) (*story.Story, *story.Deliverable) {
	t.Helper()
	s, article := readyArticle(t)
	if err := s.StartPublishing(article.ID(), id.New(), now); err != nil {
		t.Fatal(err)
	}
	if err := s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x"}, now); err != nil {
		t.Fatal(err)
	}
	return s, article
}

func feedback(t *testing.T) story.Feedback {
	t.Helper()
	fb, err := story.NewFeedback([]story.Note{{Text: "Shorten the intro", Scope: story.ScopeAll}}, id.New(), now)
	if err != nil {
		t.Fatal(err)
	}
	return fb
}

func TestReviseOnlyAPublishedArticle(t *testing.T) {
	tests := map[string]func(t *testing.T) (*story.Story, *story.Deliverable){
		"in review": func(t *testing.T) (*story.Story, *story.Deliverable) {
			s := newStory(t, outputs(t, false, true, ""))
			a := s.Lead()
			inReview(s, a)
			return s, a
		},
		"ready": readyArticle,
		"a video": func(t *testing.T) (*story.Story, *story.Deliverable) {
			s := newStory(t, outputs(t, true, false, pipelinedomain.KindVideo, pipelinedomain.English))
			v := s.Lead()
			finalizing(s, v)
			_ = s.Rendered(v.ID(), 0, now)
			_ = s.StartPublishing(v.ID(), id.New(), now)
			_ = s.Published(v.ID(), story.Publication{URL: "https://youtu.be/x", ExternalID: "x"}, now)
			return s, v
		},
	}
	for name, setup := range tests {
		t.Run(name, func(t *testing.T) {
			s, d := setup(t)
			before := d.Status()
			if err := s.Revise(d.ID(), feedback(t), now); !apperror.Is(err, apperror.InvalidTransition) || d.Status() != before {
				t.Fatalf("revise = %v, status %s (was %s)", err, d.Status(), before)
			}
		})
	}
}

func TestReviseKeepsThePageLiveUntilTheRevisionIsPublished(t *testing.T) {
	s, article := publishedArticle(t)
	first := article.Publication().At
	later := now.Add(48 * time.Hour)
	if err := s.Revise(article.ID(), feedback(t), later); err != nil {
		t.Fatal(err)
	}
	if article.Status() != story.StatusQueued || !article.Revising() || article.PendingFeedback() == nil {
		t.Fatalf("revised = %s, revising %v, feedback %v", article.Status(), article.Revising(), article.PendingFeedback())
	}
	if pages := s.LivePages(); len(pages) != 1 || pages[0].URL != "https://example.com/blog/x/" {
		t.Fatalf("live pages while revising = %+v", pages)
	}
	if fb, err := s.StartDrafting(article.ID(), later); err != nil || fb == nil {
		t.Fatalf("drafting = %v %v", fb, err)
	}
	rev, err := s.Drafted(article.ID(), nil, "sess", "", story.Measures{}, later)
	if err != nil || rev.Number != 2 || article.Status() != story.StatusReview || !article.Revising() {
		t.Fatalf("drafted = %d %v, %s", rev.Number, err, article.Status())
	}
	if _, err := s.Approve(article.ID(), id.New(), id.New, later); err != nil {
		t.Fatal(err)
	}
	if err := s.StartPublishing(article.ID(), id.New(), later); err != nil {
		t.Fatal(err)
	}
	if pub := article.Publication(); pub == nil || !pub.At.Equal(first) || !article.Revising() {
		t.Fatalf("publication while going out = %+v", pub)
	}
	if err := s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x"}, later); err != nil {
		t.Fatal(err)
	}
	pub := article.Publication()
	if article.Status() != story.StatusPublished || article.Revising() || !pub.At.Equal(later) || !pub.Since().Equal(first) {
		t.Fatalf("revised and published = %s, revising %v, %+v", article.Status(), article.Revising(), pub)
	}
}

func TestRejectingARevisionLeavesTheArticlePublished(t *testing.T) {
	for _, step := range []string{"queued", "review", "failed"} {
		t.Run(step, func(t *testing.T) {
			s, article := publishedArticle(t)
			_ = s.Revise(article.ID(), feedback(t), now)
			switch step {
			case "review":
				_, _ = s.StartDrafting(article.ID(), now)
				_, _ = s.Drafted(article.ID(), nil, "", "", story.Measures{}, now)
			case "failed":
				_, _ = s.StartDrafting(article.ID(), now)
				_ = s.Fail(article.ID(), "agent stopped", now)
			}
			if err := s.Reject(article.ID(), now); err != nil {
				t.Fatal(err)
			}
			if article.Status() != story.StatusPublished || article.Revising() || article.PendingFeedback() != nil || article.Failure() != "" {
				t.Fatalf("after rejecting = %s, revising %v, pending %v", article.Status(), article.Revising(), article.PendingFeedback())
			}
			if err := s.Revise(article.ID(), feedback(t), now); err != nil {
				t.Fatalf("revise again: %v", err)
			}
		})
	}
}

func TestARevisionsClosedPullRequestRestoresTheLivePage(t *testing.T) {
	s, article := publishedArticle(t)
	first := article.Publication().At
	later := now.Add(24 * time.Hour)
	_ = s.Revise(article.ID(), feedback(t), later)
	_, _ = s.StartDrafting(article.ID(), later)
	_, _ = s.Drafted(article.ID(), nil, "", "", story.Measures{}, later)
	_, _ = s.Approve(article.ID(), id.New(), id.New, later)
	_ = s.StartPublishing(article.ID(), id.New(), later)
	pr := pullRequest
	if err := s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x", PullRequest: &pr}, later); err != nil {
		t.Fatal(err)
	}
	if article.Status() != story.StatusMerging || !article.Publication().Since().Equal(first) {
		t.Fatalf("pull request = %s, %+v", article.Status(), article.Publication())
	}
	if err := s.Fail(article.ID(), "closed", later); err != nil {
		t.Fatal(err)
	}
	// Dropping the revision brings the earlier page back as it was.
	dropped, _ := story.Rehydrate(s.Snapshot())
	if err := dropped.Reject(article.ID(), later); err != nil {
		t.Fatal(err)
	}
	if d, _ := dropped.Deliverable(article.ID()); d.Status() != story.StatusPublished || d.Publication().PullRequest != nil || !d.Publication().At.Equal(first) {
		t.Fatalf("rejected = %s %+v", d.Status(), d.Publication())
	}
	// Retrying publishes the revision again, still as a revision of the live page.
	next, err := s.Retry(article.ID(), later)
	if err != nil || next != story.StatusReady || article.Publication() == nil || !article.Revising() {
		t.Fatalf("retry = %s %v, %+v, revising %v", next, err, article.Publication(), article.Revising())
	}
}

func TestReviseWhileThePullRequestWaits(t *testing.T) {
	s, article := mergingArticle(t)
	if err := s.Revise(article.ID(), feedback(t), now); err != nil {
		t.Fatal(err)
	}
	if article.Status() != story.StatusQueued || !article.Revising() || !article.Publication().Pending || article.Publication().PullRequest == nil {
		t.Fatalf("revised = %s, revising %v, %+v", article.Status(), article.Revising(), article.Publication())
	}
	if pages := s.LivePages(); len(pages) != 0 {
		t.Fatalf("a page whose pull request is not merged is live: %+v", pages)
	}
	later := now.Add(time.Hour)
	_, _ = s.StartDrafting(article.ID(), later)
	_, _ = s.Drafted(article.ID(), nil, "", "", story.Measures{}, later)
	_, _ = s.Approve(article.ID(), id.New(), id.New, later)
	_ = s.StartPublishing(article.ID(), id.New(), later)
	pr := pullRequest
	if err := s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x", PullRequest: &pr}, later); err != nil {
		t.Fatal(err)
	}
	if pub := article.Publication(); article.Status() != story.StatusMerging || !pub.Pending || pub.Prior != nil || !pub.Since().Equal(now) {
		t.Fatalf("after updating the pull request = %s, %+v", article.Status(), pub)
	}
	// Discarding a revision leaves the pull request waiting as it was.
	if err := s.Revise(article.ID(), feedback(t), later); err != nil {
		t.Fatal(err)
	}
	if err := s.Reject(article.ID(), later); err != nil {
		t.Fatal(err)
	}
	if article.Status() != story.StatusMerging || article.Revising() {
		t.Fatalf("after discarding = %s", article.Status())
	}
	if err := s.Merged(article.ID(), later); err != nil {
		t.Fatalf("the pull request merges after the discarded revision: %v", err)
	}
	if pub := article.Publication(); pub.Pending || len(s.LivePages()) != 1 {
		t.Fatalf("merged = %+v, live %+v", pub, s.LivePages())
	}
}

func TestRevisionOfALivePageViaPullRequestKeepsThePageLive(t *testing.T) {
	s, article := publishedArticle(t)
	later := now.Add(time.Hour)
	_ = s.Revise(article.ID(), feedback(t), later)
	_, _ = s.StartDrafting(article.ID(), later)
	_, _ = s.Drafted(article.ID(), nil, "", "", story.Measures{}, later)
	_, _ = s.Approve(article.ID(), id.New(), id.New, later)
	_ = s.StartPublishing(article.ID(), id.New(), later)
	pr := pullRequest
	_ = s.Published(article.ID(), story.Publication{URL: "https://example.com/blog/x/", ExternalID: "x", PullRequest: &pr}, later)
	if pages := s.LivePages(); article.Status() != story.StatusMerging || len(pages) != 1 {
		t.Fatalf("waiting for the pull request: %s, live %+v", article.Status(), pages)
	}
	// Revised again before the merge: the live page is still the first one.
	if err := s.Revise(article.ID(), feedback(t), later); err != nil {
		t.Fatal(err)
	}
	if prior := article.Publication().Prior; prior == nil || !prior.At.Equal(now) {
		t.Fatalf("prior = %+v", article.Publication().Prior)
	}
	_ = s.Reject(article.ID(), later)
	if err := s.Merged(article.ID(), later); err != nil || article.Publication().Prior != nil {
		t.Fatalf("merged = %v, %+v", err, article.Publication())
	}
}

func TestRevisingALeadRevisesItsPublishedTranslations(t *testing.T) {
	for _, tt := range []struct {
		name string
		pr   *story.PullRequest
	}{{name: "published"}, {name: "waiting for its pull request", pr: &pullRequest}} {
		t.Run(tt.name, func(t *testing.T) {
			a, _ := pipelinedomain.NewArticleSpec(900, []pipelinedomain.Language{pipelinedomain.English})
			o, err := pipelinedomain.NewOutputs(nil, &a, "")
			if err != nil {
				t.Fatal(err)
			}
			s := newStory(t, o)
			lead := s.Lead()
			_, _ = s.StartDrafting(lead.ID(), now)
			_, _ = s.Drafted(lead.ID(), nil, "", "", story.Measures{}, now)
			translations, err := s.Approve(lead.ID(), id.New(), id.New, now)
			if err != nil || len(translations) != 1 {
				t.Fatalf("approve = %d translations, %v", len(translations), err)
			}
			tr := translations[0]
			_ = s.StartPublishing(lead.ID(), id.New(), now)
			_ = s.Published(lead.ID(), story.Publication{URL: "https://example.com/x/", ExternalID: "x"}, now)
			_, _ = s.StartDrafting(tr.ID(), now)
			_, _ = s.Drafted(tr.ID(), nil, "", "", story.Measures{}, now)
			_, _ = s.Approve(tr.ID(), id.New(), id.New, now)
			_ = s.StartPublishing(tr.ID(), id.New(), now)
			if err := s.Published(tr.ID(), story.Publication{URL: "https://example.com/en/x/", ExternalID: "x", PullRequest: tt.pr}, now); err != nil {
				t.Fatal(err)
			}

			later := now.Add(time.Hour)
			if err := s.Revise(lead.ID(), feedback(t), later); err != nil {
				t.Fatal(err)
			}
			_, _ = s.StartDrafting(lead.ID(), later)
			_, _ = s.Drafted(lead.ID(), nil, "", "", story.Measures{}, later)
			queued, err := s.Approve(lead.ID(), id.New(), id.New, later)
			if err != nil || len(queued) != 1 || queued[0] != tr {
				t.Fatalf("approving the revision queued %d, %v; want the translation", len(queued), err)
			}
			fb, err := s.StartDrafting(tr.ID(), later)
			if err != nil || fb == nil || !tr.Revising() || !strings.Contains(fb.Notes[0].Text, "source article") {
				t.Fatalf("translation: %v %v, revising %v", fb, err, tr.Revising())
			}
			// Approving a translation's own revision queues nothing more.
			_, _ = s.Drafted(tr.ID(), nil, "", "", story.Measures{}, later)
			if more, err := s.Approve(tr.ID(), id.New(), id.New, later); err != nil || len(more) != 0 {
				t.Fatalf("approving the translation's revision queued %d, %v", len(more), err)
			}
		})
	}
}
