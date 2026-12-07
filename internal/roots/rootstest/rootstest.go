// Package rootstest gives tests library roots.
package rootstest

import (
	"context"
	"errors"
	"iter"
	"log/slog"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/nodes"
	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1/storagev1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/works"
)

type discard struct{}

func (discard) Publish(context.Context, roots.Changed) {}

type discardVolumes struct{}

func (discardVolumes) Publish(context.Context, roots.VolumesChanged) {}

// Roster is a roster where every Node holds Storage and is in step.
type Roster struct{}

func (Roster) Holds(role.Name, role.NodeID) bool { return true }
func (Roster) InStep(role.NodeID) bool           { return true }

// Unreported is Storage's control half before any Node reported.
type Unreported struct{}

func (Unreported) Touch(...role.NodeID)                       {}
func (Unreported) Facts(role.NodeID) (*storagev1.Facts, bool) { return nil, false }

// Store is one Store on this machine whose roots may not overlap data and
// downloads.
func Store(tb testing.TB, data, downloads string) *storing.Store {
	tb.Helper()
	disk, err := storing.NewOSDisk(data)
	if err != nil {
		tb.Fatal(err)
	}
	scratch := tb.TempDir()
	return storing.NewStore(storing.Config{Disk: disk, Downloads: func() []string { return []string{downloads} }, Scratch: func() string { return scratch }, Timings: storing.Timings{Stat: 10 * time.Second}})
}

// Everywhere reaches store on every Node, for its Storage and its folders.
func Everywhere(cfg *roots.Config, store *storing.Store) {
	cfg.Remote = func(role.NodeID) storagev1connect.StorageServiceHandler { return store }
	cfg.Folders = func(role.NodeID) storagev1connect.FolderServiceHandler { return store }
}

// Config is the roots over lib for types: every Node holds Storage, none
// reported yet, and each reaches one Store on this machine whose data and
// downloads folders are fresh temp folders.
func Config(tb testing.TB, lib *storage.DB[storage.Library], types ...works.TypeID) roots.Config {
	tb.Helper()
	cfg := roots.Config{
		Library:     lib,
		Types:       types,
		Roster:      Roster{},
		Storage:     Unreported{},
		Arrivals:    roots.NewArrivals(),
		Contents:    files.RootContents{},
		Inflight:    Idle{},
		Reconciling: Idle{}.Reconciling,
		Busy:        Idle{}.Busy,
		Rehomed:     Idle{},
		Videos: func(context.Context, storage.Reader[storage.Library]) (media.Videos, error) {
			return media.DefaultVideos, nil
		},
		Changed:  discard{},
		Describe: func(works.TypeID) (works.Description, bool) { return works.Description{}, false },
		Names:    func(context.Context) (map[role.NodeID]nodes.Named, error) { return nil, nil },
		Volumes:  discardVolumes{},
		Cadence:  func() {},
		Log:      slog.New(slog.DiscardHandler),
	}
	Everywhere(&cfg, Store(tb, tb.TempDir(), tb.TempDir()))
	return cfg
}

// Root makes path a root of t on node, the way an Admin does, so it homes
// every rootless Work of t when it is t's first.
func Root(tb testing.TB, lib *storage.DB[storage.Library], node role.NodeID, t works.TypeID, path string) roots.Root {
	tb.Helper()
	svc, err := roots.Open(tb.Context(), Config(tb, lib, t))
	if err != nil {
		tb.Fatal(err)
	}
	v, err := svc.Create(tb.Context(), identity.Admin{}, roots.NewRoot{ContentType: t, Node: node, Path: path})
	if err != nil {
		tb.Fatal(err)
	}
	return v.Root
}

// Held is the roots over lib for types whose every Node reaches one Store
// on this machine, which finds downloads in payloads, holds node's roots
// as lib records them now and has adopted each. Make the roots first.
func Held(tb testing.TB, lib *storage.DB[storage.Library], node role.NodeID, payloads storing.Payloads, types ...works.TypeID) *roots.Roots {
	tb.Helper()
	return held(tb, lib, node, On{Payloads: payloads}, false, types)
}

// Draining is Held while node drains Storage.
func Draining(tb testing.TB, lib *storage.DB[storage.Library], node role.NodeID, payloads storing.Payloads, types ...works.TypeID) *roots.Roots {
	tb.Helper()
	return held(tb, lib, node, On{Payloads: payloads}, true, types)
}

// On is what HeldOn's Store runs on: its disk, the OS disk when nil, its
// download folders, a fresh one when nil, where each file of its clients'
// torrents lies, and what reads a root file's media record. Tune, when
// set, changes the roots' config.
type On struct {
	Disk      storing.Disk
	Prober    media.Prober
	Payloads  storing.Payloads
	Downloads []string
	Torrents  []string
	Tune      func(*roots.Config)
}

// HeldOn is Held on a Store set up as on says.
func HeldOn(tb testing.TB, lib *storage.DB[storage.Library], node role.NodeID, on On, types ...works.TypeID) *roots.Roots {
	tb.Helper()
	return held(tb, lib, node, on, false, types)
}

func held(tb testing.TB, lib *storage.DB[storage.Library], node role.NodeID, on On, draining bool, types []works.TypeID) *roots.Roots {
	tb.Helper()
	if on.Disk == nil {
		disk, err := storing.NewOSDisk(tb.TempDir())
		if err != nil {
			tb.Fatal(err)
		}
		on.Disk = disk
	}
	if on.Downloads == nil {
		on.Downloads = []string{tb.TempDir()}
	}
	scratch := tb.TempDir()
	store := storing.NewStore(storing.Config{
		Disk: on.Disk, Prober: on.Prober, Payloads: on.Payloads, Downloads: func() []string { return on.Downloads }, Torrents: func() []string { return on.Torrents },
		Scratch: func() string { return scratch },
		Timings: storing.Timings{Stat: 10 * time.Second},
	})
	var intent *storagev1.Intent
	err := lib.Read(tb.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		intent, err = roots.StorageIntent(files.RootContents{})(ctx, r, node)
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	h := &holder{intent: intent, draining: draining, facts: make(chan *storagev1.Facts, 1)}
	ctx, cancel := context.WithCancel(context.WithoutCancel(tb.Context()))
	done := make(chan error, 1)
	go func() { done <- store.Run(ctx, h) }()
	tb.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			tb.Errorf("the Store's run = %v", err)
		}
	})
	for _, rf := range (<-h.facts).GetRoots() {
		if rf.GetState() != storagev1.RootState_ROOT_STATE_READY {
			tb.Fatalf("the Store finds a root %s: %s", rf.GetState(), rf.GetDetail())
		}
	}
	cfg := Config(tb, lib, types...)
	Everywhere(&cfg, store)
	if on.Tune != nil {
		on.Tune(&cfg)
	}
	svc, err := roots.Open(tb.Context(), cfg)
	if err != nil {
		tb.Fatal(err)
	}
	return svc
}

type holder struct {
	intent   *storagev1.Intent
	draining bool
	facts    chan *storagev1.Facts
}

func (h *holder) Intent(ctx context.Context) iter.Seq[role.Snapshot[*storagev1.Intent]] {
	return func(yield func(role.Snapshot[*storagev1.Intent]) bool) {
		if yield(role.Snapshot[*storagev1.Intent]{Intent: h.intent, Standing: role.Live, Draining: h.draining}) {
			<-ctx.Done()
		}
	}
}

func (h *holder) SetFacts(f *storagev1.Facts) {
	select {
	case <-h.facts:
	default:
	}
	h.facts <- f
}

func (h *holder) Report(context.Context, *storage.Tx[storage.Local], *storagev1.Result) error {
	return errors.New("storage reports by facts")
}

// Idle is roots.Inflight with nothing in flight.
type Idle struct{}

func (Idle) Into(context.Context, storage.Reader[storage.Library], roots.ID, []works.WorkID) (int64, error) {
	return 0, nil
}

func (Idle) Release(context.Context, *storage.Tx[storage.Library], roots.ID) error { return nil }

func (Idle) Busy(context.Context, storage.Reader[storage.Library], roots.ID) (roots.Busy, error) {
	return roots.Busy{}, nil
}

func (Idle) Reconciling(context.Context, storage.Reader[storage.Library]) (bool, error) {
	return false, nil
}

func (Idle) Rehomed(context.Context, *storage.Tx[storage.Library], roots.ID) error { return nil }
