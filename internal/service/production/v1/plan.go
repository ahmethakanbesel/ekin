package production

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/claude"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	jobdomain "github.com/ahmethakanbesel/ekin/internal/domain/job/v1"
	pipelinedomain "github.com/ahmethakanbesel/ekin/internal/domain/pipeline/v1"
	seodomain "github.com/ahmethakanbesel/ekin/internal/domain/seo/v1"
	storydomain "github.com/ahmethakanbesel/ekin/internal/domain/story/v1"
	voicedomain "github.com/ahmethakanbesel/ekin/internal/domain/voice/v1"
	storyrepo "github.com/ahmethakanbesel/ekin/internal/repository/story/v1"
	defaultssvc "github.com/ahmethakanbesel/ekin/internal/service/defaults/v1"
	knowledgesvc "github.com/ahmethakanbesel/ekin/internal/service/knowledge/v1"
	pipelinesvc "github.com/ahmethakanbesel/ekin/internal/service/pipeline/v1"
	sitesvc "github.com/ahmethakanbesel/ekin/internal/service/site/v1"
	visibilitysvc "github.com/ahmethakanbesel/ekin/internal/service/visibility/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

const (
	// windowTokens is how much source text one idea draws on.
	windowTokens = 6000
	// duplicateScore marks an idea as a repeat without asking a model.
	duplicateScore = 0.6
	// suspectScore asks the Dedupe port (Jev) for a verdict.
	suspectScore = 0.35
	// avoidTitles is how many recent titles the ideator sees.
	avoidTitles = 60
	// siteTitles is how many of the site's own page titles the ideator sees.
	siteTitles = 150
)

// AdHocPayload is the story.adhoc job payload: a structured request plus
// the free-text idea, produced without a pipeline.
type AdHocPayload struct {
	WorkspaceID uuid.UUID                       `json:"workspaceId"`
	ActorID     uuid.UUID                       `json:"actorId"`
	Idea        string                          `json:"idea"`
	Count       int                             `json:"count"`
	Language    string                          `json:"language"`
	Style       string                          `json:"style,omitempty"`
	Video       *pipelinedomain.VideoSnapshot   `json:"video,omitempty"`
	Article     *pipelinedomain.ArticleSnapshot `json:"article,omitempty"`
	Lead        string                          `json:"lead,omitempty"`
	Refs        []storydomain.Ref               `json:"refs,omitempty"`
	TemplateID  uuid.UUID                       `json:"templateId,omitempty"`
	NoTemplate  bool                            `json:"noTemplate,omitempty"`
	Voice       *voicedomain.Override           `json:"voice,omitempty"`
	// LegacySelfReview is the rounds a payload queued before
	// self-review joined Production carries; read only.
	LegacySelfReview int                       `json:"selfReview,omitempty"`
	Production       pipelinedomain.Production `json:"production,omitzero"`
}

// AdHocRequest is a parsed ad-hoc request.
type AdHocRequest struct {
	Idea     string
	Count    int
	Language pipelinedomain.Language
	Style    string
	Outputs  pipelinedomain.Outputs
	Refs     []storydomain.Ref
	// Template is the house style: a chosen template, none, or (zero)
	// the workspace's default.
	Template pipelinedomain.TemplateChoice
	// Voice overrides the narration voice; nil for none.
	Voice *voicedomain.Override
	// Production overrides how the stories are made (self-review rounds
	// among them); zero for the workspace defaults.
	Production pipelinedomain.Production
}

// MaxAdHocCount bounds one ad-hoc request.
const MaxAdHocCount = 10

// QueueAdHoc validates an ad-hoc request and queues its planning job.
func (s *Service) QueueAdHoc(ctx context.Context, workspaceID, actorID uuid.UUID, req AdHocRequest) (*jobdomain.Job, error) {
	if strings.TrimSpace(req.Idea) == "" {
		return nil, apperror.New(apperror.ValidationFailed, "describe the idea")
	}
	if len([]rune(req.Idea)) > 5000 {
		return nil, apperror.New(apperror.ValidationFailed, "the idea is too long")
	}
	if req.Outputs.Change() {
		return nil, apperror.New(apperror.ValidationFailed, "start a change to the site from the Site page")
	}
	if req.Count < 1 || req.Count > MaxAdHocCount {
		return nil, apperror.New(apperror.ValidationFailed, "count must be between 1 and 10")
	}
	if err := req.Production.CheckFor(req.Outputs); err != nil {
		return nil, err
	}
	p := AdHocPayload{
		WorkspaceID: workspaceID, ActorID: actorID, Idea: strings.TrimSpace(req.Idea), Count: req.Count,
		Language: string(req.Language), Style: strings.TrimSpace(req.Style), Lead: string(req.Outputs.Lead()), Refs: req.Refs,
		TemplateID: req.Template.ID, NoTemplate: req.Template.None, Voice: req.Voice, Production: req.Production,
	}
	if _, err := pipelinedomain.NewTemplateChoice(req.Template.ID, req.Template.None); err != nil {
		return nil, err
	}
	if req.Voice != nil && s.voices != nil {
		if err := s.voices.CheckOverride(ctx, string(req.Language), *req.Voice); err != nil {
			return nil, err
		}
	}
	if req.Template.ID != uuid.Nil && s.templates != nil {
		if _, err := s.templates.Style(ctx, workspaceID, req.Template.ID); err != nil {
			return nil, apperror.New(apperror.ValidationFailed, "the chosen template does not exist")
		}
	}
	if v, ok := req.Outputs.Video(); ok {
		snap := pipelinedomain.SnapshotVideo(v)
		p.Video = &snap
	}
	if a, ok := req.Outputs.Article(); ok {
		snap := pipelinedomain.SnapshotArticle(a)
		p.Article = &snap
	}
	payload, _ := json.Marshal(p)
	j, _, err := s.jobs.Enqueue(ctx, jobdomain.Spec{
		WorkspaceID: workspaceID, Queue: jobdomain.QueueControl, Kind: KindAdHoc, Payload: payload, MaxAttempts: 2,
	})
	return j, err
}

// PlanAdHoc runs a story.adhoc job.
func (s *Service) PlanAdHoc(ctx context.Context, p AdHocPayload) error {
	lang, err := pipelinedomain.ParseLanguage(p.Language)
	if err != nil {
		return jobdomain.Permanent(err)
	}
	outputs, err := outputsFromPayload(p)
	if err != nil {
		return jobdomain.Permanent(err)
	}
	instructions := "The person who requested this wrote:\n\n" + p.Idea
	var source string
	if len(p.Refs) > 0 {
		ex, err := s.knowledge.Excerpt(ctx, p.WorkspaceID, toKnowledgeRefs(p.Refs))
		if err != nil {
			return err
		}
		source = ex.Markdown
	}
	ideaPrompt := fmt.Sprintf("Propose %d distinct ideas that fulfil this request.", p.Count)
	if p.Count == 1 {
		ideaPrompt = "Turn this request into exactly one idea, keeping what the person asked for."
	}
	ideas, err := s.ideas(ctx, ideaRequest{
		WorkspaceID: p.WorkspaceID, Language: lang, Instructions: instructions + "\n\n" + ideaPrompt,
		Outputs: outputs, Windows: windowTexts(source), Count: p.Count,
	})
	if err != nil {
		return err
	}
	own := p.Production
	if own.SelfReview == 0 && p.LegacySelfReview > 0 {
		own.SelfReview = pipelinedomain.SelfReviewRounds(p.LegacySelfReview)
	}
	choice := pipelinedomain.TemplateChoice{ID: p.TemplateID, None: p.NoTemplate}
	prod, tmpl, err := s.resolve(ctx, p.WorkspaceID, own, choice, outputs)
	if err != nil {
		return err
	}
	plans := make([]storydomain.Plan, 0, len(ideas))
	for _, idea := range ideas {
		plans = append(plans, storydomain.Plan{
			WorkspaceID: p.WorkspaceID, Origin: storydomain.OriginAdHoc, Language: lang, Idea: idea.Idea,
			Brief: storydomain.Brief{Instructions: p.Idea, Style: p.Style, Refs: p.Refs, Template: tmpl, Voice: p.Voice,
				SelfReview: prod.SelfReview.Count(), Production: prod},
			Outputs: outputs, CreatedBy: p.ActorID,
		})
	}
	_, err = s.createStories(ctx, plans, "Ad-hoc request")
	return err
}

// resolve lays a pipeline's or request's settings over the workspace's
// defaults and the server's drafting model and effort, fitted to the
// outputs, and picks the template its stories keep: the chosen one,
// none, or the workspace's default. A template deleted since leaves the
// stories without one. The brief then names the model every draft runs
// with, on whichever worker, as the settings pages show it.
func (s *Service) resolve(ctx context.Context, workspaceID uuid.UUID, own pipelinedomain.Production,
	choice pipelinedomain.TemplateChoice, outputs pipelinedomain.Outputs) (pipelinedomain.Production, *storydomain.TemplateStyle, error) {
	var (
		base   defaultssvc.Workspace
		server pipelinedomain.Agent
	)
	if s.defaults != nil {
		var err error
		if base, err = s.defaults.Get(ctx, workspaceID); err != nil {
			return pipelinedomain.Production{}, nil, err
		}
		if server, err = s.defaults.ServerAgent(ctx); err != nil {
			return pipelinedomain.Production{}, nil, err
		}
	}
	tmpl, err := s.style(ctx, workspaceID, choice.Over(base.TemplateID))
	if err != nil {
		return pipelinedomain.Production{}, nil, err
	}
	prod := own.Over(base.Production).Over(pipelinedomain.Production{Agent: server})
	return prod.For(outputs), tmpl, nil
}

func outputsFromPayload(p AdHocPayload) (pipelinedomain.Outputs, error) {
	var (
		video   *pipelinedomain.VideoSpec
		article *pipelinedomain.ArticleSpec
	)
	if p.Video != nil {
		v, err := pipelinedomain.VideoFromSnapshot(*p.Video)
		if err != nil {
			return pipelinedomain.Outputs{}, err
		}
		video = &v
	}
	if p.Article != nil {
		a, err := pipelinedomain.ArticleFromSnapshot(*p.Article)
		if err != nil {
			return pipelinedomain.Outputs{}, err
		}
		article = &a
	}
	return pipelinedomain.NewOutputs(video, article, pipelinedomain.Kind(p.Lead))
}

// PlanRun runs a pipeline.run job: picks Count ideas from the pipeline's
// source, drops repeats of earlier stories, and starts production.
func (s *Service) PlanRun(ctx context.Context, run pipelinesvc.RunPayload) error {
	p, err := s.pipelines.Get(ctx, run.WorkspaceID, run.PipelineID)
	if apperror.Is(err, apperror.PipelineNotFound) {
		return jobdomain.Permanent(err)
	}
	if err != nil {
		return err
	}
	origin := storydomain.OriginManual
	if run.Trigger == "schedule" {
		origin = storydomain.OriginSchedule
	}
	if run.Count, err = s.room(ctx, p.WorkspaceID(), origin, run.Count); err != nil {
		return err
	}
	src := p.Source()
	if src.Kind() == pipelinedomain.SourceFindings {
		return s.planFindings(ctx, p, origin, run.Count)
	}
	if src.Kind() == pipelinedomain.SourceRefresh {
		return s.planRefresh(ctx, p, origin, run.Count)
	}
	req := ideaRequest{
		WorkspaceID: p.WorkspaceID(), Language: p.Language(), Instructions: src.Instructions(),
		Outputs: p.Outputs(), Count: run.Count,
	}
	var (
		windows [][]storydomain.Ref
		opps    []seodomain.Opportunity
		gaps    []visibilitysvc.Gap
	)
	if src.Kind() == pipelinedomain.SourceVisibility {
		if s.visibility == nil {
			return jobdomain.Permanent(errors.New("AI visibility is not available on this server"))
		}
		if gaps, err = s.visibility.Gaps(ctx, p.WorkspaceID(), run.Count); err != nil {
			return err
		}
		if len(gaps) == 0 {
			return jobdomain.Permanent(errors.New("no visibility gaps: the latest check named the brand for every prompt, or the gaps are covered already"))
		}
		for _, g := range gaps {
			req.Windows = append(req.Windows, describeGap(g))
		}
		req.Count = len(gaps)
	}
	if src.Kind() == pipelinedomain.SourceSEO {
		if s.seo == nil {
			return jobdomain.Permanent(errors.New("SEO opportunities are not available on this server"))
		}
		matches, skipped := src.KeywordFilter(), new(int)
		if _, writesArticle := p.Outputs().Article(); writesArticle {
			matches, skipped = s.withoutPage(ctx, p.WorkspaceID(), matches)
		}
		if opps, err = s.seo.Next(ctx, p.WorkspaceID(), string(p.Language()), run.Count, matches); err != nil {
			return err
		}
		if len(opps) == 0 && *skipped > 0 {
			return jobdomain.Permanent(fmt.Errorf("every open keyword already has a page on the site (%d skipped): improve those with a Pages to improve pipeline, or add new topics", *skipped))
		}
		if len(opps) == 0 {
			return jobdomain.Permanent(errors.New("no open keyword opportunities: refresh them from OpenSEO or import some"))
		}
		for _, o := range opps {
			req.Windows = append(req.Windows, describeOpportunity(o))
		}
		req.Count = len(opps)
	}
	if src.Kind() == pipelinedomain.SourceKnowledge {
		windows, err = s.windows(ctx, p, run.Count)
		if err != nil {
			return err
		}
		for _, w := range windows {
			ex, err := s.knowledge.Excerpt(ctx, p.WorkspaceID(), toKnowledgeRefs(w))
			if err != nil {
				return err
			}
			req.Windows = append(req.Windows, ex.Markdown)
		}
		req.Count = len(windows)
	}
	ideas, err := s.ideas(ctx, req)
	if err != nil {
		return err
	}
	prod, tmpl, err := s.resolve(ctx, p.WorkspaceID(), p.Production(), p.Template(), p.Outputs())
	if err != nil {
		return err
	}
	plans := make([]storydomain.Plan, 0, len(ideas))
	for _, idea := range ideas {
		brief := storydomain.Brief{Instructions: src.Instructions(), Template: tmpl, Voice: p.Voice(), SelfReview: prod.SelfReview.Count(),
			Production: prod}
		if idea.Window >= 0 && idea.Window < len(windows) {
			brief.Refs = windows[idea.Window]
		}
		if idea.Window >= 0 && idea.Window < len(opps) {
			brief.Keyword, brief.OpportunityID = opps[idea.Window].Keyword, opps[idea.Window].ID
		}
		if idea.Window >= 0 && idea.Window < len(gaps) {
			brief.PromptID, brief.Prompt = gaps[idea.Window].Prompt.ID, gaps[idea.Window].Prompt.Text
		}
		plans = append(plans, storydomain.Plan{
			WorkspaceID: p.WorkspaceID(), PipelineID: p.ID(), Origin: origin, Language: p.Language(),
			Idea: idea.Idea, Brief: brief, Outputs: p.Outputs(),
		})
	}
	_, err = s.createStories(ctx, plans, p.Name())
	return err
}

func describeOpportunity(o seodomain.Opportunity) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Target search keyword: %q", o.Keyword)
	if o.Volume > 0 {
		fmt.Fprintf(&b, " (about %d searches a month", o.Volume)
		if o.Difficulty >= 0 {
			fmt.Fprintf(&b, ", difficulty %d/100", o.Difficulty)
		}
		b.WriteString(")")
	}
	if o.Intent != "" {
		b.WriteString(". Intent: " + o.Intent)
	}
	if o.Note != "" {
		b.WriteString(". " + o.Note)
	}
	b.WriteString(". The idea must answer what someone searching this wants to know.")
	return b.String()
}

func (s *Service) createStories(ctx context.Context, plans []storydomain.Plan, label string) ([]*storydomain.Story, error) {
	if len(plans) == 0 {
		return nil, jobdomain.Permanent(errors.New("no new ideas: every candidate repeated an earlier story"))
	}
	var created []*storydomain.Story
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		created = nil // a retried transaction starts over
		for _, plan := range plans {
			plan.TraceID = jobdomain.TraceFrom(ctx) // the planning job's request
			st, err := storydomain.New(id.New(), plan, id.New, s.now())
			if err != nil {
				return err
			}
			// The keyword was picked before the ideas were written; claim
			// it with the story, so two runs never write for one keyword.
			if opp := plan.Brief.OpportunityID; opp != uuid.Nil && s.seo != nil {
				claimed, err := s.seo.Claim(ctx, plan.WorkspaceID, opp, st.ID())
				if err != nil {
					return err
				}
				if !claimed {
					s.log.WarnContext(ctx, "keyword taken meanwhile; idea dropped", slog.String("keyword", plan.Brief.Keyword))
					continue
				}
			}
			if err := s.stories.Create(ctx, st); err != nil {
				return err
			}
			if pid := plan.Brief.PromptID; pid != uuid.Nil && s.visibility != nil {
				if err := s.visibility.Cover(ctx, plan.WorkspaceID, pid, st.ID()); err != nil {
					return err
				}
			}
			if err := s.enqueueStep(ctx, st, st.Lead()); err != nil {
				return err
			}
			created = append(created, st)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(created) == 0 {
		return nil, jobdomain.Permanent(errors.New("no new stories: every keyword was taken by another run meanwhile"))
	}
	s.notify(ctx, Event{WorkspaceID: plans[0].WorkspaceID, Kind: "run", Title: label,
		Detail: fmt.Sprintf("%d new stories in production", len(created))})
	return created, nil
}

// windows picks count page windows from the pipeline's knowledge refs,
// continuing after the pages the pipeline's previous story used, so runs
// walk through the material instead of repeating its first pages.
func (s *Service) windows(ctx context.Context, p *pipelinedomain.Pipeline, count int) ([][]storydomain.Ref, error) {
	type page struct {
		doc    uuid.UUID
		number int
		tokens int
	}
	var pages []page
	for _, ref := range p.Source().Refs() {
		costs, err := s.knowledge.PageTokens(ctx, p.WorkspaceID(), ref.DocumentID(), ref.Pages().From(), ref.Pages().To())
		if err != nil {
			return nil, err
		}
		for _, c := range costs {
			if c.Tokens > 0 {
				pages = append(pages, page{doc: ref.DocumentID(), number: c.Number, tokens: c.Tokens})
			}
		}
	}
	if len(pages) == 0 {
		return nil, jobdomain.Permanent(errors.New("the referenced pages have no text"))
	}
	start := 0
	prev, _, err := s.stories.List(ctx, p.WorkspaceID(), storyrepo.Filter{PipelineID: p.ID(), Limit: 1})
	if err != nil {
		return nil, err
	}
	if len(prev) > 0 {
		if refs := prev[0].Brief().Refs; len(refs) > 0 {
			last := refs[len(refs)-1]
			for i, pg := range pages {
				if pg.doc == last.DocumentID && pg.number == last.To {
					start = (i + 1) % len(pages)
					break
				}
			}
		}
	}
	var out [][]storydomain.Ref
	i := start
	for range count {
		var (
			w      []storydomain.Ref
			tokens int
		)
		for n := 0; n < len(pages) && (tokens < windowTokens || len(w) == 0); n++ {
			pg := pages[i]
			if len(w) > 0 && w[len(w)-1].DocumentID == pg.doc && w[len(w)-1].To == pg.number-1 {
				w[len(w)-1].To = pg.number
			} else {
				w = append(w, storydomain.Ref{DocumentID: pg.doc, From: pg.number, To: pg.number})
			}
			tokens += pg.tokens
			i = (i + 1) % len(pages)
			if i == start && len(out) > 0 {
				break
			}
		}
		out = append(out, w)
	}
	return out, nil
}

func toKnowledgeRefs(refs []storydomain.Ref) []knowledgesvc.Ref {
	out := make([]knowledgesvc.Ref, 0, len(refs))
	for _, r := range refs {
		out = append(out, knowledgesvc.Ref{DocumentID: r.DocumentID, From: r.From, To: r.To})
	}
	return out
}

// windowTexts gives every requested idea the same source text.
func windowTexts(source string) []string {
	if source == "" {
		return nil
	}
	return []string{source}
}

type ideaRequest struct {
	WorkspaceID  uuid.UUID
	Language     pipelinedomain.Language
	Instructions string
	Outputs      pipelinedomain.Outputs
	// Windows are source excerpts; with several, idea i must draw on
	// window i. With one, every idea draws on it.
	Windows []string
	Count   int
}

type plannedIdea struct {
	storydomain.Idea
	Window int
}

var ideasSchema = json.RawMessage(`{
  "type": "object",
  "required": ["ideas"],
  "properties": {
    "ideas": {
      "type": "array",
      "items": {
        "type": "object",
        "required": ["title", "angle", "keywords"],
        "properties": {
          "window": {"type": "integer", "description": "index of the source window the idea draws on"},
          "title": {"type": "string", "description": "working title in the content language"},
          "angle": {"type": "string", "description": "2-4 sentences: the specific take, the hook, what the audience learns"},
          "keywords": {"type": "array", "items": {"type": "string"}, "description": "3-6 search keywords people actually type"}
        }
      }
    }
  }
}`)

// ideas asks the agent for ideas and filters out repeats, asking once
// more for replacements when some are dropped.
func (s *Service) ideas(ctx context.Context, req ideaRequest) ([]plannedIdea, error) {
	recent, _, err := s.stories.List(ctx, req.WorkspaceID, storyrepo.Filter{Limit: avoidTitles})
	if err != nil {
		return nil, err
	}
	avoid := make([]string, 0, len(recent))
	for _, st := range recent {
		avoid = append(avoid, st.Idea().Title)
	}
	if s.titles != nil && !req.Outputs.Change() {
		if titles, err := s.titles(ctx, req.WorkspaceID, siteTitles); err == nil && len(titles) > 0 {
			avoid = append(avoid, titles...)
		}
	}
	var kept []plannedIdea
	want := req.Count
	for round := 0; round < 2 && len(kept) < req.Count; round++ {
		candidates, err := s.askIdeas(ctx, req, want, avoid)
		if err != nil {
			return nil, err
		}
		for _, c := range candidates {
			if len(kept) == req.Count {
				break
			}
			dup, why, err := s.isDuplicate(ctx, req.WorkspaceID, c.Idea, kept)
			if err != nil {
				return nil, err
			}
			avoid = append(avoid, c.Title)
			if dup {
				s.log.InfoContext(ctx, "idea dropped as a repeat", slog.String("title", c.Title), slog.String("reason", why))
				continue
			}
			kept = append(kept, c)
		}
		want = req.Count - len(kept)
	}
	return kept, nil
}

func (s *Service) isDuplicate(ctx context.Context, workspaceID uuid.UUID, idea storydomain.Idea, batch []plannedIdea) (bool, string, error) {
	for _, b := range batch {
		if storydomain.Similarity(idea.Title, b.Title) >= duplicateScore {
			return true, "repeats " + b.Title + " in this batch", nil
		}
	}
	matches, err := s.stories.Similar(ctx, workspaceID, idea.Title+" "+idea.Angle, 5)
	if err != nil {
		return false, "", err
	}
	// Rank by title against title: the angle widens the search, but
	// two different takes on a topic share many words.
	for i := range matches {
		matches[i].Score = storydomain.Similarity(idea.Title, matches[i].Title)
	}
	slices.SortStableFunc(matches, func(a, b storyrepo.Match) int { return cmp.Compare(b.Score, a.Score) })
	if len(matches) == 0 || matches[0].Score < suspectScore {
		return false, "", nil
	}
	if matches[0].Score >= duplicateScore {
		return true, "repeats " + matches[0].Title, nil
	}
	if s.dedupe == nil {
		return false, "", nil
	}
	return s.dedupe.Duplicate(ctx, idea, matches)
}

func (s *Service) askIdeas(ctx context.Context, req ideaRequest, count int, avoid []string) ([]plannedIdea, error) {
	var b strings.Builder
	if req.Outputs.Change() {
		fmt.Fprintf(&b, "You plan improvements to a website, each made as one edit to its repository by an engineer. Produce %d ideas as JSON, titles in %s.\n\n", count, languageName(req.Language))
	} else {
		fmt.Fprintf(&b, "You plan content for a %s-language channel and blog. Produce %d ideas as JSON.\n\n", languageName(req.Language), count)
	}
	fmt.Fprintf(&b, "Each idea becomes: %s.\n\n", describeOutputs(req.Outputs))
	if req.Instructions != "" {
		b.WriteString("## Brief\n\n" + req.Instructions + "\n\n")
	}
	switch {
	case len(req.Windows) > 1:
		fmt.Fprintf(&b, "## Source windows\n\nIdea i must draw only on window i (set \"window\": i, from 0). Every claim must be supported by its window.\n\n")
		for i, w := range req.Windows {
			fmt.Fprintf(&b, "### Window %d\n\n%s\n\n", i, w)
		}
	case len(req.Windows) == 1:
		b.WriteString("## Source\n\nBase every idea on this material (set \"window\": 0):\n\n" + req.Windows[0] + "\n\n")
	}
	if len(avoid) > 0 {
		b.WriteString("## Already covered — do not repeat these topics or near-variants\n\n")
		for _, t := range avoid {
			b.WriteString("- " + t + "\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("Titles are specific and concrete, written in the content language, no clickbait, no emojis. ")
	b.WriteString("Ideas must differ from each other in substance, not just wording.")

	res, err := s.agent.Run(ctx, claude.Request{Dir: s.cfg.WorkRoot, Prompt: b.String(), JSONSchema: ideasSchema, Timeout: 10 * time.Minute})
	if err != nil {
		return nil, fmt.Errorf("ideas: %w", err)
	}
	var out struct {
		Ideas []struct {
			Window   *int     `json:"window"`
			Title    string   `json:"title"`
			Angle    string   `json:"angle"`
			Keywords []string `json:"keywords"`
		} `json:"ideas"`
	}
	if err := json.Unmarshal(res.Structured, &out); err != nil {
		return nil, fmt.Errorf("ideas: decode: %w", err)
	}
	var ideas []plannedIdea
	for i, raw := range out.Ideas {
		idea, err := storydomain.NewIdea(raw.Title, raw.Angle, raw.Keywords)
		if err != nil {
			continue
		}
		w := -1
		switch {
		case raw.Window != nil:
			w = *raw.Window
		case len(req.Windows) > 1:
			w = i
		case len(req.Windows) == 1:
			w = 0
		}
		ideas = append(ideas, plannedIdea{Idea: idea, Window: w})
	}
	return ideas, nil
}

func languageName(l pipelinedomain.Language) string {
	if l == pipelinedomain.Turkish {
		return "Turkish"
	}
	return "English"
}

func describeOutputs(o pipelinedomain.Outputs) string {
	var parts []string
	if v, ok := o.Video(); ok {
		parts = append(parts, fmt.Sprintf("a %s %s video of about %d seconds", v.Format(), v.Orientation(), int(v.Duration().Seconds())))
	}
	if a, ok := o.Article(); ok {
		parts = append(parts, fmt.Sprintf("a blog article of about %d words", a.Words()))
	}
	if o.Change() {
		parts = append(parts, "one focused change to the website (a new or improved page, a fix to its code or content), reviewed as a diff")
	}
	return strings.Join(parts, " and ")
}

func isStale(err error) bool { return apperror.Is(err, apperror.StaleVersion) }

// Guardrails bound what scheduled runs may start, so an unattended
// pipeline cannot outrun the people who review its work or the budget of
// the agent runs behind it. Zero for a field means no limit. A run a
// person starts is never held back: they are watching it.
type Guardrails struct {
	// MaxInReview stops scheduled runs while this many stories wait for
	// a decision.
	MaxInReview int
	// MaxPerWeek is how many stories scheduled runs may start in any
	// seven days.
	MaxPerWeek int
}

// room is how many stories a run may start: the count it asked for, cut to
// what the guardrails leave. A scheduled run with no room fails for good,
// and says why, so the reason shows in the job list.
func (s *Service) room(ctx context.Context, workspaceID uuid.UUID, origin storydomain.Origin, want int) (int, error) {
	g := s.cfg.Guardrails
	if origin != storydomain.OriginSchedule || (g.MaxInReview <= 0 && g.MaxPerWeek <= 0) {
		return want, nil
	}
	if g.MaxInReview > 0 {
		waiting, _, err := s.stories.List(ctx, workspaceID, storyrepo.Filter{
			Statuses: []storydomain.Status{storydomain.StatusReview}, Limit: g.MaxInReview,
		})
		if err != nil {
			return 0, err
		}
		if len(waiting) >= g.MaxInReview {
			return 0, jobdomain.Permanent(fmt.Errorf(
				"held back: %d drafts are waiting for review (the limit is %d); decide on some, then the next scheduled run goes ahead", len(waiting), g.MaxInReview))
		}
	}
	if g.MaxPerWeek > 0 {
		recent, _, err := s.stories.List(ctx, workspaceID, storyrepo.Filter{Origin: storydomain.OriginSchedule, Limit: storyrepo.MaxListLimit})
		if err != nil {
			return 0, err
		}
		since := s.now().AddDate(0, 0, -7)
		started := 0
		for _, st := range recent {
			if st.CreatedAt().After(since) {
				started++
			}
		}
		if started >= g.MaxPerWeek {
			return 0, jobdomain.Permanent(fmt.Errorf(
				"held back: scheduled runs already started %d stories in the last 7 days (the limit is %d)", started, g.MaxPerWeek))
		}
		want = min(want, g.MaxPerWeek-started)
	}
	return want, nil
}

// rankedWithin is how far down the results a keyword counts as one the site
// already ranks for.
const rankedWithin = 30

// withoutPage narrows a keyword filter to keywords no page of the site leads
// for: a new article on one would compete with the page that already ranks, so
// those wait for a refresh instead. The count says how many it passed over. A
// site that is not crawled, or a failed lookup, passes every keyword.
func (s *Service) withoutPage(ctx context.Context, ws uuid.UUID, filter func(string) bool) (func(string) bool, *int) {
	skipped := new(int)
	if s.related == nil && s.ranking == nil {
		return filter, skipped
	}
	return func(keyword string) bool {
		if filter != nil && !filter(keyword) {
			return false
		}
		// Google already shows the site for it: a page, or a file, ranks within reach.
		if s.ranking != nil {
			ranked, err := s.ranking(ctx, ws, keyword)
			if err == nil && slices.ContainsFunc(ranked, func(r Ranked) bool { return r.Impressions >= rankMinImpressions && r.Position <= rankedWithin }) {
				*skipped++
				return false
			}
		}
		if s.related == nil {
			return true
		}
		pages, err := s.related(ctx, ws, keyword, 3)
		if err == nil && slices.ContainsFunc(pages, func(r sitesvc.Related) bool { return r.Leads }) {
			*skipped++
			return false
		}
		return true
	}, skipped
}
