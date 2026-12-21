package production_test

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/claude"
	"github.com/ahmethakanbesel/ekin/internal/adapter/extract"
	"github.com/ahmethakanbesel/ekin/internal/adapter/render"
	"github.com/ahmethakanbesel/ekin/internal/agenttool"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/blob"
	"github.com/ahmethakanbesel/ekin/internal/db"
	"github.com/ahmethakanbesel/ekin/internal/db/dbtest"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	librarydomain "github.com/ahmethakanbesel/ekin/internal/domain/library/v1"
	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	seodomain "github.com/ahmethakanbesel/ekin/internal/domain/seo/v1"
	settingsdomain "github.com/ahmethakanbesel/ekin/internal/domain/settings/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
	templatedomain "github.com/ahmethakanbesel/ekin/internal/domain/template/v1"
	voicedomain "github.com/ahmethakanbesel/ekin/internal/domain/voice/v1"
	workspacedomain "github.com/ahmethakanbesel/ekin/internal/domain/workspace/v1"
	jobrepo "github.com/ahmethakanbesel/ekin/internal/repository/job/v1"
	knowledgerepo "github.com/ahmethakanbesel/ekin/internal/repository/knowledge/v1"
	pipelinerepo "github.com/ahmethakanbesel/ekin/internal/repository/pipeline/v1"
	seorepo "github.com/ahmethakanbesel/ekin/internal/repository/seo/v1"
	settingsrepo "github.com/ahmethakanbesel/ekin/internal/repository/settings/v1"
	storyrepo "github.com/ahmethakanbesel/ekin/internal/repository/story/v1"
	templaterepo "github.com/ahmethakanbesel/ekin/internal/repository/template/v1"
	workspacerepo "github.com/ahmethakanbesel/ekin/internal/repository/workspace/v1"
	defaultssvc "github.com/ahmethakanbesel/ekin/internal/service/defaults/v1"
	jobsvc "github.com/ahmethakanbesel/ekin/internal/service/job/v1"
	knowledgesvc "github.com/ahmethakanbesel/ekin/internal/service/knowledge/v1"
	pipelinesvc "github.com/ahmethakanbesel/ekin/internal/service/pipeline/v1"
	production "github.com/ahmethakanbesel/ekin/internal/service/production/v1"
	seosvc "github.com/ahmethakanbesel/ekin/internal/service/seo/v1"
	settingssvc "github.com/ahmethakanbesel/ekin/internal/service/settings/v1"
	sitesvc "github.com/ahmethakanbesel/ekin/internal/service/site/v1"
	templatesvc "github.com/ahmethakanbesel/ekin/internal/service/template/v1"
	voicesvc "github.com/ahmethakanbesel/ekin/internal/service/voice/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

// fakeAgent plays the authoring agent: it answers idea prompts with
// structured JSON and "writes" deliverables into the working directory.
type fakeAgent struct {
	// changeExtra is appended to the page a change draft edits.
	changeExtra string
	mu          sync.Mutex
	prompts     []claude.Request
	titles      []string
	// seen holds article.md or narration/narration.txt as each draft
	// found them, before writing.
	seen []string
	// lostSessions makes every resume fail as when Claude Code no longer
	// has the session.
	lostSessions bool
	// stop, when set, is called by the next draft, which then fails as
	// cut short: the worker stopping mid-draft.
	stop func()
	// verdicts are the editor's answers to self-review requests, in
	// order; when they run out the editor passes. reviewErr fails them.
	verdicts  []string
	reviewErr error
	reviews   []claude.Request
	// onIdeas, when set, runs once while the agent writes ideas: what
	// happens elsewhere during a planning job.
	onIdeas func()
	// clipDirs holds, per short cut from a long video, the files its
	// draft found in place (path → content).
	clipDirs []map[string]string
	// useLibrary, when set, has video drafts take these library assets
	// with ekin tool library, fetching through library.
	useLibrary []string
	library    agenttool.Fetcher
	// articleTail, when set, is appended to every article draft's body.
	articleTail string
	// files, when set, are written into every video draft (path → content):
	// stock, a score and their credits.
	files map[string]string
	// moveClip, when set, has the next short's draft move its cut to
	// these window sentences with ekin tool clip.
	moveClip []string
	// moments is the answer to a request for moments of a long video;
	// momentPrompts are the requests.
	moments       string
	momentPrompts []string
}

func (a *fakeAgent) Run(ctx context.Context, req claude.Request) (claude.Result, error) {
	a.mu.Lock()
	a.prompts = append(a.prompts, req)
	stop := a.stop
	if len(req.JSONSchema) == 0 {
		a.stop = nil
	}
	a.mu.Unlock()
	if stop != nil && len(req.JSONSchema) == 0 {
		stop()
		return claude.Result{}, ctx.Err()
	}
	if a.lostSessions && req.Resume != "" {
		return claude.Result{}, errors.New("claude: no result (exit status 1): No conversation found with session ID: " + req.Resume)
	}
	if strings.Contains(string(req.JSONSchema), `"moments"`) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.momentPrompts = append(a.momentPrompts, req.Prompt)
		return claude.Result{SessionID: "moments", Structured: json.RawMessage(a.moments)}, nil
	}
	if strings.Contains(string(req.JSONSchema), `"verdict"`) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.reviews = append(a.reviews, req)
		if a.reviewErr != nil {
			return claude.Result{}, a.reviewErr
		}
		answer := `{"verdict":"pass","issues":[]}`
		if len(a.verdicts) > 0 {
			answer, a.verdicts = a.verdicts[0], a.verdicts[1:]
		}
		return claude.Result{SessionID: "editor", Structured: json.RawMessage(answer)}, nil
	}
	if len(req.JSONSchema) > 0 {
		a.mu.Lock()
		onIdeas := a.onIdeas
		a.onIdeas = nil
		a.mu.Unlock()
		if onIdeas != nil {
			onIdeas()
		}
		var ideas []map[string]any
		for _, t := range a.titles {
			ideas = append(ideas, map[string]any{"title": t, "angle": "Bedensel belirtiler üzerinden anlatım.", "keywords": []string{"kaygı"}})
		}
		b, _ := json.Marshal(map[string]any{"ideas": ideas})
		return claude.Result{SessionID: "ideas", Structured: b}, nil
	}
	write := func(name, content string) {
		p := filepath.Join(req.Dir, name)
		_ = os.MkdirAll(filepath.Dir(p), 0o750)
		_ = os.WriteFile(p, []byte(content), 0o600)
	}
	instructions, _ := os.ReadFile(filepath.Join(req.Dir, "INSTRUCTIONS.md"))
	seen, err := os.ReadFile(filepath.Join(req.Dir, "article.md"))
	if err != nil {
		seen, _ = os.ReadFile(filepath.Join(req.Dir, "narration", "narration.txt"))
	}
	a.mu.Lock()
	a.seen = append(a.seen, string(seen))
	a.mu.Unlock()
	if strings.Contains(req.Prompt, "looked at the thumbnails") {
		// Thumbnail-only feedback: new words, nothing else.
		writeThumbnails(req.Dir, toolSpec(req).Thumbnails, "Yeni")
		return claude.Result{SessionID: "session-" + filepath.Base(req.Dir), Text: "new thumbnails"}, nil
	}
	switch {
	case strings.Contains(string(instructions), "# Your task: change the website"):
		return a.change(ctx, req)
	case strings.Contains(string(instructions), "cut a short from a long video"):
		found := map[string]string{}
		_ = filepath.WalkDir(req.Dir, func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.Type().IsRegular() {
				rel, _ := filepath.Rel(req.Dir, p)
				b, _ := os.ReadFile(p) //nolint:gosec // the test's work dir
				found[rel] = string(b)
			}
			return nil
		})
		a.mu.Lock()
		a.clipDirs = append(a.clipDirs, found)
		a.mu.Unlock()
		a.mu.Lock()
		move := a.moveClip
		a.moveClip = nil
		a.mu.Unlock()
		if move != nil {
			env := agenttool.Env{Dir: req.Dir, Stdout: io.Discard, Stderr: io.Discard, Spec: agenttool.Spec{Clip: true}}
			if err := agenttool.Run(ctx, env, append([]string{"clip"}, move...)); err != nil {
				return claude.Result{}, err
			}
		}
		write("script.md", "Sahne 1: Öfkeyi adlandır.")
		write("composition.html", `<script src="/kit/ekin.js"></script>`)
		write("metadata.json", `{"title":"Öfkeyi adlandır #shorts","description":"Kısa açıklama.","tags":["öfke"]}`)
	case strings.Contains(string(instructions), "**the script only**"):
		write("script.md", "Sahne 1: Kaygı nedir? Görsel: bir soru işareti.")
		write("narration/narration.txt", strings.Repeat("Kaygı bedenin bir alarmıdır. ", 10))
		write("metadata.json", `{"title":"Kaygı nedir?","description":"Kısa açıklama.","tags":["kaygı"]}`)
	case strings.Contains(string(instructions), "produce a long-form"):
		write("script.md", "Bölüm 1: Kaygı nedir?")
		write("narration/narration.txt", "Kaygı nedir?")
		write("narration/timings.json", `{"engine": "ema", "voice": "ema", "duration": 120, "words": [{"text":"Kaygı","start":0,"end":0.5}]}`)
		write("narration/speech.wav", "RIFF")
		write("composition.html", `<script src="/kit/ekin.js"></script>`)
		write("metadata.json", `{"title":"Kaygı nedir?","description":"Uzun açıklama.","tags":["kaygı"],`+
			`"chapters":[{"at":0,"title":"Giriş"},{"at":30,"title":"Beden"},{"at":60,"title":"Zihin"}]}`)
		if n := toolSpec(req).Thumbnails; n > 0 {
			write("thumbnail.html", `<script src="/kit/ekin.js"></script><script>Ekin.thumbnails({render(v) {}})</script>`)
			writeThumbnails(req.Dir, n, "Söz")
		}
	case strings.Contains(string(instructions), "produce a"):
		write("script.md", "Sahne 1: Kaygı nedir?")
		write("narration/narration.txt", "Kaygı nedir?")
		write("narration/timings.json", `{"engine": "ema", "voice": "ema", "duration": 20, "words": [{"text":"Kaygı","start":0,"end":0.5}]}`)
		write("narration/speech.wav", "RIFF")
		write("composition.html", `<script src="/kit/ekin.js"></script>`)
		write("metadata.json", `{"title":"Kaygı nedir?","description":"Kısa açıklama.","tags":["kaygı"]}`)
		if err := a.takeFromLibrary(ctx, req); err != nil {
			return claude.Result{}, err
		}
		a.mu.Lock()
		files := a.files
		a.mu.Unlock()
		for name, content := range files {
			write(name, content)
		}
	default:
		body := strings.Repeat("Kaygı ile ilgili açıklayıcı bir cümle. ", 150)
		lead, _ := os.ReadFile(filepath.Join(req.Dir, "sources", "lead.md"))
		if len(lead) > 0 {
			body = "Videoya dayanan yazı. " + body
		}
		a.mu.Lock()
		body += a.articleTail
		a.mu.Unlock()
		if spec := toolSpec(req); spec.Cover {
			// An article whose blog takes a featured image picks a stock photo.
			write("assets/pexels-photo-7.jpg", "jpeg-bytes")
			write("assets/credits.json", `[{"file":"assets/pexels-photo-7.jpg","source":"Pexels","kind":"photo","author":"Ana"}]`)
			env := agenttool.Env{Dir: req.Dir, Spec: spec, Stdout: io.Discard, Stderr: io.Discard}
			if err := agenttool.Run(ctx, env, []string{"cover", "assets/pexels-photo-7.jpg", "--alt", "Pencereden bakan bir kadın"}); err != nil {
				return claude.Result{}, err
			}
		}
		write("article.md", "---\ntitle: \"Kaygı nedir\"\ndescription: \"Kaygının bedensel ve zihinsel belirtilerini, endişeden farkını ve ne zaman destek almak gerektiğini anlatan yazı.\"\nslug: kaygi-nedir\ntags: [kaygi]\n---\n\n"+body)
	}
	return claude.Result{SessionID: "session-" + filepath.Base(req.Dir), Text: "done"}, nil
}

// toolSpec is the tool spec a draft was given.
func toolSpec(req claude.Request) agenttool.Spec {
	var spec agenttool.Spec
	for _, kv := range req.Env {
		if raw, ok := strings.CutPrefix(kv, "EKIN_TOOL_SPEC="); ok {
			_ = json.Unmarshal([]byte(raw), &spec)
		}
	}
	return spec
}

// writeThumbnails writes n thumbnail variants, worded "<word> <n>", the
// last one recommended.
func writeThumbnails(dir string, n int, word string) {
	var variants []map[string]any
	for i := 1; i <= n; i++ {
		variants = append(variants, map[string]any{"n": i, "concept": "type", "text": fmt.Sprintf("%s %d", word, i)})
	}
	b, _ := json.Marshal(map[string]any{"recommended": n, "variants": variants, "note": "kept"})
	_ = os.WriteFile(filepath.Join(dir, "thumbnails.json"), b, 0o600)
}

// takeFromLibrary runs ekin tool library use for each of useLibrary,
// with the tool spec the draft was given.
func (a *fakeAgent) takeFromLibrary(ctx context.Context, req claude.Request) error {
	env := agenttool.Env{Dir: req.Dir, Stdout: io.Discard, Stderr: io.Discard, Library: a.library}
	for _, kv := range req.Env {
		if raw, ok := strings.CutPrefix(kv, "EKIN_TOOL_SPEC="); ok {
			_ = json.Unmarshal([]byte(raw), &env.Spec)
		}
	}
	for _, assetID := range a.useLibrary {
		if err := agenttool.Run(ctx, env, []string{"library", "use", assetID}); err != nil {
			return err
		}
	}
	return nil
}

// fakeRenderer writes placeholder files instead of driving Chrome.
// fakeRenderer writes stand-in files; with scales set it records the
// scale of every video it renders.
type fakeRenderer struct {
	scales *scaleLog
	tracks *trackLog
}

// trackLog records the library tracks cut for a render.
type trackLog struct {
	mu    sync.Mutex
	calls []string
}

type scaleLog struct {
	mu     sync.Mutex
	scales []float64
	rates  []int
}

func (l *scaleLog) all() []float64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]float64(nil), l.scales...)
}

func (l *scaleLog) fps() []int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]int(nil), l.rates...)
}

// compositionLength is 21 s, or a little more than a longer narration
// in dir, as a composition timed to it would last.
func compositionLength(dir string) float64 {
	var t struct {
		Duration float64 `json:"duration"`
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "narration", "timings.json")) //nolint:gosec // the test's work dir
	_ = json.Unmarshal(raw, &t)
	return math.Max(21, t.Duration+0.5)
}

func (fakeRenderer) Probe(_ context.Context, dir, _ string) (render.Meta, []string, error) {
	return render.Meta{Width: 1080, Height: 1920, FPS: 30, Duration: compositionLength(dir)}, nil, nil
}
func (r fakeRenderer) Video(_ context.Context, dir, _ string, opts render.VideoOptions, out string) (render.Meta, error) {
	if r.scales != nil {
		r.scales.mu.Lock()
		r.scales.scales = append(r.scales.scales, opts.Scale)
		r.scales.rates = append(r.scales.rates, opts.FPS)
		r.scales.mu.Unlock()
	}
	fps := 30.0
	if opts.FPS > 0 {
		fps = float64(opts.FPS)
	}
	return render.Meta{Width: 1080, Height: 1920, FPS: fps, Duration: compositionLength(dir)}, os.WriteFile(out, []byte("video"), 0o600)
}
func (fakeRenderer) Music(context.Context, string, float64, string) (float64, error) { return 0.5, nil }
func (r fakeRenderer) MusicTrack(_ context.Context, in string, offset, duration float64, out string) error {
	if r.tracks != nil {
		r.tracks.mu.Lock()
		r.tracks.calls = append(r.tracks.calls, fmt.Sprintf("%s@%g+%g", filepath.Base(in), offset, duration))
		r.tracks.mu.Unlock()
	}
	return os.WriteFile(out, []byte("track"), 0o600)
}
func (fakeRenderer) Mix(_ context.Context, _, _, _ string, duration float64, out string) error {
	return os.WriteFile(out, tinyMP4(duration), 0o600)
}

// tinyMP4 is just enough of an MP4 to carry a length: ftyp, then a moov
// holding a version 0 mvhd with a millisecond timescale.
func tinyMP4(seconds float64) []byte {
	box := func(kind string, body []byte) []byte {
		return append(append(binary.BigEndian.AppendUint32(nil, uint32(8+len(body))), kind...), body...)
	}
	mvhd := binary.BigEndian.AppendUint32(make([]byte, 12), 1000)
	mvhd = binary.BigEndian.AppendUint32(mvhd, uint32(seconds*1000))
	return append(box("ftyp", []byte("isom\x00\x00\x02\x00")), box("moov", box("mvhd", append(mvhd, make([]byte, 80)...)))...)
}
func (fakeRenderer) Poster(_ context.Context, _ string, _ float64, out string) error {
	return os.WriteFile(out, []byte("jpg"), 0o600)
}
func (fakeRenderer) Thumbnails(_ context.Context, dir, _ string, ns []int, small bool, outDir string) ([]render.ThumbnailShot, render.Meta, []string, error) {
	return drawThumbnails(dir, ns, small, outDir)
}

// drawThumbnails writes a JPEG stand-in per variant, each showing the
// words dir's thumbnails.json gives it, in the corner nowhere.
func drawThumbnails(dir string, ns []int, small bool, outDir string) ([]render.ThumbnailShot, render.Meta, []string, error) {
	raw, _ := os.ReadFile(filepath.Join(dir, "thumbnails.json")) //nolint:gosec // test dir
	var spec storydomain.Thumbnails
	_ = json.Unmarshal(raw, &spec)
	if err := os.MkdirAll(outDir, 0o750); err != nil {
		return nil, render.Meta{}, nil, err
	}
	var shots []render.ThumbnailShot
	for _, n := range ns {
		shot := render.ThumbnailShot{N: n, Path: filepath.Join(outDir, fmt.Sprintf("%d.jpg", n)), Bytes: 3}
		for _, v := range spec.Variants {
			if v.N == n {
				shot.Text = v.Text
			}
		}
		if err := os.WriteFile(shot.Path, []byte(fmt.Sprintf("thumb %d: %s", n, shot.Text)), 0o600); err != nil {
			return nil, render.Meta{}, nil, err
		}
		if small {
			shot.Small = filepath.Join(outDir, fmt.Sprintf("%d.small.jpg", n))
			_ = os.WriteFile(shot.Small, []byte("small"), 0o600)
		}
		shots = append(shots, shot)
	}
	return shots, render.Meta{Width: 1280, Height: 720, FPS: 1, Duration: 1}, nil, nil
}

type fakePublisher struct {
	kind pipelinedomain.Kind
	// thumbnails, when set, records the thumbnail each video went out
	// with, as the file's content.
	thumbnails *[]string
}

func (p fakePublisher) Kind() pipelinedomain.Kind                      { return p.kind }
func (p fakePublisher) Ready(context.Context, uuid.UUID) (bool, error) { return true, nil }
func (p fakePublisher) Publish(ctx context.Context, req production.PublishRequest) (storydomain.Publication, error) {
	name := storydomain.ArtifactFinal
	switch p.kind {
	case pipelinedomain.KindArticle:
		name = storydomain.ArtifactArticle
	case pipelinedomain.KindChange:
		name = storydomain.ArtifactChange
	}
	rc, _, err := req.Open(ctx, name)
	if err != nil {
		return storydomain.Publication{}, err
	}
	_, _ = io.ReadAll(rc)
	_ = rc.Close()
	if p.thumbnails != nil {
		rc, _, err := req.Open(ctx, req.Thumbnail)
		if err != nil {
			return storydomain.Publication{}, err
		}
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		*p.thumbnails = append(*p.thumbnails, string(b))
	}
	return storydomain.Publication{URL: "https://example.com/" + string(p.kind), ExternalID: "ext-" + string(p.kind)}, nil
}

type fixture struct {
	voices    *voicesvc.Service
	seo       *seosvc.Service
	svc       *production.Service
	jobs      *jobsvc.Service
	pipelines *pipelinesvc.Service
	agent     *fakeAgent
	ws        uuid.UUID
	// host returns another production service on the same database and
	// blobs with its own work root, like a second worker host.
	host func() *production.Service
	// hostWith is host with some of its dependencies swapped.
	hostWith func(adjust func(*production.Deps)) *production.Service
	// hostConfigured is hostWith with its config adjusted too.
	hostConfigured func(config func(*production.Config), adjust func(*production.Deps)) *production.Service
	blobs          blob.Store
	tx             *db.SQLiteTxManager
	// defaults are the workspace's production defaults; the fixture's
	// workspace turns self-review off, so drafts get none unless a test
	// asks for it.
	defaults  *defaultssvc.Service
	templates *templatesvc.Service
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	_, tx := dbtest.Open(t)
	w, _ := workspacedomain.New(id.New(), "acme", time.UTC, time.Now())
	workspaces := workspacerepo.NewSQLite(tx)
	if err := workspaces.Create(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	blobs, _ := blob.NewFS(t.TempDir())
	jobs := jobsvc.NewService(jobrepo.NewSQLite(tx), tx)
	knowledge := knowledgesvc.NewService(knowledgerepo.NewSQLite(tx), blobs, jobs, extract.New(), tx)
	pipelines := pipelinesvc.NewService(pipelinerepo.NewSQLite(tx), workspaces, jobs, tx).WithDocuments(knowledge)
	agent := &fakeAgent{titles: []string{"Kaygı ile endişe arasındaki fark"}}
	seo := seosvc.NewService(seorepo.NewSQLite(tx), settingsrepo.NewSQLite(tx), jobs, agent, t.TempDir())
	templates := templatesvc.NewService(templaterepo.NewSQLite(tx), jobs, agent, t.TempDir())
	voices := voicesvc.NewService(settingsrepo.NewSQLite(tx), jobs, nil, blobs)
	pipelines.WithTemplates(templates).WithVoices(voices)
	defaults := defaultssvc.NewService(settingsrepo.NewSQLite(tx), nil, defaultssvc.Config{})
	if _, err := defaults.Put(context.Background(), w.ID(), defaultssvc.Workspace{Production: pipelinedomain.Production{SelfReview: pipelinedomain.SelfReviewOff}}, id.New()); err != nil {
		t.Fatal(err)
	}
	hostConfigured := func(config func(*production.Config), adjust func(*production.Deps)) *production.Service {
		deps := production.Deps{
			Stories: storyrepo.NewSQLite(tx), Pipelines: pipelines, Knowledge: knowledge, Jobs: jobs, Tx: tx,
			Blobs: blobs, Agent: agent, Renderer: fakeRenderer{}, SEO: seo, Templates: templates, Voices: voices,
			Defaults: defaults,
		}
		if adjust != nil {
			adjust(&deps)
		}
		cfg := production.Config{WorkRoot: t.TempDir(), EkinBin: "/usr/local/bin/ekin", Shorts: storydomain.DefaultShortsLimits()}
		if config != nil {
			config(&cfg)
		}
		svc := production.NewService(cfg, deps)
		svc.AddPublisher(fakePublisher{kind: pipelinedomain.KindVideo}).AddPublisher(fakePublisher{kind: pipelinedomain.KindArticle})
		return svc
	}
	hostWith := func(adjust func(*production.Deps)) *production.Service { return hostConfigured(nil, adjust) }
	host := func() *production.Service { return hostWith(nil) }
	svc := host()
	// As transport/job/production.Watch does in the app.
	for _, kind := range []string{production.KindDraft, production.KindRender, production.KindPublish} {
		jobs.OnEnded(kind, func(ctx context.Context, j *jobdomain.Job) error {
			var p production.DeliverablePayload
			_ = json.Unmarshal(j.Payload(), &p)
			return svc.Abandoned(ctx, j.Kind(), j.ID(), p, j.LastError())
		})
	}
	return fixture{voices: voices, seo: seo, svc: svc, jobs: jobs, pipelines: pipelines, agent: agent, ws: w.ID(), host: host,
		blobs: blobs, hostWith: hostWith, hostConfigured: hostConfigured, tx: tx, defaults: defaults, templates: templates}
}

// drain runs queued jobs until none are left, like a worker would.
func (f fixture) drain(t *testing.T) {
	t.Helper()
	f.drainOn(t, f.svc)
}

// drainOn runs queued jobs on the given host.
func (f fixture) drainOn(t *testing.T, svc *production.Service) {
	t.Helper()
	ctx := context.Background()
	kinds := []string{pipelinesvc.KindRun, production.KindAdHoc, production.KindMoments, production.KindDraft, production.KindRender,
		production.KindPublish, production.KindHarvest, production.KindChange}
	for range 50 {
		j, err := f.jobs.Claim(ctx, jobdomain.Queues, kinds, "test", time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		if j == nil {
			return
		}
		ctx := jobdomain.WithTrace(ctx, j.TraceID()) // as the runner does
		var runErr error
		switch j.Kind() {
		case pipelinesvc.KindRun:
			var p pipelinesvc.RunPayload
			_ = json.Unmarshal(j.Payload(), &p)
			runErr = svc.PlanRun(ctx, p)
		case production.KindAdHoc:
			var p production.AdHocPayload
			_ = json.Unmarshal(j.Payload(), &p)
			runErr = svc.PlanAdHoc(ctx, p)
		case production.KindMoments:
			var p production.MomentsPayload
			_ = json.Unmarshal(j.Payload(), &p)
			runErr = svc.FindMoments(ctx, p)
		case production.KindHarvest:
			var p production.HarvestPayload
			_ = json.Unmarshal(j.Payload(), &p)
			runErr = svc.Harvest(ctx, p)
		default:
			var p production.DeliverablePayload
			_ = json.Unmarshal(j.Payload(), &p)
			switch j.Kind() {
			case production.KindDraft, production.KindChange:
				runErr = svc.Draft(ctx, p)
			case production.KindRender:
				runErr = svc.Render(ctx, p)
			case production.KindPublish:
				runErr = svc.PublishJob(ctx, j.ID(), p)
			}
		}
		if runErr != nil {
			t.Fatalf("%s: %v", j.Kind(), runErr)
		}
		_ = f.jobs.Complete(ctx, j.ID(), "test", nil)
	}
	t.Fatal("jobs never drained")
}

func (f fixture) story(t *testing.T) *storydomain.Story {
	t.Helper()
	list, _, err := f.svc.List(context.Background(), f.ws, production.Filter{})
	if err != nil || len(list) != 1 {
		t.Fatalf("stories = %d, %v", len(list), err)
	}
	return list[0]
}

func TestVideoWithDerivedArticleAndTranslation(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	article, _ := pipelinedomain.NewArticleSpec(900, []pipelinedomain.Language{pipelinedomain.English})
	outputs, _ := pipelinedomain.NewOutputs(&video, &article, pipelinedomain.KindVideo)
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine eğitici içerik.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "Shorts", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
		t.Fatal(err)
	}
	f.drain(t)

	st := f.story(t)
	lead := st.Lead()
	if st.Idea().Title != "Kaygı ile endişe arasındaki fark" || lead.Status() != storydomain.StatusReview || lead.Revision() != 1 {
		t.Fatalf("after run: %q %s r%d", st.Idea().Title, lead.Status(), lead.Revision())
	}
	revs, _ := f.svc.Revisions(ctx, f.ws, st.ID(), lead.ID())
	for _, name := range []string{storydomain.ArtifactWorkdir, storydomain.ArtifactPreview, storydomain.ArtifactPoster, storydomain.ArtifactMetadata} {
		if revs[0].Artifacts[name] == "" {
			t.Fatalf("revision 1 lacks %s: %v", name, revs[0].Artifacts)
		}
	}
	// The narration's words and voice, and the rendered preview's length.
	ema := storydomain.Narrator{Engine: "ema", Voice: "ema"}
	if want := (storydomain.Measures{Duration: 21 * time.Second, Words: 2, Narrator: ema}); revs[0].Measures != want || lead.Measures() != want {
		t.Fatalf("measures = %+v / %+v, want %+v", revs[0].Measures, lead.Measures(), want)
	}
	brief := f.agent.prompts[1]
	if !strings.Contains(strings.Join(brief.Allowed, ","), "Bash(ekin tool:*)") || !strings.Contains(strings.Join(brief.Env, " "), "EKIN_TOOL_SPEC") ||
		!strings.Contains(strings.Join(brief.Env, " "), ".bin") {
		t.Fatalf("agent request = %+v", brief)
	}
	// A Turkish short is scripted for a brisk pace and the Shorts layout.
	instructions, _ := os.ReadFile(filepath.Join(brief.Dir, "INSTRUCTIONS.md"))
	for _, want := range []string{"about\n   2.0 words per second", "**Layout:**", "**Rhythm:**", "`WRITING.md`", "read-aloud pass"} {
		if !strings.Contains(string(instructions), want) {
			t.Fatalf("video instructions lack %q:\n%s", want, instructions)
		}
	}
	// It is written in Turkish from the start, following the writing guide.
	if guide, err := os.ReadFile(filepath.Join(brief.Dir, "WRITING.md")); err != nil || !strings.Contains(string(guide), "Çeviri kokan kalıplar") {
		t.Fatalf("WRITING.md = %.80s %v", guide, err)
	}

	// Changes resume the agent session with every note of the round.
	at, later := 4.0, 31.5
	fb, _ := storydomain.NewFeedback([]storydomain.Note{
		{Text: "Grafik yanlış", Scope: storydomain.ScopeVisuals, AtSeconds: &later},
		{Text: "Kancayı hızlandır", Scope: storydomain.ScopeScript, AtSeconds: &at},
		{Text: "Daha sakin bir ton"},
	}, id.New(), time.Now())
	if _, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), lead.ID(), fb); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	last := f.agent.prompts[len(f.agent.prompts)-1]
	if last.Resume == "" || !strings.Contains(last.Prompt, "3 changes; address every one") {
		t.Fatalf("revision prompt = %+v", last)
	}
	// Untimed first, then by time, each with what it is about.
	for i, want := range []string{
		"1. The whole draft:\n   > Daha sakin bir ton",
		"2. The script, at about 4.0 s:\n   > Kancayı hızlandır",
		"3. The visuals, at about 31.5 s:\n   > Grafik yanlış",
	} {
		if !strings.Contains(last.Prompt, want) {
			t.Fatalf("note %d missing from the revision prompt:\n%s", i+1, last.Prompt)
		}
	}
	st = f.story(t)
	if st.Lead().Revision() != 2 || st.Lead().Status() != storydomain.StatusReview {
		t.Fatalf("after changes: r%d %s", st.Lead().Revision(), st.Lead().Status())
	}

	// Approval: final render, publish, then the derived article.
	if _, err := f.svc.Approve(ctx, f.ws, st.ID(), st.Lead().ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	st = f.story(t)
	lead = st.Lead()
	articleD := st.Deliverables()[1]
	if lead.Status() != storydomain.StatusPublished || lead.Publication().URL != "https://example.com/video" {
		t.Fatalf("lead = %s %+v", lead.Status(), lead.Publication())
	}
	if articleD.Status() != storydomain.StatusReview || articleD.Kind() != pipelinedomain.KindArticle {
		t.Fatalf("derived = %s: %s", articleD.Status(), articleD.Failure())
	}
	if m := articleD.Measures(); m != (storydomain.Measures{Words: 903}) {
		t.Fatalf("article measures = %+v, want 903 words", m)
	}
	brief = f.agent.prompts[len(f.agent.prompts)-1]
	instructions, _ = os.ReadFile(filepath.Join(brief.Dir, "INSTRUCTIONS.md"))
	if !strings.Contains(string(instructions), `<YouTube id="ext-video" />`) {
		t.Fatalf("derived article does not embed the published video:\n%s", instructions)
	}

	if _, err := f.svc.Approve(ctx, f.ws, st.ID(), articleD.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	st = f.story(t)
	ds := st.Deliverables()
	if len(ds) != 3 || ds[1].Status() != storydomain.StatusPublished || ds[2].Role() != storydomain.RoleTranslation || ds[2].Status() != storydomain.StatusReview {
		t.Fatalf("after article approval: %d deliverables, %s / %s", len(ds), ds[1].Status(), ds[len(ds)-1].Status())
	}
	if _, err := os.Stat(filepath.Join(f.agent.prompts[len(f.agent.prompts)-1].Dir, "source.md")); err != nil {
		t.Fatal("translation did not get the source article")
	}
	// English has no writing guide.
	if _, err := os.Stat(filepath.Join(f.agent.prompts[len(f.agent.prompts)-1].Dir, "WRITING.md")); err == nil {
		t.Fatal("the English translation got the Turkish writing guide")
	}
}

func TestDuplicateIdeasAreDropped(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish, Outputs: outputs}
	if _, err := f.svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	st := f.story(t)
	if st.Origin() != storydomain.OriginAdHoc || st.Brief().Instructions != "Kaygı ve endişe farkı" {
		t.Fatalf("ad-hoc story = %+v", st.Snapshot())
	}

	// The agent proposes the same idea again: no second story, and the
	// planning job fails permanently with a clear reason.
	if _, err := f.svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
		t.Fatal(err)
	}
	j, _ := f.jobs.Claim(ctx, []jobdomain.Queue{jobdomain.QueueControl}, []string{production.KindAdHoc}, "t", time.Minute)
	var p production.AdHocPayload
	_ = json.Unmarshal(j.Payload(), &p)
	err := f.svc.PlanAdHoc(ctx, p)
	if err == nil || !strings.Contains(err.Error(), "repeated") {
		t.Fatalf("duplicate plan err = %v", err)
	}
	ideaPrompt := f.agent.prompts[len(f.agent.prompts)-1].Prompt
	if !strings.Contains(ideaPrompt, "Kaygı ile endişe arasındaki fark") {
		t.Fatal("the ideator was not told what is already covered")
	}
}

func TestParseArticle(t *testing.T) {
	body := strings.Repeat("kelime ", 150)
	good := "---\ntitle: Başlık\ndescription: \"" + strings.Repeat("a", 120) + "\"\nslug: baslik-iki\ntags: [a]\n---\n\n" + body
	a, err := production.ParseArticle([]byte(good))
	if err != nil || a.Words != 150 || a.Slug != "baslik-iki" {
		t.Fatalf("parse = %+v, %v", a, err)
	}
	for name, bad := range map[string]string{
		"no frontmatter": body,
		"bad slug":       strings.Replace(good, "baslik-iki", "Başlık İki", 1),
		"short desc":     strings.Replace(good, strings.Repeat("a", 120), "kısa", 1),
		"h1 body":        strings.Replace(good, "\n\n"+body, "\n\n# H1\n"+body, 1),
	} {
		if _, err := production.ParseArticle([]byte(bad)); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestSEOSourceTargetsBestOpportunity(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	n, err := f.seo.Import(ctx, f.ws, []seosvc.Item{
		{Keyword: "ruminasyon nedir", Language: "tr", Volume: 2400, Difficulty: 18, Intent: "informational"},
		{Keyword: "kaygı testi", Language: "tr", Volume: 900, Difficulty: 70},
		{Keyword: "Ruminasyon  NEDİR", Language: "tr"},
	}, "manual")
	if err != nil || n != 2 {
		t.Fatalf("import = %d %v", n, err)
	}
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	source, _ := pipelinedomain.NewSEOSource("Arama yapan yetişkinlere eğitici kısa videolar.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	st := f.story(t)
	if st.Brief().Keyword != "ruminasyon nedir" {
		t.Fatalf("keyword = %q", st.Brief().Keyword)
	}
	brief, _ := os.ReadFile(filepath.Join(f.agent.prompts[len(f.agent.prompts)-1].Dir, "BRIEF.md"))
	if !strings.Contains(string(brief), `Target search keyword:** "ruminasyon nedir"`) {
		t.Fatalf("brief lacks the keyword:\n%s", brief)
	}
	open, _ := f.seo.Next(ctx, f.ws, "tr", 5, nil)
	if len(open) != 1 || open[0].Keyword != "kaygı testi" {
		t.Fatalf("open after run = %+v", open)
	}
}

func TestTemplateReachesTheAgent(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	def := pipelinedomain.Definition{Name: "S", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source,
		TemplateID: templatedomain.BuiltinID("evidence-guide")}
	if _, err := f.pipelines.Create(ctx, f.ws, def); err == nil {
		t.Fatal("an article-only template was accepted for a video pipeline")
	}
	def.TemplateID = templatedomain.BuiltinID("cosmic-flat")
	p, err := f.pipelines.Create(ctx, f.ws, def)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	st := f.story(t)
	if st.Brief().Template == nil || st.Brief().Template.Name != "Cosmic flat explainer" {
		t.Fatalf("story template = %+v", st.Brief().Template)
	}
	dir := f.agent.prompts[len(f.agent.prompts)-1].Dir
	style, err := os.ReadFile(filepath.Join(dir, "STYLE.md"))
	if err != nil || !strings.Contains(string(style), "#0B1D3A") || !strings.Contains(string(style), "never use any channel's name") {
		t.Fatalf("STYLE.md = %s %v", style, err)
	}
	brief, _ := os.ReadFile(filepath.Join(dir, "BRIEF.md"))
	if !strings.Contains(string(brief), "Follow `STYLE.md`") {
		t.Fatal("brief does not point at STYLE.md")
	}
}

// Planning writes the server's drafting model (System › Credentials, then
// EKIN_CLAUDE_MODEL) and effort (EKIN_CLAUDE_EFFORT) into the brief
// where no layer sets one. A remote worker never sees the server's
// settings and drafts with only what the brief says, so without this it
// ignored the model the settings pages show.
func TestServerAgentResolvesAtPlanning(t *testing.T) {
	ctx := context.Background()
	box, _ := secretbox.New([]byte("test-secret-0123456789"))
	agent := func(model string, effort pipelinedomain.Effort) pipelinedomain.Agent {
		return pipelinedomain.Agent{Model: model, Effort: effort}
	}
	tests := []struct {
		name      string
		adHoc     bool
		env       string // EKIN_CLAUDE_MODEL
		saved     string // the model saved on System › Credentials
		effort    string // EKIN_CLAUDE_EFFORT
		workspace pipelinedomain.Agent
		own       pipelinedomain.Agent
		want      pipelinedomain.Agent
	}{
		{name: "the server's saved model and effort fill a pipeline's brief", saved: "opus", effort: "high",
			want: agent("opus", pipelinedomain.EffortHigh)},
		{name: "the server's saved model fills an ad-hoc brief", adHoc: true, saved: "opus", effort: "high",
			want: agent("opus", pipelinedomain.EffortHigh)},
		{name: "the environment's model when none is saved", env: "sonnet", want: agent("sonnet", "")},
		{name: "the saved model over the environment's", env: "sonnet", saved: "opus", want: agent("opus", "")},
		{name: "a workspace model wins over the server's", saved: "opus", effort: "high",
			workspace: agent("haiku", ""), want: agent("haiku", pipelinedomain.EffortHigh)},
		{name: "a pipeline's model and effort win over every other layer", saved: "opus", effort: "high",
			workspace: agent("haiku", pipelinedomain.EffortMedium), own: agent("sonnet", pipelinedomain.EffortLow),
			want: agent("sonnet", pipelinedomain.EffortLow)},
		{name: "an ad-hoc request's model wins over the server's", adHoc: true, saved: "opus",
			own: agent("sonnet", ""), want: agent("sonnet", "")},
		{name: "no server model leaves Claude Code's own", want: agent("", "")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			settings := settingssvc.NewService(settingsrepo.NewSQLite(f.tx), f.tx, settingsdomain.Profile{Name: "default"},
				slog.New(slog.DiscardHandler)).WithCredentials(settingsdomain.Credentials{ClaudeModel: tt.env}, box)
			if tt.saved != "" {
				if err := settings.UpdateCredentials(ctx, map[string]string{"claudeModel": tt.saved}, id.New()); err != nil {
					t.Fatal(err)
				}
			}
			defaults := defaultssvc.NewService(settingsrepo.NewSQLite(f.tx), settings, defaultssvc.Config{Profile: "default", Effort: tt.effort})
			w := defaultssvc.Workspace{Production: pipelinedomain.Production{SelfReview: pipelinedomain.SelfReviewOff, Agent: tt.workspace}}
			if _, err := defaults.Put(ctx, f.ws, w, id.New()); err != nil {
				t.Fatal(err)
			}
			server := f.hostWith(func(d *production.Deps) { d.Defaults = defaults })
			video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
			outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
			own := pipelinedomain.Production{Agent: tt.own}
			if tt.adHoc {
				req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish,
					Outputs: outputs, Production: own}
				if _, err := server.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
					t.Fatal(err)
				}
			} else {
				source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
				p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish,
					Outputs: outputs, Source: source, Production: own})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
					t.Fatal(err)
				}
			}
			f.drainOn(t, server)
			if got := f.story(t).Brief().Production.Agent; got != tt.want {
				t.Fatalf("brief agent = %+v, want %+v", got, tt.want)
			}
			// The draft asks for that model itself, so a runner without
			// the server's settings (a remote worker) uses it too.
			f.agent.mu.Lock()
			last := f.agent.prompts[len(f.agent.prompts)-1]
			f.agent.mu.Unlock()
			if last.Model != tt.want.Model || last.Effort != string(tt.want.Effort) {
				t.Fatalf("draft ran with model %q effort %q, want %+v", last.Model, last.Effort, tt.want)
			}
		})
	}
}

// A story keeps its pipeline's or request's template, none when it asks
// for none, and otherwise the workspace's default template, resolved
// when the story is planned.
func TestWorkspaceDefaultTemplateResolvesAtPlanning(t *testing.T) {
	ctx := context.Background()
	cosmic := templatedomain.BuiltinID("cosmic-flat")
	tests := []struct {
		name          string
		adHoc         bool
		choice        pipelinedomain.TemplateChoice
		noDefault     bool // the workspace sets no default template
		deleteDefault bool // the default is deleted before the run
		want          string
	}{
		{name: "a pipeline inherits the workspace's default", want: "Ev stili"},
		{name: "a pipeline's own template wins", choice: pipelinedomain.TemplateChoice{ID: cosmic}, want: "Cosmic flat explainer"},
		{name: "a pipeline's no template beats the workspace's default", choice: pipelinedomain.TemplateChoice{None: true}},
		{name: "an ad-hoc request inherits the workspace's default", adHoc: true, want: "Ev stili"},
		{name: "an ad-hoc request's own template wins", adHoc: true, choice: pipelinedomain.TemplateChoice{ID: cosmic},
			want: "Cosmic flat explainer"},
		{name: "an ad-hoc request's no template beats the workspace's default", adHoc: true,
			choice: pipelinedomain.TemplateChoice{None: true}},
		{name: "a deleted default leaves a pipeline's stories without one", deleteDefault: true},
		{name: "a deleted default leaves an ad-hoc request's stories without one", adHoc: true, deleteDefault: true},
		{name: "no default leaves a pipeline as before", noDefault: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			own, err := f.templates.Create(ctx, f.ws, templatedomain.Spec{Name: "Ev stili", Guide: "Sakin, sade.",
				Kinds: []pipelinedomain.Kind{pipelinedomain.KindVideo}})
			if err != nil {
				t.Fatal(err)
			}
			if !tt.noDefault {
				w, _ := f.defaults.Get(ctx, f.ws)
				w.TemplateID = own.ID
				if _, err := f.defaults.Put(ctx, f.ws, w, id.New()); err != nil {
					t.Fatal(err)
				}
			}
			if tt.deleteDefault {
				if err := f.templates.Delete(ctx, f.ws, own.ID); err != nil {
					t.Fatal(err)
				}
			}
			video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
			outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
			if tt.adHoc {
				req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish,
					Outputs: outputs, Template: tt.choice}
				if _, err := f.svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
					t.Fatal(err)
				}
			} else {
				source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
				p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish,
					Outputs: outputs, Source: source, TemplateID: tt.choice.ID, NoTemplate: tt.choice.None})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
					t.Fatal(err)
				}
			}
			f.drain(t)
			got := ""
			if tmpl := f.story(t).Brief().Template; tmpl != nil {
				got = tmpl.Name
			}
			if got != tt.want {
				t.Fatalf("story template = %q, want %q", got, tt.want)
			}
		})
	}
}

// An ad-hoc request cannot pick a template and no template at once.
func TestAdHocRejectsTemplateAndNoTemplate(t *testing.T) {
	f := newFixture(t)
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	req := production.AdHocRequest{Idea: "Kaygı", Count: 1, Language: pipelinedomain.Turkish, Outputs: outputs,
		Template: pipelinedomain.TemplateChoice{ID: templatedomain.BuiltinID("cosmic-flat"), None: true}}
	if _, err := f.svc.QueueAdHoc(context.Background(), f.ws, id.New(), req); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("err = %v, want ValidationFailed", err)
	}
}

func TestVoiceReachesTheTTSTool(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	v, _ := f.voices.Get(ctx, f.ws)
	v.Languages["tr"] = voicedomain.Config{Voice: "okur", Speed: 1, SentencePause: 0.3, ParagraphPause: 0.9, Seed: 42}
	v.Lexicon = map[string]map[string]string{"tr": {"acme": "ek mi"}}
	if _, err := f.voices.Save(ctx, f.ws, id.New(), v); err != nil {
		t.Fatal(err)
	}
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	def := pipelinedomain.Definition{Name: "S", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source,
		Voice: &voicedomain.Override{Voice: "af_heart"}}
	if _, err := f.pipelines.Create(ctx, f.ws, def); err == nil {
		t.Fatal("an English voice was accepted for a Turkish pipeline")
	}
	def.Voice = &voicedomain.Override{Speed: 1.15}
	p, err := f.pipelines.Create(ctx, f.ws, def)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	var spec struct {
		Speech struct {
			Voice          string            `json:"voice"`
			Speed          float64           `json:"speed"`
			Seed           int               `json:"seed"`
			ParagraphPause float64           `json:"paragraphPause"`
			Lexicon        map[string]string `json:"lexicon"`
		} `json:"speech"`
	}
	for _, e := range f.agent.prompts[len(f.agent.prompts)-1].Env {
		if raw, ok := strings.CutPrefix(e, "EKIN_TOOL_SPEC="); ok {
			_ = json.Unmarshal([]byte(raw), &spec)
		}
	}
	sp := spec.Speech
	if sp.Voice != "okur" || sp.Speed != 1.15 || sp.Seed != 42 || sp.ParagraphPause != 0.9 || sp.Lexicon["acme"] != "ek mi" {
		t.Fatalf("speech spec = %+v", sp)
	}
}

func articleFixture(t *testing.T) (fixture, *storydomain.Story) {
	t.Helper()
	ctx := context.Background()
	f := newFixture(t)
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	return f, f.story(t)
}

func TestEditArticleInPlace(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t)
	d := st.Lead()
	c, err := f.svc.Content(ctx, f.ws, st.ID(), d.ID())
	if err != nil || c.Revision != 1 || c.Article == nil || !strings.Contains(*c.Article, "title: \"Kaygı nedir\"") {
		t.Fatalf("content = %+v %v", c, err)
	}
	edited := strings.Replace(*c.Article, "Kaygı nedir", "Kaygı nedir ve ne değildir", 1) + "\nEditörün eklediği paragraf.\r\n"
	editor := id.New()

	bad := []production.Edit{
		{Revision: 1},
		{Revision: 1, Article: ptr("no frontmatter")},
		{Revision: 1, Narration: ptr("bir videoya ait")},
	}
	for i, e := range bad {
		if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), editor, e); !apperror.Is(err, apperror.ValidationFailed) {
			t.Errorf("bad edit %d: %v", i, err)
		}
	}
	if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), editor, production.Edit{Revision: 1, Article: &edited}); err != nil {
		t.Fatal(err)
	}
	st = f.story(t)
	if d = st.Lead(); d.Revision() != 2 || d.Status() != storydomain.StatusReview {
		t.Fatalf("after edit: r%d %s", d.Revision(), d.Status())
	}
	revs, _ := f.svc.Revisions(ctx, f.ws, st.ID(), d.ID())
	if revs[1].EditedBy != editor || revs[1].Artifacts[storydomain.ArtifactArticle] == "" {
		t.Fatalf("revision 2 = %+v", revs[1])
	}
	c, _ = f.svc.Content(ctx, f.ws, st.ID(), d.ID())
	if !strings.Contains(*c.Article, "ne değildir") || strings.Contains(*c.Article, "\r") || !strings.HasSuffix(*c.Article, "paragraf.\n") {
		t.Fatalf("saved article = %q", *c.Article)
	}
	if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), editor, production.Edit{Revision: 1, Article: &edited}); !apperror.Is(err, apperror.Conflict) {
		t.Fatalf("stale edit: %v", err)
	}
}

// A draft cut short by the worker stopping goes back to the runner as an
// error, which releases the job; the next claim drafts again instead of
// leaving the deliverable drafting with no job.
func TestInterruptedDraftRunsAgain(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	claim := func(kind string) *jobdomain.Job {
		j, err := f.jobs.Claim(ctx, jobdomain.Queues, []string{kind}, "test", time.Minute)
		if err != nil || j == nil {
			t.Fatalf("claim %s = %v, %v", kind, j, err)
		}
		return j
	}
	run := claim(pipelinesvc.KindRun)
	var rp pipelinesvc.RunPayload
	_ = json.Unmarshal(run.Payload(), &rp)
	if err := f.svc.PlanRun(ctx, rp); err != nil {
		t.Fatal(err)
	}
	_ = f.jobs.Complete(ctx, run.ID(), "test", nil)

	draft := claim(production.KindDraft)
	var dp production.DeliverablePayload
	_ = json.Unmarshal(draft.Payload(), &dp)
	jobCtx, stop := context.WithCancel(ctx)
	defer stop()
	f.agent.stop = stop
	if err := f.svc.Draft(jobCtx, dp); !errors.Is(err, context.Canceled) {
		t.Fatalf("interrupted draft returned %v, want the cancellation", err)
	}
	if d := f.story(t).Lead(); d.Status() != storydomain.StatusDrafting {
		t.Fatalf("after the interruption the %s is %s", d.Kind(), d.Status())
	}
	if err := f.jobs.Release(ctx, draft.ID(), "test"); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if d := f.story(t).Lead(); d.Status() != storydomain.StatusReview || d.Revision() != 1 {
		t.Fatalf("after the rerun: %s r%d", d.Status(), d.Revision())
	}
}

// Every step of a story joins the request that planned it, also those a
// reviewer queues later, outside any job.
func TestStepsJoinTheirRequest(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t)
	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Girişi kısalt", Scope: storydomain.ScopeAll}}, id.New(), time.Now())
	if _, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), st.Lead().ID(), fb); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	jobs, _, err := f.jobs.List(ctx, f.ws, jobsvc.Filter{})
	if err != nil || len(jobs) != 3 {
		t.Fatalf("jobs = %d, %v", len(jobs), err)
	}
	root := jobs[len(jobs)-1]
	if root.Kind() != pipelinesvc.KindRun || root.TraceID() != root.ID() {
		t.Fatalf("root = %s trace %s", root.Kind(), root.TraceID())
	}
	for _, j := range jobs {
		if j.TraceID() != root.ID() {
			t.Errorf("%s is in trace %s, want %s", j.Kind(), j.TraceID(), root.ID())
		}
	}
}

// selfReviewFixture runs an article pipeline with the given rounds and
// returns the story's lead after drafting.
func selfReviewFixture(t *testing.T, rounds int, setup func(*fakeAgent)) (fixture, *storydomain.Story) {
	t.Helper()
	ctx := context.Background()
	f := newFixture(t)
	setup(f.agent)
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	selfReview, err := pipelinedomain.ParseSelfReview(&rounds)
	if err != nil {
		t.Fatal(err)
	}
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{
		Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source,
		Production: pipelinedomain.Production{SelfReview: selfReview},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	return f, f.story(t)
}

func lastNotes(t *testing.T, f fixture, st *storydomain.Story) string {
	t.Helper()
	revs, err := f.svc.Revisions(context.Background(), f.ws, st.ID(), st.Lead().ID())
	if err != nil || len(revs) == 0 {
		t.Fatalf("revisions = %d, %v", len(revs), err)
	}
	return revs[len(revs)-1].Notes
}

const reviseOnce = `{"verdict":"revise","summary":"Giriş uzun.","issues":[` +
	`{"file":"article.md","passage":"Kaygı ile ilgili","problem":"The opening repeats itself.","fix":"Cut the second sentence."}]}`

// A fresh, read-only editor reviews the draft; the author fixes what it
// reports and the next round passes.
func TestSelfReviewSendsIssuesBackToTheAuthor(t *testing.T) {
	f, st := selfReviewFixture(t, 2, func(a *fakeAgent) { a.verdicts = []string{reviseOnce} })
	if d := st.Lead(); d.Status() != storydomain.StatusReview || d.Revision() != 1 {
		t.Fatalf("lead = %s r%d", d.Status(), d.Revision())
	}
	if len(f.agent.reviews) != 2 {
		t.Fatalf("editor ran %d times, want 2", len(f.agent.reviews))
	}
	for _, r := range f.agent.reviews {
		if r.Resume != "" || strings.Join(r.Tools, ",") != "Read,Glob,Grep" || !strings.Contains(r.Prompt, "WRITING.md") {
			t.Fatalf("editor request = resume %q tools %v", r.Resume, r.Tools)
		}
	}
	var fix *claude.Request
	for i := range f.agent.prompts {
		if strings.Contains(f.agent.prompts[i].Prompt, "self-review round 1") {
			fix = &f.agent.prompts[i]
		}
	}
	if fix == nil || fix.Resume == "" || !strings.Contains(fix.Prompt, "Cut the second sentence.") {
		t.Fatalf("fix turn = %+v", fix)
	}
	notes := lastNotes(t, f, st)
	for _, want := range []string{"Round 1: 1 to fix. Giriş uzun.", "article.md: The opening repeats itself.", "Round 2: passed."} {
		if !strings.Contains(notes, want) {
			t.Errorf("notes lack %q:\n%s", want, notes)
		}
	}
}

// The rounds are a limit: an editor that never passes gets one review
// per round, and the notes say the last fixes went unreviewed.
func TestSelfReviewStopsAtTheRoundLimit(t *testing.T) {
	f, st := selfReviewFixture(t, 1, func(a *fakeAgent) { a.verdicts = []string{reviseOnce, reviseOnce, reviseOnce} })
	if len(f.agent.reviews) != 1 {
		t.Fatalf("editor ran %d times, want 1", len(f.agent.reviews))
	}
	if notes := lastNotes(t, f, st); !strings.Contains(notes, "Round limit reached") {
		t.Fatalf("notes = %s", notes)
	}
	if st.Lead().Status() != storydomain.StatusReview {
		t.Fatalf("lead = %s", st.Lead().Status())
	}
}

func TestSelfReviewOffAndFailing(t *testing.T) {
	f, _ := selfReviewFixture(t, 0, func(*fakeAgent) {})
	if len(f.agent.reviews) != 0 {
		t.Fatalf("editor ran %d times with self-review off", len(f.agent.reviews))
	}
	// An editor that cannot run does not fail the draft.
	f, st := selfReviewFixture(t, 2, func(a *fakeAgent) { a.reviewErr = errors.New("rate limited") })
	if st.Lead().Status() != storydomain.StatusReview {
		t.Fatalf("lead = %s: %s", st.Lead().Status(), st.Lead().Failure())
	}
	if notes := lastNotes(t, f, st); !strings.Contains(notes, "Round 1 could not run: rate limited") {
		t.Fatalf("notes = %s", notes)
	}
}

// A host that drafted an earlier revision keeps its work dir; after a
// newer revision is made elsewhere it must restore it, not resume from
// its stale copy.
func TestStaleWorkDirIsRestored(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t) // revision 1 drafted on f.svc
	d := st.Lead()
	other := f.host()
	c, _ := other.Content(ctx, f.ws, st.ID(), d.ID())
	edited := *c.Article + "\nYalnızca diğer makinede yapılan değişiklik.\n"
	if _, err := other.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: 1, Article: &edited}); err != nil {
		t.Fatal(err)
	}
	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Girişi kısalt", Scope: storydomain.ScopeAll}}, id.New(), time.Now())
	if _, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), d.ID(), fb); err != nil {
		t.Fatal(err)
	}
	f.drain(t) // back on the first host
	if seen := f.agent.seen[len(f.agent.seen)-1]; !strings.Contains(seen, "diğer makinede") {
		t.Fatalf("the agent resumed from a stale work dir:\n%s", seen)
	}
	last := f.agent.prompts[len(f.agent.prompts)-1]
	if !strings.Contains(last.Prompt, "read the files you are about to change again") {
		t.Fatalf("revise prompt = %s", last.Prompt)
	}
}

func TestEditVideoInPlace(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, _ := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "V", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	st := f.story(t)
	d := st.Lead()
	c, err := f.svc.Content(ctx, f.ws, st.ID(), d.ID())
	if err != nil || c.Narration == nil || *c.Narration != "Kaygı nedir?" || c.Metadata == nil || c.Metadata.Title != "Kaygı nedir?" {
		t.Fatalf("content = %+v %v", c, err)
	}

	// Metadata only: stays in review and keeps the rendered preview.
	meta := &production.VideoMetadata{Title: "Kaygı nedir, ne değildir?", Description: "Yeni açıklama.", Tags: []string{"kaygı", " ", "endişe"}}
	if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: 1, Metadata: &production.VideoMetadata{Title: "<b>"}}); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("angle brackets accepted: %v", err)
	}
	if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: 1, Metadata: meta, Narration: ptr("Kaygı nedir?\r\n")}); err != nil {
		t.Fatal(err)
	}
	st = f.story(t)
	if d = st.Lead(); d.Revision() != 2 || d.Status() != storydomain.StatusReview {
		t.Fatalf("after metadata edit: r%d %s", d.Revision(), d.Status())
	}
	revs, _ := f.svc.Revisions(ctx, f.ws, st.ID(), d.ID())
	if revs[1].Artifacts[storydomain.ArtifactPreview] != revs[0].Artifacts[storydomain.ArtifactPreview] || revs[1].Artifacts[storydomain.ArtifactPreview] == "" {
		t.Fatalf("preview not kept: %v", revs[1].Artifacts)
	}
	if want := (storydomain.Measures{Duration: 21 * time.Second, Words: 2, Narrator: storydomain.Narrator{Engine: "ema", Voice: "ema"}}); revs[1].Measures != want {
		t.Fatalf("kept preview measures = %+v, want %+v", revs[1].Measures, want)
	}
	c, _ = f.svc.Content(ctx, f.ws, st.ID(), d.ID())
	if c.Metadata.Title != "Kaygı nedir, ne değildir?" || len(c.Metadata.Tags) != 2 {
		t.Fatalf("metadata = %+v", c.Metadata)
	}

	// Narration: back to the agent, which must keep the text and re-time.
	text := "Kaygı, gelecekteki bir tehdide karşı bedenin alarmıdır."
	if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: 2, Narration: &text}); err != nil {
		t.Fatal(err)
	}
	if d = f.story(t).Lead(); d.Status() != storydomain.StatusQueued || d.Revision() != 3 {
		t.Fatalf("after narration edit: r%d %s", d.Revision(), d.Status())
	}
	// Not rendered yet: the edited words, but no length; the voice stays.
	if m := d.Measures(); m != (storydomain.Measures{Words: 7, Narrator: storydomain.Narrator{Engine: "ema", Voice: "ema"}}) {
		t.Fatalf("after narration edit measures = %+v, want 7 words", m)
	}
	f.drain(t)
	last := f.agent.prompts[len(f.agent.prompts)-1]
	if last.Resume == "" || !strings.Contains(last.Prompt, "word for word") {
		t.Fatalf("retime prompt = %+v", last)
	}
	if seen := f.agent.seen[len(f.agent.seen)-1]; strings.TrimSpace(seen) != text {
		t.Fatalf("the agent found narration %q", seen)
	}
	if d = f.story(t).Lead(); d.Status() != storydomain.StatusReview || d.Revision() != 4 {
		t.Fatalf("after re-timing: r%d %s", d.Revision(), d.Status())
	}
}

func ptr[T any](v T) *T { return &v }

// crashingPublisher dies mid-publication while crashes lasts, like a
// worker killed during the upload; after that it publishes.
type crashingPublisher struct {
	fakePublisher
	crashes *int
}

func (p crashingPublisher) Publish(ctx context.Context, req production.PublishRequest) (storydomain.Publication, error) {
	if *p.crashes > 0 {
		*p.crashes--
		panic("worker killed")
	}
	return p.fakePublisher.Publish(ctx, req)
}

// A publication cut short leaves the deliverable publishing; the retry of
// the same job resumes it, and no other job may publish it meanwhile.
func TestCutShortPublicationResumesOnItsJob(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t)
	d := st.Lead()
	crashes := 1
	f.svc.AddPublisher(crashingPublisher{fakePublisher{kind: pipelinedomain.KindArticle}, &crashes})
	if _, err := f.svc.Approve(ctx, f.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	j, err := f.jobs.Claim(ctx, jobdomain.Queues, []string{production.KindPublish}, "test", time.Minute)
	if err != nil || j == nil {
		t.Fatalf("claim publish = %v, %v", j, err)
	}
	p := production.DeliverablePayload{StoryID: st.ID(), DeliverableID: d.ID()}
	func() {
		defer func() { _ = recover() }()
		_ = f.svc.PublishJob(ctx, j.ID(), p)
	}()
	if got := f.story(t).Lead(); got.Status() != storydomain.StatusPublishing {
		t.Fatalf("after the crash the article is %s", got.Status())
	}

	if err := f.svc.PublishJob(ctx, id.New(), p); !errors.Is(err, jobdomain.ErrPermanent) {
		t.Fatalf("another job publishing = %v, want a permanent refusal", err)
	}
	if err := f.svc.PublishJob(ctx, j.ID(), p); err != nil {
		t.Fatalf("retry of the same job = %v", err)
	}
	if got := f.story(t).Lead(); got.Status() != storydomain.StatusPublished || got.Publication() == nil {
		t.Fatalf("after the retry the article is %s", got.Status())
	}
}

// A draft whose job ends without finishing it (its worker vanished, it
// was cancelled, or it failed outright) fails the deliverable, which a
// person can then retry, instead of leaving it waiting for a job that is
// gone.
func TestDraftWhoseJobEndsCanBeRetried(t *testing.T) {
	tests := []struct {
		name  string
		begun bool // the worker marked the deliverable drafting
		end   func(f fixture, j *jobdomain.Job) error
	}{
		{name: "worker vanished mid-draft", begun: true, end: func(f fixture, _ *jobdomain.Job) error {
			later := time.Now().Add(time.Hour)
			f.jobs.WithClock(func() time.Time { return later })
			_, err := f.jobs.ExpireAbandoned(context.Background())
			return err
		}},
		{name: "cancelled before it began", end: func(f fixture, j *jobdomain.Job) error {
			_, err := f.jobs.Cancel(context.Background(), f.ws, j.ID())
			return err
		}},
		{name: "failed outright", begun: true, end: func(f fixture, j *jobdomain.Job) error {
			return f.jobs.Complete(context.Background(), j.ID(), "test", errors.New("disk full"))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			f := newFixture(t)
			article, _ := pipelinedomain.NewArticleSpec(900, nil)
			outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
			source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
			p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
			if err != nil {
				t.Fatal(err)
			}
			_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
			run, _ := f.jobs.Claim(ctx, jobdomain.Queues, []string{pipelinesvc.KindRun}, "test", time.Minute)
			var rp pipelinesvc.RunPayload
			_ = json.Unmarshal(run.Payload(), &rp)
			if err := f.svc.PlanRun(ctx, rp); err != nil {
				t.Fatal(err)
			}
			_ = f.jobs.Complete(ctx, run.ID(), "test", nil)

			draft, err := f.jobs.Claim(ctx, jobdomain.Queues, []string{production.KindDraft}, "test", time.Minute)
			if err != nil || draft == nil {
				t.Fatalf("claim draft = %v, %v", draft, err)
			}
			if tt.begun {
				var dp production.DeliverablePayload
				_ = json.Unmarshal(draft.Payload(), &dp)
				if _, _, err := f.svc.BeginDraft(ctx, dp); err != nil {
					t.Fatal(err)
				}
			}
			if err := tt.end(f, draft); err != nil {
				t.Fatal(err)
			}
			st := f.story(t)
			d := st.Lead()
			if d.Status() != storydomain.StatusFailed {
				t.Fatalf("after the job ended the article is %s", d.Status())
			}
			if _, err := f.svc.Retry(ctx, f.ws, st.ID(), d.ID()); err != nil {
				t.Fatal(err)
			}
			f.drain(t)
			if d := f.story(t).Lead(); d.Status() != storydomain.StatusReview || d.Revision() != 1 {
				t.Fatalf("after the retry: %s r%d", d.Status(), d.Revision())
			}
		})
	}
}

// interleavedBlobs runs before once, ahead of the first upload whose key
// contains match.
type interleavedBlobs struct {
	blob.Store
	match  string
	before func()
	once   sync.Once
}

func (b *interleavedBlobs) Put(ctx context.Context, key string, r io.Reader, size int64) error {
	if strings.Contains(key, b.match) {
		b.once.Do(b.before)
	}
	return b.Store.Put(ctx, key, r, size)
}

// Two reviewers edit the same revision at once: one is saved, the other
// refused, and the saved revision keeps its own files even though the
// refused edit uploaded after it was saved.
func TestConcurrentEditsKeepTheSavedOnesFiles(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t)
	d := st.Lead()
	c, err := f.svc.Content(ctx, f.ws, st.ID(), d.ID())
	if err != nil {
		t.Fatal(err)
	}
	mine := strings.Replace(*c.Article, "Kaygı nedir", "Kaygı nedir (benim)", 1)
	theirs := strings.Replace(*c.Article, "Kaygı nedir", "Kaygı nedir (onların)", 1)
	slow := f.hostWith(func(deps *production.Deps) {
		deps.Blobs = &interleavedBlobs{Store: f.blobs, match: "/r2/", before: func() {
			// The other reviewer saves while this edit is still uploading.
			if _, err := f.svc.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: 1, Article: &theirs}); err != nil {
				t.Errorf("their edit: %v", err)
			}
		}}
	})
	if _, err := slow.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: 1, Article: &mine}); !apperror.Is(err, apperror.Conflict) {
		t.Fatalf("the later save = %v, want a conflict", err)
	}
	got, err := f.svc.Content(ctx, f.ws, st.ID(), d.ID())
	if err != nil || got.Revision != 2 {
		t.Fatalf("content = r%d %v", got.Revision, err)
	}
	if !strings.Contains(*got.Article, "(onların)") {
		t.Fatalf("revision 2 holds the refused edit:\n%s", *got.Article)
	}
}

// A keyword another run takes while this run's agent writes ideas for it
// does not get a second story.
func TestKeywordTakenMeanwhileGetsNoSecondStory(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if _, err := f.seo.Import(ctx, f.ws, []seosvc.Item{{Keyword: "ruminasyon nedir", Language: "tr", Volume: 2400}}, "manual"); err != nil {
		t.Fatal(err)
	}
	open, _ := f.seo.Next(ctx, f.ws, "tr", 1, nil)
	other := id.New()
	f.agent.onIdeas = func() {
		if ok, err := f.seo.Claim(ctx, f.ws, open[0].ID, other); !ok || err != nil {
			t.Errorf("the other run's claim = %v, %v", ok, err)
		}
	}
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	source, _ := pipelinedomain.NewSEOSource("Arama yapan yetişkinlere eğitici kısa videolar.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	run, _ := f.jobs.Claim(ctx, jobdomain.Queues, []string{pipelinesvc.KindRun}, "test", time.Minute)
	var rp pipelinesvc.RunPayload
	_ = json.Unmarshal(run.Payload(), &rp)
	if err := f.svc.PlanRun(ctx, rp); !errors.Is(err, jobdomain.ErrPermanent) {
		t.Fatalf("plan = %v, want a permanent failure: nothing left to write", err)
	}
	if list, _, _ := f.svc.List(ctx, f.ws, production.Filter{}); len(list) != 0 {
		t.Fatalf("%d stories for a keyword another run took", len(list))
	}
	used, _, _ := f.seo.List(ctx, f.ws, seosvc.Filter{Statuses: []seodomain.Status{seodomain.StatusUsed}})
	if len(used) != 1 || used[0].StoryID != other {
		t.Fatalf("used = %+v", used)
	}
}

// failingEnqueuer refuses jobs of one kind, like a queue write failing.
type failingEnqueuer struct {
	production.Enqueuer
	kind string
}

func (e failingEnqueuer) Enqueue(ctx context.Context, spec jobdomain.Spec) (*jobdomain.Job, bool, error) {
	if spec.Kind == e.kind {
		return nil, false, errors.New("queue unavailable")
	}
	return e.Enqueuer.Enqueue(ctx, spec)
}

type brokenPublisher struct{ fakePublisher }

func (brokenPublisher) Publish(context.Context, production.PublishRequest) (storydomain.Publication, error) {
	return storydomain.Publication{}, errors.New("blog unreachable")
}

// A decision whose follow-up job cannot be queued is not saved either:
// the deliverable never sits ready with no publication queued.
func TestDecisionAndItsFollowUpAreOneTransaction(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(t *testing.T, f fixture, st *storydomain.Story) // from an article in review
		decide func(svc *production.Service, f fixture, st *storydomain.Story) error
		want   storydomain.Status
	}{
		{
			name: "approve",
			decide: func(svc *production.Service, f fixture, st *storydomain.Story) error {
				_, err := svc.Approve(context.Background(), f.ws, st.ID(), st.Lead().ID(), id.New())
				return err
			},
			want: storydomain.StatusReview,
		},
		{
			name: "retry a failed publication",
			setup: func(t *testing.T, f fixture, st *storydomain.Story) {
				broken := f.host()
				broken.AddPublisher(brokenPublisher{fakePublisher{kind: pipelinedomain.KindArticle}})
				if _, err := broken.Approve(context.Background(), f.ws, st.ID(), st.Lead().ID(), id.New()); err != nil {
					t.Fatal(err)
				}
				f.drainOn(t, broken)
			},
			decide: func(svc *production.Service, f fixture, st *storydomain.Story) error {
				_, err := svc.Retry(context.Background(), f.ws, st.ID(), st.Lead().ID())
				return err
			},
			want: storydomain.StatusFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, st := articleFixture(t)
			if tt.setup != nil {
				tt.setup(t, f, st)
			}
			flaky := f.hostWith(func(deps *production.Deps) {
				deps.Jobs = failingEnqueuer{Enqueuer: deps.Jobs, kind: production.KindPublish}
			})
			if err := tt.decide(flaky, f, st); err == nil {
				t.Fatal("the decision succeeded though its publication could not be queued")
			}
			if got := f.story(t).Lead(); got.Status() != tt.want {
				t.Fatalf("the article is %s, want it left %s", got.Status(), tt.want)
			}
		})
	}
}

// racingStories runs race once, right after the next Get.
type racingStories struct {
	storyrepo.Repository
	race func()
}

func (r *racingStories) Get(ctx context.Context, ws, id uuid.UUID) (*storydomain.Story, error) {
	st, err := r.Repository.Get(ctx, ws, id)
	if race := r.race; race != nil {
		r.race = nil
		race()
	}
	return st, err
}

// A worker starting a draft while the story is being deleted either
// finds it gone or stops the deletion: never drafts a deleted story.
func TestDeleteRacingADraftNeverOrphansIt(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	run, _ := f.jobs.Claim(ctx, jobdomain.Queues, []string{pipelinesvc.KindRun}, "test", time.Minute)
	var rp pipelinesvc.RunPayload
	_ = json.Unmarshal(run.Payload(), &rp)
	if err := f.svc.PlanRun(ctx, rp); err != nil {
		t.Fatal(err)
	}
	st := f.story(t)
	dp := production.DeliverablePayload{StoryID: st.ID(), DeliverableID: st.Lead().ID()}

	began := make(chan error, 1)
	var stories *racingStories
	deleter := f.hostWith(func(deps *production.Deps) {
		stories = &racingStories{Repository: deps.Stories}
		deps.Stories = stories
	})
	stories.race = func() {
		// The worker starts its draft as the story is being deleted; it
		// gets the time it needs unless the deletion holds it off.
		go func() {
			_, _, err := f.svc.BeginDraft(context.Background(), dp)
			began <- err
		}()
		select {
		case err := <-began:
			began <- err
		case <-time.After(300 * time.Millisecond):
		}
	}
	delErr := deleter.Delete(ctx, f.ws, st.ID())
	beginErr := <-began
	switch {
	case delErr == nil && beginErr == nil:
		t.Fatal("the story was deleted while its draft began")
	case delErr == nil && !errors.Is(beginErr, jobdomain.ErrPermanent):
		t.Fatalf("the draft of a deleted story = %v, want a permanent refusal", beginErr)
	case delErr != nil && !apperror.Is(delErr, apperror.Conflict):
		t.Fatalf("delete = %v", delErr)
	}
}

// A pipeline's or request's drafting model and effort reach every agent
// turn of a draft (the author, the editor and the author's fix), while
// idea planning keeps the workspace default.
func TestDraftingAgentReachesEveryTurn(t *testing.T) {
	ctx := context.Background()
	agent := pipelinedomain.Agent{Model: "claude-sonnet-5-5", Effort: pipelinedomain.EffortLow}
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	check := func(t *testing.T, f fixture) {
		t.Helper()
		drafting := 0
		for _, r := range f.agent.prompts {
			if strings.Contains(string(r.JSONSchema), `"ideas"`) {
				if r.Model != "" || r.Effort != "" {
					t.Errorf("idea planning ran with %q/%q", r.Model, r.Effort)
				}
				continue
			}
			drafting++
			if r.Model != agent.Model || r.Effort != string(agent.Effort) {
				t.Errorf("turn %.40q ran with %q/%q", r.Prompt, r.Model, r.Effort)
			}
		}
		if drafting < 3 {
			t.Fatalf("only %d drafting turns ran", drafting)
		}
	}

	t.Run("pipeline", func(t *testing.T) {
		f := newFixture(t)
		f.agent.verdicts = []string{reviseOnce}
		source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
		p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish,
			Outputs: outputs, Source: source, Production: pipelinedomain.Production{Agent: agent, SelfReview: 1}})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
		f.drain(t)
		if got := f.story(t).Brief().Production.Agent; got != agent {
			t.Fatalf("brief agent = %+v", got)
		}
		check(t, f)
	})

	t.Run("ad-hoc request", func(t *testing.T) {
		f := newFixture(t)
		f.agent.verdicts = []string{reviseOnce}
		req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish,
			Outputs: outputs, Production: pipelinedomain.Production{Agent: agent, SelfReview: 1}}
		if _, err := f.svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
			t.Fatal(err)
		}
		f.drain(t)
		check(t, f)
		req.Production.Agent.Effort = "turbo"
		if _, err := f.svc.QueueAdHoc(ctx, f.ws, id.New(), req); !apperror.Is(err, apperror.ValidationFailed) {
			t.Fatalf("unknown effort: err = %v", err)
		}
	})
}

// A story's preview and final qualities and frame rates set those of its
// review and final renders (the host profile's when unset); a preview at
// the final quality or better, and at the final frame rate, is approved
// as the final video without rendering it again.
func TestRenderQuality(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name                 string
		preview, final       pipelinedomain.Quality
		previewFPS, finalFPS pipelinedomain.FrameRate
		host                 *production.RenderSettings
		// editMetadata edits the metadata in review, which keeps the
		// rendered preview, before approving.
		editMetadata bool
		wantRenders  []float64 // preview, then final if one runs
		wantFPS      []int     // of the same renders; nil for 30 each
	}{
		{name: "defaults", wantRenders: []float64{0.5, 1}},
		{name: "720p preview", preview: pipelinedomain.Quality720p, wantRenders: []float64{2.0 / 3, 1}},
		{name: "1080p preview", preview: pipelinedomain.Quality1080p, wantRenders: []float64{1}},
		{name: "720p final", final: pipelinedomain.Quality720p, wantRenders: []float64{0.5, 2.0 / 3}},
		{name: "2160p final", final: pipelinedomain.Quality2160p, wantRenders: []float64{0.5, 2}},
		{name: "1080p preview, 2160p final", preview: pipelinedomain.Quality1080p, final: pipelinedomain.Quality2160p,
			wantRenders: []float64{1, 2}},
		{name: "preview at a 720p final", preview: pipelinedomain.Quality720p, final: pipelinedomain.Quality720p,
			wantRenders: []float64{2.0 / 3}},
		{name: "host previews at final quality", host: &production.RenderSettings{PreviewScale: 1, FinalScale: 1, PreviewFPS: 30, FinalFPS: 30},
			wantRenders: []float64{1}},
		{name: "host previews at 1080p, story finals at 1440p", final: pipelinedomain.Quality1440p,
			host: &production.RenderSettings{PreviewScale: 1, FinalScale: 1, PreviewFPS: 30, FinalFPS: 30}, wantRenders: []float64{1, 4.0 / 3}},
		{name: "15 fps preview", previewFPS: 15, wantRenders: []float64{0.5, 1}, wantFPS: []int{15, 30}},
		{name: "15 fps preview at final quality renders again", preview: pipelinedomain.Quality1080p, previewFPS: 15,
			wantRenders: []float64{1, 1}, wantFPS: []int{15, 30}},
		{name: "60 fps final", preview: pipelinedomain.Quality1080p, finalFPS: 60, wantRenders: []float64{1, 1}, wantFPS: []int{30, 60}},
		{name: "edited metadata keeps the preview at final quality", preview: pipelinedomain.Quality1080p, editMetadata: true,
			wantRenders: []float64{1}},
		{name: "host frame rates", host: &production.RenderSettings{PreviewScale: 0.5, FinalScale: 1, PreviewFPS: 24, FinalFPS: 60},
			wantRenders: []float64{0.5, 1}, wantFPS: []int{24, 60}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			log := &scaleLog{}
			config := func(c *production.Config) {
				if tt.host != nil {
					c.Render = func(context.Context) production.RenderSettings { return *tt.host }
				}
			}
			svc := f.hostConfigured(config, func(d *production.Deps) { d.Renderer = fakeRenderer{scales: log} })
			video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
			outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
			req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish,
				Outputs: outputs, Production: pipelinedomain.Production{PreviewQuality: tt.preview, FinalQuality: tt.final,
					PreviewFPS: tt.previewFPS, FinalFPS: tt.finalFPS}}
			if _, err := svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
				t.Fatal(err)
			}
			f.drainOn(t, svc)
			st := f.story(t)
			if st.Lead().Status() != storydomain.StatusReview {
				t.Fatalf("lead = %s: %s", st.Lead().Status(), st.Lead().Failure())
			}
			if tt.editMetadata {
				meta := &production.VideoMetadata{Title: "Kaygı nedir, ne değildir?", Description: "Yeni açıklama.", Tags: []string{"kaygı"}}
				e := production.Edit{Revision: st.Lead().Revision(), Metadata: meta}
				if _, err := svc.EditContent(ctx, f.ws, st.ID(), st.Lead().ID(), id.New(), e); err != nil {
					t.Fatal(err)
				}
				f.drainOn(t, svc)
				if st = f.story(t); st.Lead().Status() != storydomain.StatusReview || st.Lead().Revision() != 2 {
					t.Fatalf("after the edit lead = %s r%d", st.Lead().Status(), st.Lead().Revision())
				}
			}
			if _, err := svc.Approve(ctx, f.ws, st.ID(), st.Lead().ID(), id.New()); err != nil {
				t.Fatal(err)
			}
			f.drainOn(t, svc)
			if got := log.all(); !slices.Equal(got, tt.wantRenders) {
				t.Fatalf("rendered at %v, want %v", got, tt.wantRenders)
			}
			wantFPS := tt.wantFPS
			if wantFPS == nil {
				wantFPS = make([]int, len(tt.wantRenders))
				for i := range wantFPS {
					wantFPS[i] = 30
				}
			}
			if got := log.fps(); !slices.Equal(got, wantFPS) {
				t.Fatalf("rendered at %v fps, want %v", got, wantFPS)
			}
			// The draft fetches stock sharp enough for the final render.
			for _, req := range f.agent.prompts {
				if spec := toolSpec(req); spec.Width > 0 && spec.FinalScale != tt.wantRenders[len(tt.wantRenders)-1] {
					t.Fatalf("the draft's final scale = %v, want %v", spec.FinalScale, tt.wantRenders[len(tt.wantRenders)-1])
				}
			}
			st = f.story(t)
			if d := st.Lead(); d.Status() != storydomain.StatusReady && d.Status() != storydomain.StatusPublished {
				t.Fatalf("lead = %s: %s", d.Status(), d.Failure())
			}
			revs, err := svc.Revisions(ctx, f.ws, st.ID(), st.Lead().ID())
			if err != nil {
				t.Fatal(err)
			}
			last := revs[len(revs)-1].Artifacts
			if last[storydomain.ArtifactFinal] == "" {
				t.Fatalf("no final artifact: %v", last)
			}
			reused := last[storydomain.ArtifactFinal] == last[storydomain.ArtifactPreview]
			if reused != (len(tt.wantRenders) == 1) {
				t.Fatalf("final reused the preview = %v; artifacts %v", reused, last)
			}
		})
	}
}

// A story that reviews scripts first: the agent writes the script alone,
// changes and edits keep it a script, and approving it builds the video
// (resuming the session that wrote it), which is reviewed and finished
// as usual.
func TestScriptReviewThenVideo(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	log := &scaleLog{}
	svc := f.hostWith(func(d *production.Deps) { d.Renderer = fakeRenderer{scales: log} })
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	outputs, _ := pipelinedomain.NewOutputs(&video, nil, "")
	req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish, Outputs: outputs,
		Production: pipelinedomain.Production{ReviewAt: pipelinedomain.ReviewScript, SelfReview: 1}}
	if _, err := svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
		t.Fatal(err)
	}
	f.drainOn(t, svc)
	st := f.story(t)
	d := st.Lead()
	last := func() storydomain.Revision {
		t.Helper()
		revs, err := svc.Revisions(ctx, f.ws, st.ID(), d.ID())
		if err != nil || len(revs) == 0 {
			t.Fatalf("revisions = %d, %v", len(revs), err)
		}
		return revs[len(revs)-1]
	}
	if d.Status() != storydomain.StatusReview || !st.AtScript(d.ID()) || len(log.all()) != 0 {
		t.Fatalf("after the script: %s, at script %v, renders %v", d.Status(), st.AtScript(d.ID()), log.all())
	}
	if rev := last(); rev.Stage != storydomain.StageScript || rev.Artifacts[storydomain.ArtifactScript] == "" ||
		rev.Artifacts[storydomain.ArtifactNarrationText] == "" || rev.Artifacts[storydomain.ArtifactPreview] != "" {
		t.Fatalf("script revision = %+v", rev)
	}
	if n := len(f.agent.reviews); n != 1 || !strings.Contains(f.agent.reviews[0].Prompt, "This pass is the script") {
		t.Fatalf("editor ran %d times on the script", n)
	}

	// Changes revise the script in the same session; it is still a script.
	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Girişi kısalt", Scope: storydomain.ScopeScript}}, id.New(), time.Now())
	if _, err := svc.RequestChanges(ctx, f.ws, st.ID(), d.ID(), fb); err != nil {
		t.Fatal(err)
	}
	f.drainOn(t, svc)
	revise := f.agent.prompts[len(f.agent.prompts)-2] // before the editor's review
	if !strings.Contains(revise.Prompt, "still the script alone") || revise.Resume == "" {
		t.Fatalf("script revision turn = resume %q: %s", revise.Resume, revise.Prompt)
	}
	st = f.story(t)
	d = st.Lead()
	if d.Status() != storydomain.StatusReview || last().Stage != storydomain.StageScript {
		t.Fatalf("after changes: %s, stage %q", d.Status(), last().Stage)
	}

	// An edited narration stays in review: there is no audio to re-time.
	narration := strings.Repeat("Kaygı bir alarmdır. ", 12)
	st, err := svc.EditContent(ctx, f.ws, st.ID(), d.ID(), id.New(), production.Edit{Revision: d.Revision(), Narration: &narration})
	if err != nil {
		t.Fatal(err)
	}
	d = st.Lead()
	if d.Status() != storydomain.StatusReview || last().Stage != storydomain.StageScript {
		t.Fatalf("after an edit: %s, stage %q", d.Status(), last().Stage)
	}

	// Approving the script builds the video from it, in the same session.
	if _, err := svc.Approve(ctx, f.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drainOn(t, svc)
	var build *claude.Request
	for i := range f.agent.prompts {
		if strings.Contains(f.agent.prompts[i].Prompt, "approved your script") {
			build = &f.agent.prompts[i]
		}
	}
	if build == nil || build.Resume == "" {
		t.Fatalf("no build turn resuming the script's session: %+v", build)
	}
	instructions, _ := os.ReadFile(filepath.Join(build.Dir, "INSTRUCTIONS.md"))
	if !strings.Contains(string(instructions), "**approved**") || strings.Contains(string(instructions), "**the script only**") {
		t.Fatalf("build instructions:\n%s", instructions)
	}
	st = f.story(t)
	d = st.Lead()
	if d.Status() != storydomain.StatusReview || st.AtScript(d.ID()) || d.ScriptApprovedAt().IsZero() || !d.ApprovedAt().IsZero() {
		t.Fatalf("after the script's approval: %s", d.Status())
	}
	if rev := last(); rev.Stage != storydomain.StageFull || rev.Artifacts[storydomain.ArtifactPreview] == "" {
		t.Fatalf("video revision = %+v", rev)
	}

	// The video is approved and finished as usual.
	if _, err := svc.Approve(ctx, f.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drainOn(t, svc)
	if got := log.all(); len(got) != 2 {
		t.Fatalf("renders = %v, want a preview and a final", got)
	}
	if d := f.story(t).Lead(); d.Status() != storydomain.StatusReady && d.Status() != storydomain.StatusPublished {
		t.Fatalf("lead = %s: %s", d.Status(), d.Failure())
	}
}

// Reviewing scripts first needs a video output.
func TestScriptReviewNeedsAVideo(t *testing.T) {
	f := newFixture(t)
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	req := production.AdHocRequest{Idea: "Kaygı", Count: 1, Language: pipelinedomain.Turkish, Outputs: outputs,
		Production: pipelinedomain.Production{ReviewAt: pipelinedomain.ReviewScript}}
	if _, err := f.svc.QueueAdHoc(context.Background(), f.ws, id.New(), req); !apperror.Is(err, apperror.ValidationFailed) {
		t.Fatalf("err = %v", err)
	}
}

// A story's brief takes its pipeline's or request's production settings
// over the workspace's defaults, resolved when the story is planned.
func TestWorkspaceDefaultsResolveAtPlanning(t *testing.T) {
	ctx := context.Background()
	video, _ := pipelinedomain.NewVideoSpec(pipelinedomain.FormatShort, pipelinedomain.Vertical, 20*time.Second)
	withVideo, _ := pipelinedomain.NewOutputs(&video, nil, "")
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	articleOnly, _ := pipelinedomain.NewOutputs(nil, &article, "")
	workspace := pipelinedomain.Production{
		Agent:        pipelinedomain.Agent{Model: "opus", Effort: pipelinedomain.EffortHigh},
		FinalQuality: pipelinedomain.Quality1440p, ReviewAt: pipelinedomain.ReviewScript,
		Media:      librarydomain.Policy{Video: librarydomain.ModeMixed},
		Thumbnails: 2, SelfReview: 3,
	}
	with := func(p pipelinedomain.Production, change func(*pipelinedomain.Production)) pipelinedomain.Production {
		change(&p)
		return p
	}
	tests := []struct {
		name       string
		adHoc      bool
		defaults   pipelinedomain.Production
		outputs    pipelinedomain.Outputs
		own        pipelinedomain.Production
		want       pipelinedomain.Production
		wantRounds int
	}{
		{name: "the workspace fills a pipeline's unset fields", defaults: workspace, outputs: withVideo,
			want: workspace, wantRounds: 3},
		{name: "the workspace fills an ad-hoc request's unset fields", adHoc: true, defaults: workspace, outputs: withVideo,
			want: workspace, wantRounds: 3},
		{name: "a pipeline's explicit values win", defaults: workspace, outputs: withVideo,
			own: pipelinedomain.Production{Agent: pipelinedomain.Agent{Model: "sonnet"}, ReviewAt: pipelinedomain.ReviewVideo,
				Media: librarydomain.Policy{Video: librarydomain.ModeFresh}, SelfReview: 2},
			want: with(workspace, func(p *pipelinedomain.Production) {
				p.Agent.Model, p.ReviewAt, p.Media.Video, p.SelfReview = "sonnet", pipelinedomain.ReviewVideo, librarydomain.ModeFresh, 2
			}), wantRounds: 2},
		{name: "an ad-hoc request's explicit values win", adHoc: true, defaults: workspace, outputs: withVideo,
			own: pipelinedomain.Production{FinalQuality: pipelinedomain.Quality2160p, Thumbnails: pipelinedomain.ThumbnailsOff, SelfReview: 1},
			want: with(workspace, func(p *pipelinedomain.Production) {
				p.FinalQuality, p.Thumbnails, p.SelfReview = pipelinedomain.Quality2160p, pipelinedomain.ThumbnailsOff, 1
			}), wantRounds: 1},
		{name: "self-review off at the pipeline beats the workspace's three rounds", defaults: workspace, outputs: withVideo,
			own:  pipelinedomain.Production{SelfReview: pipelinedomain.SelfReviewOff},
			want: with(workspace, func(p *pipelinedomain.Production) { p.SelfReview = pipelinedomain.SelfReviewOff }), wantRounds: 0},
		{name: "a workspace's script review leaves an article-only pipeline reviewing as usual", defaults: workspace, outputs: articleOnly,
			want: with(workspace, func(p *pipelinedomain.Production) { p.ReviewAt = pipelinedomain.ReviewVideo }), wantRounds: 3},
		{name: "no workspace defaults leave a pipeline's brief as before", outputs: withVideo,
			own:  pipelinedomain.Production{Agent: pipelinedomain.Agent{Model: "sonnet"}, PreviewFPS: 15},
			want: pipelinedomain.Production{Agent: pipelinedomain.Agent{Model: "sonnet"}, PreviewFPS: 15}, wantRounds: 1},
		{name: "no workspace defaults leave an ad-hoc brief as before", adHoc: true, outputs: withVideo,
			want: pipelinedomain.Production{}, wantRounds: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			if _, err := f.defaults.Put(ctx, f.ws, defaultssvc.Workspace{Production: tt.defaults}, id.New()); err != nil {
				t.Fatal(err)
			}
			if tt.adHoc {
				req := production.AdHocRequest{Idea: "Kaygı ve endişe farkı", Count: 1, Language: pipelinedomain.Turkish,
					Outputs: tt.outputs, Production: tt.own}
				if _, err := f.svc.QueueAdHoc(ctx, f.ws, id.New(), req); err != nil {
					t.Fatal(err)
				}
			} else {
				source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
				p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish,
					Outputs: tt.outputs, Source: source, Production: tt.own})
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.pipelines.RunNow(ctx, f.ws, p.ID(), 1); err != nil {
					t.Fatal(err)
				}
			}
			f.drain(t)
			brief := f.story(t).Brief()
			if brief.Production != tt.want || brief.SelfReview != tt.wantRounds {
				t.Fatalf("brief production %+v, %d rounds\nwant %+v, %d rounds", brief.Production, brief.SelfReview, tt.want, tt.wantRounds)
			}
		})
	}
}

func TestSEOSourceLeavesKeywordsThatHaveAPageToARefresh(t *testing.T) {
	ctx := context.Background()
	lead := map[string]bool{"ruminasyon nedir": true}
	tests := []struct {
		name     string
		keywords []string
		lead     map[string]bool
		want     string // the keyword planned; "" when the run fails
		failure  string
	}{
		{"the keyword a page leads for is skipped", []string{"ruminasyon nedir", "kaygı testi"}, lead, "kaygı testi", ""},
		{"a page that only mentions it does not stop the article", []string{"kaygı testi"}, lead, "kaygı testi", ""},
		{"all keywords covered says so", []string{"ruminasyon nedir"}, lead, "", "already has a page on the site (1 skipped)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			items := make([]seosvc.Item, len(tt.keywords))
			for i, k := range tt.keywords {
				items[i] = seosvc.Item{Keyword: k, Language: "tr", Volume: 2400 - i, Difficulty: -1}
			}
			if _, err := f.seo.Import(ctx, f.ws, items, "manual"); err != nil {
				t.Fatal(err)
			}
			svc := f.hostWith(func(d *production.Deps) {
				d.Related = func(_ context.Context, _ uuid.UUID, kw string, _ int) ([]sitesvc.Related, error) {
					return []sitesvc.Related{{URL: "https://example.com/p", Title: kw, Targets: true, Leads: tt.lead[kw]}}, nil
				}
				d.Titles = func(context.Context, uuid.UUID, int) ([]string, error) {
					return []string{"Ruminasyon nedir? Belirtiler ve yöntemler"}, nil
				}
			}).AddPublisher(fakePublisher{kind: pipelinedomain.KindArticle})
			article, _ := pipelinedomain.NewArticleSpec(900, nil)
			outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
			source, _ := pipelinedomain.NewSEOSource("Yetişkinler için yazılar.")
			p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
			if err != nil {
				t.Fatal(err)
			}
			err = svc.PlanRun(ctx, pipelinesvc.RunPayload{WorkspaceID: f.ws, PipelineID: p.ID(), Trigger: "manual", Count: 1})
			if tt.failure != "" {
				if err == nil || !errors.Is(err, jobdomain.ErrPermanent) || !strings.Contains(err.Error(), tt.failure) {
					t.Fatalf("run = %v; want %q", err, tt.failure)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			list, _, _ := svc.List(ctx, f.ws, production.Filter{})
			if len(list) != 1 || list[0].Brief().Keyword != tt.want {
				t.Fatalf("planned %d stories, first keyword %q; want %q", len(list), func() string {
					if len(list) > 0 {
						return list[0].Brief().Keyword
					}
					return ""
				}(), tt.want)
			}
			// The ideator saw what the site already says.
			asked := f.agent.prompts[0].Prompt
			if !strings.Contains(asked, "Ruminasyon nedir? Belirtiler ve yöntemler") {
				t.Fatalf("ideas prompt lacks the site's titles:\n%s", asked)
			}
		})
	}
}

func TestSEOSourceSkipsKeywordsGoogleAlreadyShowsTheSiteFor(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		ranked  []production.Ranked
		want    string // the keyword planned; "" when the run fails
		failure string
	}{
		{"a page within reach is left to a refresh", []production.Ranked{{URL: "https://acme.com/a/", Impressions: 53, Position: 8.6}}, "", "already has a page on the site (1 skipped)"},
		{"a file counts: the site already ranks", []production.Ranked{{URL: "https://acme.com/x.pdf", Impressions: 89, Position: 3.7}}, "", "already has a page on the site (1 skipped)"},
		{"far down the results is not ranking", []production.Ranked{{URL: "https://acme.com/a/", Impressions: 53, Position: 45}}, "kaygı testi", ""},
		{"a handful of impressions is noise", []production.Ranked{{URL: "https://acme.com/a/", Impressions: 2, Position: 6}}, "kaygı testi", ""},
		{"nothing shown", nil, "kaygı testi", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			if _, err := f.seo.Import(ctx, f.ws, []seosvc.Item{{Keyword: "kaygı testi", Language: "tr", Volume: 900, Difficulty: -1}}, "manual"); err != nil {
				t.Fatal(err)
			}
			svc := f.hostWith(func(d *production.Deps) {
				d.Ranking = func(context.Context, uuid.UUID, string) ([]production.Ranked, error) { return tt.ranked, nil }
			}).AddPublisher(fakePublisher{kind: pipelinedomain.KindArticle})
			article, _ := pipelinedomain.NewArticleSpec(900, nil)
			outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
			source, _ := pipelinedomain.NewSEOSource("Yetişkinler için yazılar.")
			p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "SEO", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
			if err != nil {
				t.Fatal(err)
			}
			err = svc.PlanRun(ctx, pipelinesvc.RunPayload{WorkspaceID: f.ws, PipelineID: p.ID(), Trigger: "manual", Count: 1})
			if tt.failure != "" {
				if err == nil || !errors.Is(err, jobdomain.ErrPermanent) || !strings.Contains(err.Error(), tt.failure) {
					t.Fatalf("run = %v; want %q", err, tt.failure)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if list, _, _ := svc.List(ctx, f.ws, production.Filter{}); len(list) != 1 || list[0].Brief().Keyword != tt.want {
				t.Fatalf("planned %d stories; want one for %q", len(list), tt.want)
			}
		})
	}
}

// takesCovers says whether every workspace's blog takes a featured image.
type takesCovers bool

func (c takesCovers) TakesFeaturedImage(context.Context, uuid.UUID) bool { return bool(c) }

// articleDraft runs an article pipeline once on host and returns the
// article draft's agent request and the story's lead deliverable.
func articleDraft(t *testing.T, f fixture, host *production.Service) (claude.Request, *storydomain.Deliverable) {
	t.Helper()
	ctx := context.Background()
	article, _ := pipelinedomain.NewArticleSpec(900, nil)
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drainOn(t, host)
	var draft claude.Request
	for _, r := range f.agent.prompts {
		if len(r.JSONSchema) == 0 && strings.HasPrefix(r.Prompt, "Read INSTRUCTIONS.md") {
			draft = r
			break
		}
	}
	if draft.Dir == "" {
		t.Fatal("the agent was never asked to draft the article")
	}
	return draft, f.story(t).Lead()
}

func TestArticleDraftPicksAFeaturedImage(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	host := f.hostWith(func(d *production.Deps) { d.Covers = takesCovers(true) })
	draft, lead := articleDraft(t, f, host)
	if !slices.Contains(draft.Tools, "Bash") || !slices.Contains(draft.Allowed, "Bash(ekin tool:*)") {
		t.Fatalf("the article agent has tools %v, allowed %v; it needs the ekin tool commands", draft.Tools, draft.Allowed)
	}
	if spec := toolSpec(draft); !spec.Cover || spec.Width <= spec.Height {
		t.Fatalf("tool spec = %+v; want a cover wanted in a landscape frame", spec)
	}
	revs, err := f.svc.Revisions(ctx, f.ws, f.story(t).ID(), lead.ID())
	if err != nil || len(revs) != 1 {
		t.Fatalf("revisions = %d, %v", len(revs), err)
	}
	rev := revs[0]
	if name, ok := rev.CoverArtifact(); !ok || name != "cover.jpg" || rev.Artifacts[storydomain.ArtifactCoverMeta] == "" {
		t.Fatalf("revision artifacts = %v", rev.ArtifactNames())
	}
	rc, _, err := f.blobs.Open(ctx, rev.Artifacts["cover.jpg"])
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	if got, _ := io.ReadAll(rc); string(got) != "jpeg-bytes" {
		t.Fatalf("stored cover = %q", got)
	}
	meta, _, _ := f.blobs.Open(ctx, rev.Artifacts[storydomain.ArtifactCoverMeta])
	defer func() { _ = meta.Close() }()
	if raw, _ := io.ReadAll(meta); !strings.Contains(string(raw), "Pencereden bakan bir kadın") || !strings.Contains(string(raw), "Photo by Ana on Pexels") {
		t.Fatalf("cover.json = %s", raw)
	}
	instructions, _ := os.ReadFile(filepath.Join(draft.Dir, "INSTRUCTIONS.md"))
	if !strings.Contains(string(instructions), "## Featured image") || !strings.Contains(string(instructions), "ekin tool cover") {
		t.Fatalf("instructions do not ask for a featured image:\n%s", instructions)
	}
}

// A blog that takes no featured image leaves article drafts as they were:
// no shell for the agent, no image in the revision.
func TestArticleDraftWithoutFeaturedImage(t *testing.T) {
	f := newFixture(t)
	draft, lead := articleDraft(t, f, f.svc)
	if slices.Contains(draft.Tools, "Bash") || toolSpec(draft).Cover {
		t.Fatalf("tools %v, spec %+v", draft.Tools, toolSpec(draft))
	}
	revs, _ := f.svc.Revisions(context.Background(), f.ws, f.story(t).ID(), lead.ID())
	if _, ok := revs[0].CoverArtifact(); ok {
		t.Fatalf("revision has a cover: %v", revs[0].ArtifactNames())
	}
	instructions, _ := os.ReadFile(filepath.Join(draft.Dir, "INSTRUCTIONS.md"))
	if strings.Contains(string(instructions), "Featured image") {
		t.Fatal("instructions ask for a featured image")
	}
}

func TestTranslationKeepsTheArticlesFeaturedImage(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	host := f.hostWith(func(d *production.Deps) { d.Covers = takesCovers(true) })
	article, _ := pipelinedomain.NewArticleSpec(900, []pipelinedomain.Language{pipelinedomain.English})
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drainOn(t, host)
	st := f.story(t)
	if _, err := host.Approve(ctx, f.ws, st.ID(), st.Lead().ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drainOn(t, host)
	ds := f.story(t).Deliverables()
	if len(ds) != 2 || ds[1].Role() != storydomain.RoleTranslation || ds[1].Status() != storydomain.StatusReview {
		t.Fatalf("deliverables after approval = %d", len(ds))
	}
	revs, err := host.Revisions(ctx, f.ws, st.ID(), ds[1].ID())
	if err != nil || len(revs) != 1 {
		t.Fatalf("translation revisions = %d, %v", len(revs), err)
	}
	if name, ok := revs[0].CoverArtifact(); !ok || name != "cover.jpg" || revs[0].Artifacts[storydomain.ArtifactCoverMeta] == "" {
		t.Fatalf("translation artifacts = %v; it should be published with the article's image", revs[0].ArtifactNames())
	}
	var brief claude.Request
	for _, r := range f.agent.prompts {
		if len(r.JSONSchema) == 0 && strings.Contains(r.Dir, ds[1].ID().String()) {
			brief = r
		}
	}
	instructions, _ := os.ReadFile(filepath.Join(brief.Dir, "INSTRUCTIONS.md"))
	if !strings.Contains(string(instructions), "cover.json") {
		t.Fatalf("the translator is not asked to translate the alt text:\n%s", instructions)
	}
}

// A published article goes back to the agent on a reviewer's notes, its
// page stays live meanwhile, and approving the revision publishes over it.
func TestPublishedArticleCanBeRevised(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t)
	d := st.Lead()
	if _, err := f.svc.Approve(ctx, f.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	live := f.story(t).Lead()
	if live.Status() != storydomain.StatusPublished || live.Revision() != 1 {
		t.Fatalf("before the revision: %s r%d", live.Status(), live.Revision())
	}
	first := live.Publication().At

	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Girişi kısalt", Scope: storydomain.ScopeAll}}, id.New(), time.Now())
	st2, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), d.ID(), fb)
	if err != nil {
		t.Fatal(err)
	}
	if got := st2.Lead(); got.Status() != storydomain.StatusQueued || !got.Revising() {
		t.Fatalf("after asking for a revision: %s, revising %v", got.Status(), got.Revising())
	}
	f.drain(t)
	got := f.story(t).Lead()
	if got.Status() != storydomain.StatusReview || got.Revision() != 2 || !got.Revising() || got.Publication() == nil {
		t.Fatalf("revised draft: %s r%d revising %v", got.Status(), got.Revision(), got.Revising())
	}
	f.agent.mu.Lock()
	last := f.agent.prompts[len(f.agent.prompts)-1].Prompt
	f.agent.mu.Unlock()
	if !strings.Contains(last, "Girişi kısalt") || !strings.Contains(last, "already published") {
		t.Fatalf("the agent was not told to revise a live article:\n%s", last)
	}
	if _, err := f.svc.Approve(ctx, f.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	done := f.story(t).Lead()
	if done.Status() != storydomain.StatusPublished || done.Revising() || done.Revision() != 2 || !done.Publication().Since().Equal(first) {
		t.Fatalf("after the revision went out: %s r%d revising %v, %+v", done.Status(), done.Revision(), done.Revising(), done.Publication())
	}

	// Dropping a revision leaves the page as published.
	if _, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), d.ID(), fb); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if _, err := f.svc.Reject(ctx, f.ws, st.ID(), d.ID()); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if got := f.story(t).Lead(); got.Status() != storydomain.StatusPublished || got.Revision() != 3 {
		t.Fatalf("after dropping the revision: %s r%d", got.Status(), got.Revision())
	}
}

// Approving a revision of the lead article sends its published
// translations back to the agent to follow it.
func TestRevisedArticleBringsItsTranslationsAlong(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	article, _ := pipelinedomain.NewArticleSpec(900, []pipelinedomain.Language{pipelinedomain.English})
	outputs, _ := pipelinedomain.NewOutputs(nil, &article, "")
	source, _ := pipelinedomain.NewPromptSource("Kaygı üzerine.")
	p, err := f.pipelines.Create(ctx, f.ws, pipelinedomain.Definition{Name: "A", Language: pipelinedomain.Turkish, Outputs: outputs, Source: source})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.pipelines.RunNow(ctx, f.ws, p.ID(), 1)
	f.drain(t)
	st := f.story(t)
	lead := st.Lead().ID()
	approve := func(id_ uuid.UUID) {
		t.Helper()
		if _, err := f.svc.Approve(ctx, f.ws, st.ID(), id_, id.New()); err != nil {
			t.Fatal(err)
		}
		f.drain(t)
	}
	approve(lead)
	tr := f.story(t).Deliverables()[1]
	approve(tr.ID())
	for _, d := range f.story(t).Deliverables() {
		if d.Status() != storydomain.StatusPublished {
			t.Fatalf("%s is %s before the revision", d.Language(), d.Status())
		}
	}

	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Girişi kısalt", Scope: storydomain.ScopeAll}}, id.New(), time.Now())
	if _, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), lead, fb); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	if got, _ := f.story(t).Deliverable(tr.ID()); got.Status() != storydomain.StatusPublished {
		t.Fatalf("the translation moved before the revision was approved: %s", got.Status())
	}
	approve(lead)
	ds := f.story(t).Deliverables()
	if ds[0].Status() != storydomain.StatusPublished || ds[0].Revision() != 2 {
		t.Fatalf("lead = %s r%d", ds[0].Status(), ds[0].Revision())
	}
	if ds[1].Status() != storydomain.StatusReview || ds[1].Revision() != 2 || !ds[1].Revising() {
		t.Fatalf("translation = %s r%d revising %v, want a revision in review", ds[1].Status(), ds[1].Revision(), ds[1].Revising())
	}
	approve(tr.ID())
	if got, _ := f.story(t).Deliverable(tr.ID()); got.Status() != storydomain.StatusPublished || got.Revision() != 2 {
		t.Fatalf("translation after approving its revision = %s r%d", got.Status(), got.Revision())
	}
}

// A host that lost the agent's sessions (a redeploy replaced its
// container) still revises: the draft starts a new session over the
// previous version's files, with the reviewer's notes in the prompt.
func TestRevisionWithoutTheAgentsSessionStartsANewOne(t *testing.T) {
	ctx := context.Background()
	f, st := articleFixture(t)
	d := st.Lead()
	if _, err := f.svc.Approve(ctx, f.ws, st.ID(), d.ID(), id.New()); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	f.agent.lostSessions = true
	fb, _ := storydomain.NewFeedback([]storydomain.Note{{Text: "Girişi kısalt", Scope: storydomain.ScopeAll}}, id.New(), time.Now())
	if _, err := f.svc.RequestChanges(ctx, f.ws, st.ID(), d.ID(), fb); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	got := f.story(t).Lead()
	if got.Status() != storydomain.StatusReview || got.Revision() != 2 || got.Failure() != "" {
		t.Fatalf("after the session was lost: %s r%d %q", got.Status(), got.Revision(), got.Failure())
	}
	f.agent.mu.Lock()
	last := f.agent.prompts[len(f.agent.prompts)-1]
	f.agent.mu.Unlock()
	if last.Resume != "" || !strings.Contains(last.Prompt, "Girişi kısalt") || !strings.Contains(last.Prompt, "already published") {
		t.Fatalf("the fresh draft was not given the notes: resume %q, prompt:\n%s", last.Resume, last.Prompt)
	}
}
