package handover_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

const stall = time.Minute

// links is a Link with no peers: every key is Down and nothing changes.
type links struct{}

func (links) Keep(link.Target)                             {}
func (links) Drop(link.Key)                                {}
func (links) State(link.Key) link.State                    { return link.Down{} }
func (links) Subscribe(context.Context) <-chan link.Change { return make(chan link.Change) }

// receiving is a Worker's Receiver over a fake stager that writes the
// .restore file the real one would, and keeps the bytes it read.
type receiving struct {
	svc   *handover.Service
	recv  *handover.Receiver
	dir   lifecycle.Dir
	read  bytes.Buffer
	homes []backups.HandoverHome
	free  int64
}

func newReceiving(t *testing.T) *receiving {
	t.Helper()
	w := &receiving{dir: lifecycle.Dir{Path: t.TempDir()}, free: 1 << 30}
	w.svc = handover.New(handover.Config{
		Dir:     w.dir,
		Self:    role.NodeID{UUID: storage.NewUUID()},
		Link:    links{},
		Restart: func() error { return nil },
		Clock:   time.Now,
		Timings: handover.Timings{Stall: stall, AbandonAfter: 30 * time.Minute},
		Redial:  func(int) time.Duration { return time.Second },
		Version: "2.0.0",
		Peers: handover.Peers{Peer: func() handoverv1connect.HandoverPeerServiceClient {
			return handoverv1connect.UnimplementedHandoverPeerServiceHandler{}
		}},
		Log: slog.New(slog.DiscardHandler),
		Stage: func(_ context.Context, r io.Reader, _ archive.Passphrase) (archive.Opened, error) {
			if err := os.WriteFile(filepath.Join(w.dir.Path, "library.db"+lifecycle.Restored), nil, 0o600); err != nil {
				return archive.Opened{}, fmt.Errorf("stage: %w", err)
			}
			if _, err := io.Copy(&w.read, r); err != nil {
				return archive.Opened{}, fmt.Errorf("stage: %w", err)
			}
			return archive.Opened{}, nil
		},
		Index:  func(h backups.HandoverHome) error { w.homes = append(w.homes, h); return nil },
		Checks: handover.Checks{Free: func(context.Context) (int64, error) { return w.free, nil }},
	})
	w.recv = w.svc.Receiver(nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); _ = w.recv.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	synctest.Wait()
	return w
}

// stage is the handover record's stage, "wipe" for a Wipe, "" when there
// is none.
func (w *receiving) stage(t *testing.T) string {
	t.Helper()
	op, _, err := w.dir.Read()
	if err != nil {
		t.Fatal(err)
	}
	switch op := op.(type) {
	case *lifecycle.Handover:
		return string(op.Receive.Stage)
	case *lifecycle.Wipe:
		return "wipe"
	}
	return ""
}

func (w *receiving) restored(t *testing.T) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(w.dir.Path, "*"+lifecycle.Restored))
	if err != nil {
		t.Fatal(err)
	}
	return files
}

var home = role.NodeID{UUID: storage.NewUUID()}

func begin(id string, size int64, version string) *handoverv1.ShipRequest {
	return &handoverv1.ShipRequest{Id: id, Begin: &handoverv1.ShipBegin{
		Passphrase: "one two three", Size: size, HomeNodeId: home.Bytes(), HomeName: "home", Folder: `D:\Backups`, Version: version,
	}}
}

func chunk(id string, offset int64, data string) *handoverv1.ShipRequest {
	return &handoverv1.ShipRequest{Id: id, Offset: offset, Data: []byte(data)}
}

// done carries the sums of the fake stager's empty Opened, or other ones.
func done(offset int64, match bool) *handoverv1.ShipRequest {
	d := &handoverv1.ShipDone{PlaintextSum: make([]byte, 5*32), CiphertextSum: make([]byte, 32)}
	if !match {
		d.CiphertextSum[0] = 1
	}
	return &handoverv1.ShipRequest{Id: "a", Offset: offset, Done: d}
}

type answer struct {
	received int64
	staged   bool
	code     rpc.Code
	refusal  handoverv1.ShipRefusal
}

func answerOf(res *handoverv1.ShipResponse, err error) answer {
	if err != nil {
		d, _ := rpc.DetailOf[*handoverv1.ShipRefused](err)
		return answer{code: rpc.CodeOf(err), refusal: d.GetReason()}
	}
	return answer{received: res.GetReceived(), staged: res.GetStaged()}
}

func busy(t *testing.T, w *receiving) {
	if err := w.dir.Begin(&lifecycle.Wipe{Stage: lifecycle.Deleting}); err != nil {
		t.Fatal(err)
	}
}

func discard(id string) func(*testing.T, *receiving) {
	return func(t *testing.T, w *receiving) {
		if err := w.recv.Discard(t.Context(), id); err != nil {
			t.Fatal(err)
		}
	}
}

// TestShipIsIdempotentByOffset holds design.md's walk 4 and the Receiver
// table's receiving and staged rows: resends ack, gaps and unknown ids
// fail, ShipBegin refuses when busy, short of space or another version,
// and a Discard, a stall or a removal leaves no .restore file and no
// record.
func TestShipIsIdempotentByOffset(t *testing.T) {
	type call struct {
		req  *handoverv1.ShipRequest
		want answer
	}
	for _, row := range []struct {
		name   string
		before func(*testing.T, *receiving)
		calls  []call
		after  func(*testing.T, *receiving)
		stage  string
		read   string
	}{
		{name: "a whole stream", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("a", 0, "ab"), answer{received: 2}},
			{chunk("a", 2, "cd"), answer{received: 4}},
			{done(4, true), answer{received: 4, staged: true}},
			{done(4, true), answer{received: 4, staged: true}},
		}, stage: "staged", read: "abcd"},
		{name: "a resent ShipBegin and chunk", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("a", 0, "ab"), answer{received: 2}},
			{begin("a", 4, "2.0.0"), answer{received: 2}},
			{chunk("a", 0, "ab"), answer{received: 2}},
			{chunk("a", 2, "cd"), answer{received: 4}},
			{done(4, true), answer{received: 4, staged: true}},
		}, stage: "staged", read: "abcd"},
		{name: "a gap", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("a", 2, "cd"), answer{code: rpc.CodeOutOfRange}},
		}, stage: "receiving"},
		{name: "an unknown id", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("b", 0, "ab"), answer{code: rpc.CodeNotFound, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_UNKNOWN_ID}},
		}, stage: "receiving"},
		{name: "a record of another operation", before: busy, calls: []call{
			{begin("a", 4, "2.0.0"), answer{code: rpc.CodeFailedPrecondition, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_BUSY}},
		}, stage: "wipe"},
		{name: "a second change", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{begin("b", 4, "2.0.0"), answer{code: rpc.CodeFailedPrecondition, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_BUSY}},
		}, stage: "receiving"},
		{name: "less than twice the size free", calls: []call{
			{begin("a", 1<<29+1, "2.0.0"), answer{code: rpc.CodeFailedPrecondition, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_SPACE}},
		}},
		{name: "another version", calls: []call{
			{begin("a", 4, "2.1.0"), answer{code: rpc.CodeFailedPrecondition, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_VERSION}},
		}},
		{name: "sums that differ", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("a", 0, "abcd"), answer{received: 4}},
			{done(4, false), answer{code: rpc.CodeFailedPrecondition, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_STAGING_FAILED}},
			{chunk("a", 4, "ef"), answer{code: rpc.CodeNotFound, refusal: handoverv1.ShipRefusal_SHIP_REFUSAL_UNKNOWN_ID}},
		}},
		{name: "a Discard while receiving", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("a", 0, "ab"), answer{received: 2}},
		}, after: discard("a")},
		{name: "a Discard naming another id", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
		}, after: discard("b"), stage: "receiving"},
		{name: "a Discard when staged", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{done(0, true), answer{staged: true}},
		}, after: discard("a")},
		{name: "a stall", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{chunk("a", 0, "ab"), answer{received: 2}},
		}, after: func(*testing.T, *receiving) {
			time.Sleep(stall + time.Second)
			synctest.Wait()
		}},
		{name: "a removal when staged", calls: []call{
			{begin("a", 4, "2.0.0"), answer{}},
			{done(0, true), answer{staged: true}},
		}, after: func(_ *testing.T, w *receiving) { w.recv.Removed() }},
	} {
		t.Run(row.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				w := newReceiving(t)
				if row.before != nil {
					row.before(t, w)
				}
				for i, c := range row.calls {
					if got := answerOf(w.recv.Ship(t.Context(), c.req)); got != c.want {
						t.Fatalf("call %d answered %+v, want %+v", i, got, c.want)
					}
				}
				if row.after != nil {
					row.after(t, w)
				}
				synctest.Wait()
				w.check(t, row.stage, row.read)
			})
		})
	}
}

// check is the end of a row: the record's stage, the .restore files there
// only while one is receiving or staged, what staging read, and the index
// rewritten for home once staged.
func (w *receiving) check(t *testing.T, stage, read string) {
	t.Helper()
	if got := w.stage(t); got != stage {
		t.Errorf("the record is at %q, want %q", got, stage)
	}
	if files := w.restored(t); (stage == "receiving" || stage == "staged") != (len(files) > 0) {
		t.Errorf("the .restore files are %v at stage %q", files, stage)
	}
	if read != "" && w.read.String() != read {
		t.Errorf("staging read %q, want %q", w.read.String(), read)
	}
	if stage == "staged" {
		want := backups.HandoverHome{Node: home, Folder: `D:\Backups`, Dest: backups.DestinationOf("a")}
		if len(w.homes) != 1 || w.homes[0].At.IsZero() || w.homes[0] != (backups.HandoverHome{Node: want.Node, Folder: want.Folder, Dest: want.Dest, At: w.homes[0].At}) {
			t.Errorf("the index was rewritten for %+v, want one for %+v", w.homes, want)
		}
	}
}
