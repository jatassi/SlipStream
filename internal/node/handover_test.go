package node

import (
	"crypto/ed25519"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

// resumed is what a start's resume leaves on disk at each stage, from
// design.md walk 11: the record's stage after it ("" once it finished),
// the files it leaves and the files it deletes.
type resumed struct {
	stage   string
	reason  lifecycle.Reason
	worker  bool
	present []string
	absent  []string
}

var (
	heldLibrary = []string{"library.db", "library.db-wal", "library.key", "backup.key", "backups.json"}
	restored    = []string{"library.db.restore", "library.key.restore", "backup.key.restore", "backups.json.restore"}
	aside       = "pairing.json.pre-handover"
)

var resumes = map[[2]string]resumed{
	{"sender", "pausing"}:         {stage: "freezing", present: heldLibrary},
	{"sender", "freezing"}:        {stage: "aborted", reason: lifecycle.ReasonCrashed, present: heldLibrary},
	{"sender", "shipping"}:        {stage: "aborted", reason: lifecycle.ReasonCrashed, present: heldLibrary},
	{"sender", "committed"}:       {stage: "committed", present: heldLibrary},
	{"sender", "stepping-down"}:   {worker: true, absent: slices.Concat(heldLibrary, []string{"library.snapshot.db", "artwork"})},
	{"sender", "aborted"}:         {stage: "aborted", reason: lifecycle.ReasonCanceled, present: heldLibrary},
	{"sender", "abandoned"}:       {stage: "abandoned", reason: lifecycle.ReasonAbandoned, present: heldLibrary},
	{"receiver", "receiving"}:     {worker: true, absent: restored},
	{"receiver", "staged"}:        {stage: "staged", worker: true, present: restored},
	{"receiver", "swapping"}:      {stage: "swapping", present: []string{"library.db", "library.key", aside}, absent: slices.Concat(restored, []string{"pairing.json"})},
	{"receiver", "swapped"}:       {stage: "swapped", present: []string{"library.db", aside}},
	{"receiver", "going"}:         {present: []string{"library.db"}, absent: []string{aside}},
	{"receiver", "swapping-back"}: {worker: true, absent: slices.Concat(heldLibrary, restored, []string{aside, "library.db.pre-restore"})},
}

// isResumeStep is a step the resume takes before library.db opens; the
// rest are the runners', which the sim tier crashes.
var isResumeStep = map[string]bool{
	"restarted": true, "pairing": true, "wipe": true, "snapshot": true, "artwork": true, "leftovers": true,
	"swap": true, "aside-pairing": true, "drop-aside": true, "restore-pairing": true, "aside": true, "finish": true,
}

func TestAHandoverResumesAtEveryStage(t *testing.T) {
	for _, point := range handover.CrashPoints() {
		if !isResumeStep[point.Do] {
			continue
		}
		t.Run(point.Side+"/"+point.Stage+"/"+point.Do, func(t *testing.T) {
			want, ok := resumes[[2]string{point.Side, point.Stage}]
			if !ok {
				t.Fatalf("no resume outcome for %s at %s", point.Side, point.Stage)
			}
			env, _ := testEnv(t)
			n := &Node{env: env}
			d := env.DataDir.lifecycle(0)
			seedHandover(t, d, point.Side, point.Stage)
			n.env.Test.BeforeHandoverStep = func(s handover.Step) error {
				if s == point {
					return errCrash
				}
				return nil
			}
			if err := n.resumeHandover(d, readHandover(t, d)); !errors.Is(err, errCrash) {
				t.Fatalf("a resume crashed before %+v = %v", point, err)
			}
			n.env.Test.BeforeHandoverStep = nil
			if err := n.resumeHandover(d, readHandover(t, d)); err != nil {
				t.Fatalf("the resume after the crash = %v", err)
			}
			assertResumed(t, d, want)
		})
	}
}

func assertResumed(t *testing.T, d lifecycle.Dir, want resumed) {
	t.Helper()
	op, ok, err := d.Read()
	if err != nil {
		t.Fatal(err)
	}
	switch h, _ := op.(*lifecycle.Handover); {
	case want.stage == "" && ok:
		t.Errorf("the record stands at %+v, want it finished", op)
	case want.stage != "" && !ok:
		t.Errorf("the record finished, want it at %s", want.stage)
	case want.stage != "" && h.Send != nil && (string(h.Send.Stage) != want.stage || h.Send.Reason != want.reason):
		t.Errorf("the record is at %s for %q, want %s for %q", h.Send.Stage, h.Send.Reason, want.stage, want.reason)
	case want.stage != "" && h.Receive != nil && string(h.Receive.Stage) != want.stage:
		t.Errorf("the record is at %s, want %s", h.Receive.Stage, want.stage)
	}
	if worker, err := pairing.IsWorker(d.Path); err != nil || worker != want.worker {
		t.Errorf("IsWorker = %t, %v; want %t", worker, err, want.worker)
	}
	for _, name := range want.present {
		if !exists(filepath.Join(d.Path, name)) {
			t.Errorf("%s is gone, want it kept", name)
		}
	}
	for _, name := range want.absent {
		if exists(filepath.Join(d.Path, name)) {
			t.Errorf("%s is still there, want it deleted", name)
		}
	}
}

func readHandover(t *testing.T, d lifecycle.Dir) *lifecycle.Handover {
	t.Helper()
	op, ok, err := d.Read()
	if err != nil || !ok {
		t.Fatalf("read the record: %v, %t", err, ok)
	}
	h, ok := op.(*lifecycle.Handover)
	if !ok {
		t.Fatalf("the record is %T, want a handover", op)
	}
	return h
}

// seedHandover writes the record at stage and the files the machine holds
// there: home its library, nas its staged files, then the swapped-in
// library with pairing set aside.
func seedHandover(t *testing.T, d lifecycle.Dir, side, stage string) {
	t.Helper()
	home, nas := testKey(t), testKey(t)
	op := &lifecycle.Handover{ID: "0123456789abcdef0123456789abcdef", At: time.Unix(1_700_000_000, 0)}
	commit := &lifecycle.Commit{Notice: []byte("notice"), Signature: []byte("signature"), Generation: 1}
	put := func(names ...string) {
		for _, name := range names {
			writeFile(t, filepath.Join(d.Path, name), name)
		}
	}
	if side == "sender" {
		op.Peer = lifecycle.Peer{NodeID: storage.NewUUID().String(), Key: nas[:], Name: "nas", Addresses: []string{"192.0.2.2:7443"}}
		op.Send = &lifecycle.Send{Stage: lifecycle.SendStage(stage), By: "Ada", Self: storage.NewUUID().String()}
		switch op.Send.Stage {
		case lifecycle.SendCommitted, lifecycle.SendSteppingDown:
			op.Send.Commit = commit
		case lifecycle.SendAborted:
			op.Send.Commit, op.Send.Reason = commit, lifecycle.ReasonCanceled
		case lifecycle.SendAbandoned:
			op.Send.Commit, op.Send.Reason = commit, lifecycle.ReasonAbandoned
		case lifecycle.SendPausing, lifecycle.SendFreezing, lifecycle.SendShipping:
		}
		put(heldLibrary...)
		if err := os.Mkdir(filepath.Join(d.Path, "artwork"), 0o700); err != nil {
			t.Fatal(err)
		}
		put("library.snapshot.db", filepath.Join("artwork", "poster"))
	} else {
		op.Peer = lifecycle.Peer{NodeID: storage.NewUUID().String(), Key: home[:], Name: "home"}
		op.Receive = &lifecycle.Receive{Stage: lifecycle.ReceiveStage(stage), From: "/backups", Size: 1}
		switch op.Receive.Stage {
		case lifecycle.ReceiveReceiving, lifecycle.ReceiveStaged:
			put(restored...)
			seedWorker(t, d.Path, home)
		case lifecycle.ReceiveSwapping:
			op.Receive.Generation = 1
			put(restored...)
			seedWorker(t, d.Path, home)
		case lifecycle.ReceiveSwapped, lifecycle.ReceiveGoing, lifecycle.ReceiveSwappingBack:
			op.Receive.Generation = 1
			put(heldLibrary...)
			put("library.db.pre-restore", "library.db.restore")
			seedWorker(t, d.Path, home)
			if err := os.Rename(filepath.Join(d.Path, "pairing.json"), filepath.Join(d.Path, aside)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := d.Begin(op); err != nil {
		t.Fatal(err)
	}
}

func seedWorker(t *testing.T, dir string, controller link.Key) {
	t.Helper()
	err := pairing.WriteStepDown(dir, pairing.StepDown{
		Self: role.NodeID{UUID: storage.NewUUID()}, Controller: link.Target{Key: controller, Addresses: testAddresses(t)}, Name: "home", PairedAt: time.Unix(1_700_000_000, 0),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func testKey(t *testing.T) link.Key {
	t.Helper()
	pub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	k, err := link.KeyFromBytes(pub)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func testAddresses(t *testing.T) link.Addresses {
	t.Helper()
	a, err := link.ParseAddresses([]netip.AddrPort{netip.MustParseAddrPort("192.0.2.1:7443")})
	if err != nil {
		t.Fatal(err)
	}
	return a
}
