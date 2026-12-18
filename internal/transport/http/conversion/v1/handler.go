// Package handler implements the PostHog and conversion operations of
// gen.StrictServerInterface.
package handler

import (
	"context"
	"maps"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
	"github.com/ahmethakanbesel/ekin/internal/gen"
	conversionsvc "github.com/ahmethakanbesel/ekin/internal/service/conversion/v1"
	productionsvc "github.com/ahmethakanbesel/ekin/internal/service/production/v1"
	"github.com/ahmethakanbesel/ekin/internal/transport/http/principal"
)

// Handler serves PostHog and the conversion overview.
type Handler struct {
	svc     *conversionsvc.Service
	stories *productionsvc.Service
}

// New returns a Handler.
func New(svc *conversionsvc.Service, stories *productionsvc.Service) *Handler {
	return &Handler{svc: svc, stories: stories}
}

func wire(s conversionsvc.Status) gen.PostHog {
	out := gen.PostHog{Connected: s.Connected, Goals: append([]string{}, s.Goals...)}
	if !s.Connected {
		return out
	}
	region, project := gen.PostHogRegion(s.Region), s.ProjectID
	out.Region, out.ProjectId = &region, &project
	if !s.SyncedThrough.IsZero() {
		d := openapi_types.Date{Time: s.SyncedThrough}
		out.SyncedThrough = &d
	}
	out.LastSyncAt = timePtr(s.LastSyncAt)
	if s.LastError != "" {
		out.LastError = &s.LastError
	}
	return out
}

func (h *Handler) GetPostHog(ctx context.Context, req gen.GetPostHogRequestObject) (gen.GetPostHogResponseObject, error) {
	s, err := h.svc.Status(ctx, req.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return gen.GetPostHog200JSONResponse(wire(s)), nil
}

func (h *Handler) SavePostHog(ctx context.Context, req gen.SavePostHogRequestObject) (gen.SavePostHogResponseObject, error) {
	actor, err := principal.From(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	in := conversionsvc.Input{Region: string(b.Region), ProjectID: b.ProjectId, Goals: b.Goals}
	if b.ApiKey != nil {
		in.APIKey = *b.ApiKey
	}
	s, err := h.svc.Save(ctx, req.WorkspaceId, actor.User.ID(), in)
	if err != nil {
		return nil, err
	}
	return gen.SavePostHog200JSONResponse(wire(s)), nil
}

func (h *Handler) DisconnectPostHog(ctx context.Context, req gen.DisconnectPostHogRequestObject) (gen.DisconnectPostHogResponseObject, error) {
	if err := h.svc.Disconnect(ctx, req.WorkspaceId); err != nil {
		return nil, err
	}
	return gen.DisconnectPostHog204Response{}, nil
}

func (h *Handler) SyncPostHog(ctx context.Context, req gen.SyncPostHogRequestObject) (gen.SyncPostHogResponseObject, error) {
	if err := h.svc.SyncNow(ctx, req.WorkspaceId); err != nil {
		return nil, err
	}
	s, err := h.svc.Status(ctx, req.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return gen.SyncPostHog202JSONResponse(wire(s)), nil
}

func (h *Handler) GetConversionOverview(ctx context.Context, req gen.GetConversionOverviewRequestObject) (gen.GetConversionOverviewResponseObject, error) {
	days := 28
	if req.Params.Days != nil {
		days = *req.Params.Days
	}
	o, err := h.svc.Overview(ctx, req.WorkspaceId, days, 20)
	if err != nil {
		return nil, err
	}
	out := gen.GetConversionOverview200JSONResponse{Connected: o.Connected, Goals: append([]string{}, o.Goals...),
		Channels: summaries(o.Channels), Pages: summaries(o.Pages)}
	if o.Connected {
		start, end := openapi_types.Date{Time: o.Start}, openapi_types.Date{Time: o.End}
		ai := summary(o.AI)
		out.Start, out.End, out.Ai = &start, &end, &ai
	}
	return out, nil
}

func summary(s conversiondomain.Summary) gen.ConversionSummary {
	return gen.ConversionSummary{Key: s.Key, Views: s.Views, Sessions: s.Sessions, Goals: maps.Clone(s.Goals)}
}

func summaries(list []conversiondomain.Summary) []gen.ConversionSummary {
	out := make([]gen.ConversionSummary, 0, len(list))
	for _, s := range list {
		g := summary(s)
		if g.Goals == nil {
			g.Goals = map[string]int{}
		}
		out = append(out, g)
	}
	return out
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func (h *Handler) GetStoryConversions(ctx context.Context, req gen.GetStoryConversionsRequestObject) (gen.GetStoryConversionsResponseObject, error) {
	st, err := h.stories.Get(ctx, req.WorkspaceId, req.StoryId)
	if err != nil {
		return nil, err
	}
	var live []conversionsvc.Published
	for _, p := range st.LivePages() {
		live = append(live, conversionsvc.Published{URL: p.URL, At: p.At})
	}
	perf, err := h.svc.Performance(ctx, req.WorkspaceId, live)
	if err != nil {
		return nil, err
	}
	out := gen.GetStoryConversions200JSONResponse{Goals: []string{}, Pages: make([]gen.PageConversions, 0, len(perf))}
	for _, p := range perf {
		out.Goals = append(out.Goals[:0], p.Goals...)
		before, after := summaries([]conversiondomain.Summary{p.Before}), summaries([]conversiondomain.Summary{p.After})
		out.Pages = append(out.Pages, gen.PageConversions{
			Url: p.URL, At: p.At, Through: openapi_types.Date{Time: p.Through},
			Before: before[0], After: after[0], BeforeDays: p.BeforeDays, AfterDays: p.AfterDays,
		})
	}
	return out, nil
}
