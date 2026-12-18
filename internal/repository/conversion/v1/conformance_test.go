package conversion_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
	"github.com/ahmethakanbesel/ekin/internal/db/dbtest"
	conversiondomain "github.com/ahmethakanbesel/ekin/internal/domain/conversion/v1"
	workspacedomain "github.com/ahmethakanbesel/ekin/internal/domain/workspace/v1"
	conversionrepo "github.com/ahmethakanbesel/ekin/internal/repository/conversion/v1"
	workspacerepo "github.com/ahmethakanbesel/ekin/internal/repository/workspace/v1"
	"github.com/ahmethakanbesel/ekin/pkg/id"
)

var now = time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)

func impls() map[string]func(t *testing.T) (conversionrepo.Repository, uuid.UUID, uuid.UUID) {
	return map[string]func(t *testing.T) (conversionrepo.Repository, uuid.UUID, uuid.UUID){
		"inmemory": func(*testing.T) (conversionrepo.Repository, uuid.UUID, uuid.UUID) {
			return conversionrepo.NewInMemory(), id.New(), id.New()
		},
		"sqlite": func(t *testing.T) (conversionrepo.Repository, uuid.UUID, uuid.UUID) {
			_, tx := dbtest.Open(t)
			var ids []uuid.UUID
			for _, name := range []string{"a", "b"} {
				w, _ := workspacedomain.New(id.New(), name, time.UTC, now)
				if err := workspacerepo.NewSQLite(tx).Create(context.Background(), w); err != nil {
					t.Fatal(err)
				}
				ids = append(ids, w.ID())
			}
			return conversionrepo.NewSQLite(tx), ids[0], ids[1]
		},
	}
}

func day(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }

func TestConnections(t *testing.T) {
	for name, open := range impls() {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			repo, ws, other := open(t)
			if _, err := repo.Connection(ctx, ws); !apperror.Is(err, apperror.NotFound) {
				t.Fatalf("none = %v", err)
			}
			c, err := conversiondomain.Connect(ws, "eu", "123", "sealed", []string{"signup", "demo request"}, id.New(), now)
			if err != nil {
				t.Fatal(err)
			}
			c.Synced(day(17), now)
			b, _ := conversiondomain.Connect(other, "us", "9", "sealed2", nil, id.New(), now)
			for _, x := range []*conversiondomain.Connection{c, b} {
				if err := repo.PutConnection(ctx, x); err != nil {
					t.Fatal(err)
				}
			}
			got, err := repo.Connection(ctx, ws)
			if err != nil || got.Region() != "eu" || got.ProjectID() != "123" || got.SealedKey() != "sealed" ||
				!slices.Equal(got.Goals(), []string{"signup", "demo request"}) || !got.SyncedThrough().Equal(day(17)) {
				t.Fatalf("got %+v %v", got.Snapshot(), err)
			}
			if bg, _ := repo.Connection(ctx, other); len(bg.Goals()) != 0 {
				t.Fatalf("no goals stored as %v", bg.Goals())
			}
			if all, err := repo.Connections(ctx); err != nil || len(all) != 2 {
				t.Fatalf("all = %d %v", len(all), err)
			}
			if _, err := c.Reconfigure("eu", "123", "", []string{"purchase"}, now); err != nil {
				t.Fatal(err)
			}
			if err := repo.PutConnection(ctx, c); err != nil {
				t.Fatal(err)
			}
			if got, _ := repo.Connection(ctx, ws); got.Goals()[0] != "purchase" || len(got.Goals()) != 1 {
				t.Fatalf("updated goals %v", got.Goals())
			}
			if err := repo.DeleteConnection(ctx, ws); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.Connection(ctx, ws); !apperror.Is(err, apperror.NotFound) {
				t.Fatalf("after delete = %v", err)
			}
			if _, err := repo.Connection(ctx, other); err != nil {
				t.Fatal("another workspace's connection was deleted")
			}
		})
	}
}

func TestRows(t *testing.T) {
	row := func(d int, path, channel, event string, n int) conversiondomain.Row {
		return conversiondomain.Row{Date: day(d), Path: path, Channel: channel, Event: event, Count: n}
	}
	totals := func(t *testing.T, repo conversionrepo.Repository, ws uuid.UUID, by conversionrepo.Dimension, paths []string, from, to int) map[string]int {
		t.Helper()
		ts, err := repo.Totals(context.Background(), ws, by, paths, day(from), day(to))
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]int{}
		for _, x := range ts {
			out[x.Key+"|"+x.Event] = x.Count
		}
		return out
	}
	for name, open := range impls() {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			repo, ws, other := open(t)
			err := repo.ReplaceRows(ctx, ws, day(10), day(12), []conversiondomain.Row{
				row(10, "/a", "chatgpt", conversiondomain.PageView, 10),
				row(11, "/a", "chatgpt", conversiondomain.PageView, 5),
				row(11, "/a", "chatgpt", "signup", 2),
				row(11, "/b", "google", conversiondomain.PageView, 40),
				row(12, "/b", "google", "signup", 1),
				row(13, "/b", "google", conversiondomain.PageView, 99), // outside the replaced days: ignored
				row(11, "/c", "google", conversiondomain.PageView, 0),  // nothing to keep
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := repo.ReplaceRows(ctx, other, day(10), day(12), []conversiondomain.Row{row(10, "/a", "chatgpt", conversiondomain.PageView, 1000)}); err != nil {
				t.Fatal(err)
			}
			byChannel := totals(t, repo, ws, conversionrepo.ByChannel, nil, 10, 12)
			if len(byChannel) != 4 || byChannel["chatgpt|$pageview"] != 15 || byChannel["chatgpt|signup"] != 2 || byChannel["google|$pageview"] != 40 || byChannel["google|signup"] != 1 {
				t.Fatalf("by channel = %v", byChannel)
			}
			byPath := totals(t, repo, ws, conversionrepo.ByPath, []string{"/a"}, 10, 12)
			if len(byPath) != 2 || byPath["/a|$pageview"] != 15 {
				t.Fatalf("by path = %v", byPath)
			}
			if got := totals(t, repo, ws, conversionrepo.ByPath, nil, 11, 11); got["/a|$pageview"] != 5 || got["/b|$pageview"] != 40 || len(got) != 3 {
				t.Fatalf("one day = %v", got)
			}

			// A replace rewrites its days and leaves the others, and other workspaces, alone.
			if err := repo.ReplaceRows(ctx, ws, day(11), day(11), []conversiondomain.Row{row(11, "/a", "chatgpt", conversiondomain.PageView, 7)}); err != nil {
				t.Fatal(err)
			}
			if got := totals(t, repo, ws, conversionrepo.ByChannel, nil, 10, 13); got["chatgpt|$pageview"] != 17 || got["chatgpt|signup"] != 0 || got["google|$pageview"] != 0 || got["google|signup"] != 1 || len(got) != 2 {
				t.Fatalf("after replace = %v", got)
			}
			if got := totals(t, repo, other, conversionrepo.ByChannel, nil, 10, 12); got["chatgpt|$pageview"] != 1000 {
				t.Fatalf("other workspace = %v", got)
			}
			if err := repo.ClearRows(ctx, ws); err != nil {
				t.Fatal(err)
			}
			if got := totals(t, repo, ws, conversionrepo.ByChannel, nil, 1, 31); len(got) != 0 {
				t.Fatalf("after clear = %v", got)
			}
			if got := totals(t, repo, other, conversionrepo.ByChannel, nil, 1, 31); len(got) != 1 {
				t.Fatal("another workspace's counts were cleared")
			}
		})
	}
}
