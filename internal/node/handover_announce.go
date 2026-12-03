package node

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

// announceHandover is a Controller start after a change made this machine
// the Controller. It records "Controller changed" once by the pending
// announce, pulls the Backup taken before the change from the old
// Controller's Backups folder, and, with the announce, checks every route
// and tests the Media Server fallbacks the Handover Write marked untested.
func (n *Node) announceHandover(ctx context.Context, h *half, rec entry.Recorder) error {
	var (
		announced bool
		stamp     nodes.Stamp
	)
	err := n.lib.Load().db.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		var err error
		if announced, err = announceWrite(ctx, tx, rec, h.self); err != nil {
			return err
		}
		_, stamp, err = nodes.ReadStamp(ctx, tx)
		return err
	})
	if err != nil {
		return fmt.Errorf("record the Controller change in History: %w", err)
	}
	if stamp.Outcome == "changed" {
		if err := h.backups.PullHandover(ctx, stamp.HandoverID); err != nil {
			n.log.Warn("SlipStream couldn't copy the Backup taken before the Controller change to this machine", "err", err.Error())
		}
	}
	if !announced {
		return nil
	}
	_, err = h.tasks.Start(ctx, tasks.Start{Task: reachability.TaskID, Trigger: tasks.ByEvent})
	if _, running := errors.AsType[*tasks.ErrRunning](err); err != nil && !running && !errors.Is(err, tasks.ErrUnknownTask) {
		n.log.Warn("SlipStream couldn't start the Reachability check after the Controller change", "err", err.Error())
	}
	n.testFallbacks(ctx, h)
	return nil
}

// announceWrite records "Controller changed" and clears the pending
// announce in tx, false when none is pending.
func announceWrite(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder, self role.NodeID) (bool, error) {
	by, from, ok, err := nodes.Announce(ctx, tx)
	if err != nil || !ok {
		return false, err
	}
	named, err := nodes.Names(ctx, tx)
	if err != nil {
		return false, err
	}
	f := handover.Changed{By: by}
	if f.From, err = nameIn(named, from); err != nil {
		return false, err
	}
	if f.To, err = nameIn(named, self); err != nil {
		return false, err
	}
	if err := handover.ChangedRow.Record(ctx, tx, rec, f); err != nil {
		return false, err
	}
	return true, nodes.ClearAnnounce(ctx, tx)
}

// releaseIn is home's abort Write in tx: it stamps op's id failed and
// records "Controller change didn't finish", once by the stamp.
func releaseIn(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder, op *lifecycle.Handover) error {
	wrote, err := nodes.ReleaseWrite(ctx, tx, op.ID)
	if err != nil || !wrote {
		return err
	}
	self, err := storage.ParseUUID(op.Send.Self)
	if err != nil {
		return fmt.Errorf("read this Node's id: %w", err)
	}
	named, err := nodes.Names(ctx, tx)
	if err != nil {
		return err
	}
	from, err := nameIn(named, role.NodeID{UUID: self})
	if err != nil {
		return err
	}
	return handover.FailedRow.Record(ctx, tx, rec, handover.FailedOf(op, from))
}

func nameIn(named []nodes.Named, id role.NodeID) (string, error) {
	i := slices.IndexFunc(named, func(m nodes.Named) bool { return m.ID == id })
	if i < 0 {
		return "", fmt.Errorf("the library has no Node %s", id)
	}
	return named[i].Name, nil
}

// testFallbacks tests each Media Server whose fallback is untested.
func (n *Node) testFallbacks(ctx context.Context, h *half) {
	views, err := h.mediaServers.List(ctx)
	if err != nil {
		n.log.Warn("SlipStream couldn't list the Media Servers to test them after the Controller change", "err", err.Error())
		return
	}
	for _, v := range views {
		if v.Fallback != "untested" {
			continue
		}
		id, err := storage.ParseUUID(v.ID)
		if err == nil {
			_, err = h.mediaServers.Test(ctx, link.ServerID{UUID: id})
		}
		if err != nil {
			n.log.Warn("SlipStream couldn't test a Media Server after the Controller change", "server", v.Name, "err", err.Error())
		}
	}
}
