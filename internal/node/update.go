package node

import (
	"context"
	"path/filepath"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/updates"
)

// UpdatesDir is the data dir's folder for what updates keeps outside
// library.db: state.json and the cache.
const UpdatesDir = "updates"

func (n *Node) self() updates.Self { return updates.SelfOf(n.env.Build, n.env.Build.Version != "") }

func (n *Node) lifecycleDir() lifecycle.Dir {
	return n.env.DataDir.lifecycle(n.cfg.Timings.Backups.WindowsRetry)
}

func (n *Node) stateFile() updates.StateFile {
	return updates.NewStateFile(filepath.Join(n.env.DataDir.Path(), UpdatesDir, "state.json"), n.cfg.Timings.Updates.WindowsRetry)
}

// swapForUpdate stops the Node so its last stop but the log's and the
// lock's swaps the program files.
func (n *Node) swapForUpdate(plan updates.Swap) error {
	n.pendingSwap.Store(&plan)
	return n.Restart()
}

// swapOnStop runs with every subsystem stopped, the log open and the data
// dir lock held.
func (n *Node) swapOnStop(ctx context.Context) error {
	plan := n.pendingSwap.Load()
	if plan == nil {
		return nil
	}
	return updates.SwapFiles(ctx, n.lifecycleDir(), *plan, n.env.Test.beforeUpdateStep)
}
