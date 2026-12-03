package node

import (
	"context"
	"reflect"
	"testing"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestAChangeIsRecordedOnceInHistory: each start that finds the change's
// History pending records it once, whatever restarts follow, and its row
// names both machines and the Admin.
func TestAChangeIsRecordedOnceInHistory(t *testing.T) {
	const id = "00112233445566778899aabbccddeeff"
	home, nas := role.NodeID{UUID: storage.NewUUID()}, role.NodeID{UUID: storage.NewUUID()}
	type write = func(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder) error
	changed := func(ctx context.Context, tx *storage.Tx[storage.Library], _ entry.Recorder) error {
		_, err := nodes.HandoverWrite(ctx, tx, nodes.HandoverFacts{ID: id, Generation: 1, Self: nas, Redirector: home, By: "Jackson"})
		return err
	}
	announce := func(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder) error {
		_, err := announceWrite(ctx, tx, rec, nas)
		return err
	}
	release := func(reason lifecycle.Reason, refusal, by string) write {
		op := &lifecycle.Handover{ID: id, Peer: lifecycle.Peer{NodeID: nas.String(), Name: "nas"}, Send: &lifecycle.Send{
			Stage: lifecycle.SendAborted, Self: home.String(), Reason: reason, Refusal: refusal, EndedBy: by,
		}}
		if reason == lifecycle.ReasonAbandoned {
			op.Send.Stage = lifecycle.SendAbandoned
		}
		return func(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder) error {
			return releaseIn(ctx, tx, rec, op)
		}
	}
	failed := func(reason lifecycle.Reason, refusal, by string) []write {
		return []write{release(reason, refusal, by), release(reason, refusal, by)}
	}
	for _, tc := range []struct {
		name string
		// writes run in order, each its own Write, as starts in a row do.
		writes  []write
		changed []handover.Changed
		failed  []handover.Failed
	}{
		{name: "no change", writes: []write{announce}},
		{name: "changed", writes: []write{changed, announce, announce}, changed: []handover.Changed{{By: "Jackson", From: "home", To: "nas"}}},
		{name: "canceled", writes: failed(lifecycle.ReasonCanceled, "", "Jackson"), failed: []handover.Failed{{From: "home", To: "nas", By: "Jackson", Reason: lifecycle.ReasonCanceled}}},
		{name: "stalled", writes: failed(lifecycle.ReasonStalled, "", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonStalled}}},
		{name: "backup-failed", writes: failed(lifecycle.ReasonBackupFailed, "", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonBackupFailed}}},
		{name: "refused-space", writes: failed(lifecycle.ReasonReceiverRefused, "space", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonReceiverRefused, Refusal: "space"}}},
		{name: "refused-busy", writes: failed(lifecycle.ReasonReceiverRefused, "busy", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonReceiverRefused, Refusal: "busy"}}},
		{name: "refused-version", writes: failed(lifecycle.ReasonReceiverRefused, "version", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonReceiverRefused, Refusal: "version"}}},
		{name: "receiver-restarted", writes: failed(lifecycle.ReasonReceiverRestarted, "", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonReceiverRestarted}}},
		{name: "staging-failed", writes: failed(lifecycle.ReasonStagingFailed, "", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonStagingFailed}}},
		{name: "crashed", writes: failed(lifecycle.ReasonCrashed, "", ""), failed: []handover.Failed{{From: "home", To: "nas", Reason: lifecycle.ReasonCrashed}}},
		{name: "abandoned", writes: failed(lifecycle.ReasonAbandoned, "", "Jackson"), failed: []handover.Failed{{From: "home", To: "nas", By: "Jackson", Reason: lifecycle.ReasonAbandoned}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kept := recordedBy(t, home, nas, tc.writes)
			gotChanged, gotFailed := entrytest.Of(kept, handover.ChangedRow), entrytest.Of(kept, handover.FailedRow)
			if !reflect.DeepEqual(gotChanged, tc.changed) || !reflect.DeepEqual(gotFailed, tc.failed) {
				t.Fatalf("recorded Controller changed %+v and didn't finish %+v, want %+v and %+v", gotChanged, gotFailed, tc.changed, tc.failed)
			}
			for _, f := range gotChanged {
				entrytest.Stored(t, handover.ChangedRow, f, "testdata/handover-history", tc.name, f.By, f.From, f.To, "/settings/backups")
			}
			for _, f := range gotFailed {
				entrytest.Stored(t, handover.FailedRow, f, "testdata/handover-history", tc.name, f.From, f.To, f.By)
			}
		})
	}
}

// recordedBy runs each of writes in its own Write on a library pairing home
// and nas, and keeps what they record.
func recordedBy(t *testing.T, home, nas role.NodeID, writes []func(context.Context, *storage.Tx[storage.Library], entry.Recorder) error) *entrytest.Recorder {
	t.Helper()
	lib := storagetest.Library(t, nodes.Schema(), role.LibrarySchema())
	rec, kept := entrytest.New("handover", handover.Entries())
	err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := nodestest.Insert(ctx, tx, home, "home"); err != nil {
			return err
		}
		return nodestest.Insert(ctx, tx, nas, "nas")
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range writes {
		if err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error { return w(ctx, tx, rec) }); err != nil {
			t.Fatal(err)
		}
	}
	return kept
}
