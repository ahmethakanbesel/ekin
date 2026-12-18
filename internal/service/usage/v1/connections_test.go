package usage

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
	settings "github.com/ahmethakanbesel/ekin/internal/repository/settings/v1"
	repo "github.com/ahmethakanbesel/ekin/internal/repository/usage/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

func TestWorkspaceWallet(t *testing.T) {
	ctx := t.Context()
	ws, other, actor := id.New(), id.New(), id.New()
	box, err := secretbox.New([]byte("test-box-000000000000"))
	if err != nil {
		t.Fatal(err)
	}
	store := settings.NewInMemory()
	c := NewConnections(store, repo.NewInMemory(), &db.MemTxManager{}, box)
	card := id.New().String()
	const key = "fake-private-wallet-key"
	c.check = func(_ context.Context, w o11.Client) error {
		if w.APIKey != key || w.CardID != card {
			return errors.New("invalid private credentials")
		}
		return nil
	}
	saved, err := c.Save(ctx, ws, actor, Update{CardID: card, APIKey: key})
	if err != nil || !saved.Configured || saved.Limit != 0 {
		t.Fatal(saved, err)
	}
	var doc json.RawMessage
	if err := store.Get(ctx, connectionKey(ws), &doc); err != nil || strings.Contains(string(doc), key) {
		t.Fatal("expected encrypted storage", err)
	}
	if status, err := c.Status(ctx, other); err != nil || status.Configured || status.CardID != "" {
		t.Fatal(status, err)
	}
	if _, err := c.ForWorkspace(ctx, other); err == nil {
		t.Fatal("workspace leaked")
	}
	svc, err := c.ForWorkspace(ctx, ws)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Submit(ctx, id.New(), "example", nil, 1); !errors.Is(err, usage.ErrBudget) {
		t.Fatal(err)
	}
	if _, err := c.Save(ctx, ws, actor, Update{APIKey: "invalid", CardID: card, Revision: saved.Revision}); !apperror.Is(err, apperror.ProviderUnavailable) {
		t.Fatal(err)
	}
	c.check = func(context.Context, o11.Client) error { t.Fatal("unexpected provider request"); return nil }
	updated, err := c.Save(ctx, ws, actor, Update{Revision: saved.Revision, CardID: card, Limit: 500})
	if err != nil || updated.Limit != 500 {
		t.Fatal(updated, err)
	}
	if _, err := c.Save(ctx, ws, actor, Update{Revision: saved.Revision, Disconnect: true}); !apperror.Is(err, apperror.StaleVersion) {
		t.Fatal(err)
	}
	svc, err = c.ForWorkspace(ctx, ws)
	if err != nil || svc.wallet.(o11.Client).APIKey != key {
		t.Fatal("rotation lost original credentials", err)
	}
	fake := &wallet{}
	svc.wallet = fake
	disconnected, err := c.Save(ctx, ws, actor, Update{Revision: updated.Revision, Disconnect: true})
	if err != nil || disconnected.Configured || disconnected.Limit != 0 || disconnected.CardID != "" {
		t.Fatal(disconnected, err)
	}
	if _, err := svc.Submit(ctx, id.New(), "search", nil, 1); !apperror.Is(err, apperror.StaleVersion) || fake.calls != 0 {
		t.Fatalf("disconnected wallet submitted %d calls: %v", fake.calls, err)
	}

}

func TestWalletUpdateOmitsSecret(t *testing.T) {
	raw, err := json.Marshal(Update{APIKey: "private-key"})
	if err != nil || strings.Contains(string(raw), "private-key") {
		t.Fatal("wallet update must never serialize its key")
	}
}
