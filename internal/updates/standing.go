package updates

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// Updating is how node stands with its update, for its Nodes item: a
// Docker Node is updated by hand, a stored failure for the Controller's
// version waits for Retry or the window, and any other release Node
// converges on its own.
func (u *Updates) Updating(node nodes.ID) nodes.UpdateStanding {
	if u.cfg.Self.Development() {
		return nodes.NotUpdating{}
	}
	var build *db.UpdatesNodeBuild
	var failure *db.UpdatesNodeFailure
	err := u.cfg.Library.Read(context.Background(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		q := db.New(r)
		b, err := q.NodeBuild(ctx, node)
		switch {
		case errors.Is(err, storage.ErrNoRows):
			return nil
		case err != nil:
			return err
		}
		build = &b
		f, err := q.NodeFailure(ctx, node)
		switch {
		case errors.Is(err, storage.ErrNoRows):
			return nil
		case err != nil:
			return err
		}
		failure = &f
		return nil
	})
	if err != nil {
		u.cfg.Log.Error("SlipStream couldn't read how a Node's update stands", "err", err.Error())
		return nodes.NotUpdating{}
	}
	return standingOf(u.cfg.Self.Version.String(), build, failure)
}

func standingOf(want string, build *db.UpdatesNodeBuild, failure *db.UpdatesNodeFailure) nodes.UpdateStanding {
	if build == nil {
		return nodes.NotUpdating{}
	}
	b := buildOf(*build)
	still, ok := b.release()
	switch {
	case !ok:
		return nodes.NotUpdating{}
	case b.Platform.Kind == install.Docker:
		return nodes.ManualUpdate{Version: want, Still: still.String(), Pull: image + ":" + want}
	case failure != nil && failure.Version == want:
		return nodes.UpdateFailed{Version: want, Still: still.String()}
	}
	return nodes.Updating{}
}
