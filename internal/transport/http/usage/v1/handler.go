// Package handler serves workspace wallet settings without returning credentials.
package handler

import (
	"context"

	"github.com/ahmethakanbesel/ekin/internal/gen"
	usage "github.com/ahmethakanbesel/ekin/internal/service/usage/v1"
	"github.com/ahmethakanbesel/ekin/internal/transport/http/principal"
)

type Handler struct{ svc *usage.Connections }

// New returns a wallet settings handler.
func New(c *usage.Connections) *Handler { return &Handler{svc: c} }

func wire(s usage.Status) gen.WalletSettings {
	return gen.WalletSettings{Configured: s.Configured, Revision: s.Revision, CardId: s.CardID, MonthlyMicros: s.Limit, BilledMicros: s.Billed, ReservedMicros: s.Reserved}
}

func (h *Handler) GetWalletSettings(ctx context.Context, req gen.GetWalletSettingsRequestObject) (gen.GetWalletSettingsResponseObject, error) {
	s, err := h.svc.Status(ctx, req.WorkspaceId)
	if err != nil {
		return nil, err
	}
	return gen.GetWalletSettings200JSONResponse(wire(s)), nil
}

func (h *Handler) SaveWalletSettings(ctx context.Context, req gen.SaveWalletSettingsRequestObject) (gen.SaveWalletSettingsResponseObject, error) {
	actor, err := principal.From(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	in := usage.Update{Revision: b.Revision, CardID: b.CardId, Limit: b.MonthlyMicros, Disconnect: b.Disconnect != nil && *b.Disconnect}
	if b.ApiKey != nil {
		in.APIKey = *b.ApiKey
	}
	s, err := h.svc.Save(ctx, req.WorkspaceId, actor.User.ID(), in)
	if err != nil {
		return nil, err
	}
	return gen.SaveWalletSettings200JSONResponse(wire(s)), nil
}
