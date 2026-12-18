package usage

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/adapter/o11"
	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db"
	usage "github.com/ahmethakanbesel/ekin/internal/domain/usage/v1"
	settings "github.com/ahmethakanbesel/ekin/internal/repository/settings/v1"
	repo "github.com/ahmethakanbesel/ekin/internal/repository/usage/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
	"github.com/ahmethakanbesel/ekin/pkg/secretbox"
)

// Connections owns the workspace's o11 card and UTC monthly allowance.
// Only the server constructs clients. Keys never appear in a Status.
type Connections struct {
	settings settings.Repository
	ledger   repo.Repository
	tx       db.TxManager
	box      *secretbox.Box
	check    func(context.Context, o11.Client) error
	now      func() time.Time
}

// NewConnections uses the installation's secret box to protect workspace keys.
func NewConnections(store settings.Repository, ledger repo.Repository, tx db.TxManager, box *secretbox.Box) *Connections {
	return &Connections{settings: store, ledger: ledger, tx: tx, box: box, now: time.Now, check: func(ctx context.Context, c o11.Client) error {
		_, err := c.Balance(ctx)
		return err
	}}
}

type connection struct {
	Sealed   string
	Card     string
	Limit    int64
	Revision string
}

type Status struct {
	Configured              bool
	CardID, Revision        string
	Limit, Reserved, Billed int64
}

type Update struct {
	APIKey           string `json:"-"`
	CardID, Revision string
	Limit            int64
	Disconnect       bool
}

func connectionKey(ws uuid.UUID) string { return "o11:" + ws.String() }

func (c *Connections) load(ctx context.Context, ws uuid.UUID) (connection, error) {
	var v connection
	err := c.settings.Get(ctx, connectionKey(ws), &v)
	if apperror.Is(err, apperror.NotFound) {
		return connection{}, nil
	}
	return v, err
}

func (c *Connections) Status(ctx context.Context, ws uuid.UUID) (Status, error) {
	v, err := c.load(ctx, ws)
	if err != nil {
		return Status{}, err
	}
	totals, err := c.ledger.Totals(ctx, ws, c.now())
	if err != nil {
		return Status{}, err
	}
	return Status{Configured: v.Sealed != "", CardID: v.Card, Limit: v.Limit, Revision: v.Revision, Reserved: totals.Reserved, Billed: totals.Billed}, nil
}

func (c *Connections) client(v connection) (o11.Client, error) {
	if v.Sealed == "" {
		return o11.Client{}, apperror.New(apperror.ValidationFailed, "connect an o11 key first")
	}
	key, err := c.box.Open(v.Sealed)
	if err != nil {
		return o11.Client{}, err
	}
	return o11.Client{APIKey: key, CardID: v.Card}, nil
}

func (c *Connections) ForWorkspace(ctx context.Context, ws uuid.UUID) (*Service, error) {
	v, err := c.load(ctx, ws)
	if err != nil {
		return nil, err
	}
	wallet, err := c.client(v)
	if err != nil {
		return nil, err
	}
	svc := NewService(c.ledger, ws, wallet, v.Limit)
	svc.now = c.now
	// Serialize the credential revision check and reservation with Save. Never
	// hold a database transaction open while waiting for an external response.
	svc.reserve = func(ctx context.Context, workspace uuid.UUID, h usage.Reservation) error {
		return c.tx.WithinTx(ctx, func(ctx context.Context) error {
			current, err := c.load(ctx, workspace)
			if err != nil {
				return err
			}
			if current.Revision != v.Revision {
				return apperror.New(apperror.StaleVersion, "reload the workspace wallet before submitting")
			}
			return c.ledger.Reserve(ctx, workspace, h)
		})
	}
	return svc, nil
}

// Save checks changed credentials without making a paid call. A budget-only
// edit or disconnect still works during a provider outage.
func (c *Connections) Save(ctx context.Context, ws, actor uuid.UUID, in Update) (Status, error) {
	old, err := c.load(ctx, ws)
	if err != nil {
		return Status{}, err
	}
	stale := apperror.New(apperror.StaleVersion, "o11 settings changed, reload before saving")
	if old.Revision != in.Revision {
		return Status{}, stale
	}
	next := connection{Revision: id.New().String()}
	if !in.Disconnect {
		key := strings.TrimSpace(in.APIKey)
		card := strings.TrimSpace(in.CardID)
		if in.Limit < 0 || in.Limit > 9007199254740991 || len(key) > 4096 || strings.ContainsAny(key, " \r\n\t") {
			return Status{}, apperror.New(apperror.ValidationFailed, "invalid o11 key or monthly allowance")
		}
		if card != "" && uuid.Validate(card) != nil {
			return Status{}, apperror.New(apperror.ValidationFailed, "invalid o11 card ID")
		}
		next.Sealed, next.Card, next.Limit = old.Sealed, card, in.Limit
		if key != "" {
			next.Sealed = c.box.Seal(key)
		}
		if key != "" || card != old.Card || old.Sealed == "" {
			wallet, err := c.client(next)
			if err != nil {
				return Status{}, err
			}
			if c.check(ctx, wallet) != nil {
				return Status{}, apperror.New(apperror.ProviderUnavailable, "could not verify the o11 key and card")
			}
		}
	}
	err = c.tx.WithinTx(ctx, func(ctx context.Context) error {
		current, err := c.load(ctx, ws)
		if err != nil {
			return err
		}
		if current.Revision != old.Revision {
			return stale
		}
		return c.settings.Put(ctx, connectionKey(ws), next, actor, c.now())
	})
	if err != nil {
		return Status{}, err
	}
	return c.Status(ctx, ws)
}
