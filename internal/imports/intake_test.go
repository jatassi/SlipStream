package imports

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/nodes"
	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/scanning"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/works"
)

var intakeChanged = live.AdminEvent[struct{}]("test.intake")

// intake is an Intake that holds while held, keeps carried until a
// carried-only comparison ends, and sends each hold it reads to polled.
type intake struct {
	held   atomic.Bool
	polled chan bool

	mu       sync.Mutex
	carried  Carried
	compared []roots.ID
}

func (in *intake) Held(context.Context, storage.Reader[file]) (bool, error) {
	held := in.held.Load()
	if in.polled != nil {
		in.polled <- held
	}
	return held, nil
}

func (in *intake) Carried(context.Context, storage.Reader[file], roots.ID) (Carried, error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.carried, nil
}

func (in *intake) Compared(_ context.Context, _ *storage.Tx[file], root roots.ID) error {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.carried = Carried{}
	in.compared = append(in.compared, root)
	return nil
}

func (in *intake) Events() []live.Event { return []live.Event{intakeChanged} }

// keyedFacet hints a one-word folder name as the key of the record it
// holds, so a stocked record's folder is one the scan is sure of, and any
// other name as a title.
type keyedFacet struct{ shelfFacet }

func (keyedFacet) Hint(name string) scanning.Hint {
	if strings.Contains(name, " ") {
		return scanning.Hint{Title: name}
	}
	return scanning.Hint{Title: name, Key: works.Key(name)}
}

// readyRoot is Storage facts reporting root Ready at its place.
type readyRoot struct{ root roots.Root }

func (readyRoot) Touch(...role.NodeID) {}

func (s readyRoot) Facts(role.NodeID) (*storagev1.Facts, bool) {
	return &storagev1.Facts{Roots: []*storagev1.RootFacts{{Id: s.root.ID.Bytes(), Place: s.root.Place, State: storagev1.RootState_ROOT_STATE_READY}}}, true
}

// diskProber reads every root file as w.probe.
type diskProber struct{ w *world }

func (p diskProber) Probe(context.Context, string) (media.Record, error) { return p.w.probe, nil }

// scanning is w over a Store that holds w's root, reported Ready, scanned
// with in as its Intake and folders hinted by keyedFacet.
func (w *world) scanning(t *testing.T, in Intake) {
	t.Helper()
	w.cfg.Roots = rootstest.HeldOn(t, w.lib, w.node, rootstest.On{Prober: diskProber{w}, Tune: func(cfg *roots.Config) {
		cfg.Names, cfg.Describe, cfg.Storage = w.names, w.works.Describe, readyRoot{w.root}
		w.cfg.Remote = cfg.Remote
	}}, contenttypetest.ID)
	w.disk.Disk = w.cfg.Roots
	w.cfg.Facets = map[works.TypeID]scanning.Facet{contenttypetest.ID: keyedFacet{}}
	w.cfg.Intake = in
	w.im = w.newImports(w.cfg)
}

// scan runs the root's unit of Library scan.
func (w *world) scan(t *testing.T) error {
	t.Helper()
	return w.im.unit(t.Context(), tasks.Unit{Key: unitKey(w.root.ID)}, &tasks.Progress{})
}

// keys is the key of every library Work.
func (w *world) keys(t *testing.T) []works.Key {
	t.Helper()
	var out []works.Key
	err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[file]) error {
		all, err := works.Summaries(ctx, r)
		for _, s := range all {
			out = append(out, s.Key)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(out)
	return out
}

func TestAHeldLibraryScanSkipsOwnedAndReadsNothing(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	in := &intake{}
	in.held.Store(true)
	w.scanning(t, in)
	write(t, w.root.Path, "w1/Clip 1.mkv")
	w.stock("w1")

	err := w.scan(t)
	if skip, ok := errors.AsType[*tasks.SkipError](err); !ok || *skip != (tasks.SkipError{Cause: heldSkip, Owned: true}) {
		t.Fatalf("a held scan ends %v, want the owned skip %q", err, heldSkip)
	}
	if keys, pending := w.keys(t), w.entries(t, false); len(keys) != 0 || len(pending) != 0 {
		t.Errorf("a held scan left Works %v and Pending imports %v, want none", keys, pending)
	}
	lines, err := w.im.Lines(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if l := lines[w.root.ID]; !l.Held || l.Summary != heldSkip {
		t.Errorf("the held root's line is %+v, want held with %q", l, heldSkip)
	}
}

func TestTheHoldsEndStartsTheFirstScanOfEachReadyRoot(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	in := &intake{polled: make(chan bool, 1)}
	in.held.Store(true)
	w.scanning(t, in)
	hub := live.NewHub([]live.Event{roots.ChangedEvent, nodes.ChangedEvent, intakeChanged})
	t.Cleanup(hub.Close)
	started := make(chan tasks.Start, 1)
	w.cfg.Hub = hub
	w.cfg.Start = func(_ context.Context, st tasks.Start) (tasks.Started, error) {
		started <- st
		return tasks.Started{Run: 1}, nil
	}
	im := w.newImports(w.cfg)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- im.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})

	if held := receive(t, in.polled, "the first pass's hold"); !held {
		t.Fatal("the first pass read no hold")
	}
	select {
	case st := <-started:
		t.Fatalf("a held pass started %+v, want nothing", st)
	default:
	}
	in.held.Store(false)
	intakeChanged.Bind(hub).Publish(ctx, struct{}{})
	receive(t, in.polled, "the hold after the Intake's event")
	st := receive(t, started, "the first scan")
	if want := []tasks.UnitKey{unitKey(w.root.ID)}; !slices.Equal(st.Units, want) || st.Task != TaskID {
		t.Errorf("the hold's end started %+v, want %s's unit of Library scan", st, w.root.ID)
	}
}

func receive[T any](t *testing.T, c <-chan T, what string) T {
	t.Helper()
	select {
	case v := <-c:
		return v
	case <-time.After(10 * time.Second):
		t.Fatalf("no %s", what)
		panic("unreachable")
	}
}

// waits is folder's Pending imports entry as "reason suggestion", the
// suggestion's key or "-" when it has none, "" when no entry lists it.
func (w *world) waits(t *testing.T, folder string) string {
	t.Helper()
	e := w.at(t, folder)
	if e == nil {
		return ""
	}
	suggestion := "-"
	if e.Suggestion != nil && e.Suggestion.Confident {
		suggestion = "sure " + string(e.Suggestion.Key)
	} else if e.Suggestion != nil {
		suggestion = string(e.Suggestion.Key)
	}
	return string(e.waiting()[0].Scan().Code) + " " + suggestion
}

func TestACarriedOnlyComparisonAdoptsNothingAndJoinsEachExpectedFolder(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		only bool
		// keys are the library's Works after the scan; brought is what
		// w1's folder joined; stray is how w2's folder waits, "" for not.
		keys     []works.Key
		brought  []string
		renamed  string
		stray    string
		compared int
	}{
		{"carried-only", true, []works.Key{"w1"}, []string{"Old Name/Clip 1.mkv"}, "", "not_brought_in sure w2", 1},
		{"compared before", false, []works.Key{"w1", "w2"}, nil, "no_match -", "", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w1 := w.add(t, "w1", w.root.ID)
			w.stock("w2")
			in := &intake{carried: Carried{Only: tt.only, Folders: map[string]works.WorkID{"Old Name": w1.ID}}}
			w.scanning(t, in)
			write(t, w.root.Path, "Old Name/Clip 1.mkv", "w2/Clip 1.mkv")

			want := carriedScan{keys: tt.keys, brought: tt.brought, renamed: tt.renamed, stray: tt.stray}
			if err := w.scan(t); err != nil {
				t.Fatal(err)
			}
			if got := w.carriedScan(t, w1.ID); !got.equal(want) {
				t.Errorf("after the scan %+v, want %+v", got, want)
			}
			if len(in.compared) != tt.compared {
				t.Errorf("the scan ended %d carried-only comparisons, want %d", len(in.compared), tt.compared)
			}

			write(t, w.root.Path, "w2/Clip 2.mkv")
			if err := w.scan(t); err != nil {
				t.Fatal(err)
			}
			if got := w.carriedScan(t, w1.ID); !got.equal(want) {
				t.Errorf("after the next scan %+v, want %+v", got, want)
			}
		})
	}
}

// carriedScan is what a scan left of TestACarriedOnlyComparison's library:
// its Works, the files w1's folder joined, and how w1's folder and the
// stray w2 folder wait.
type carriedScan struct {
	keys    []works.Key
	brought []string
	renamed string
	stray   string
}

func (w *world) carriedScan(t *testing.T, w1 works.WorkID) carriedScan {
	t.Helper()
	return carriedScan{keys: w.keys(t), brought: w.filesOf(t, w1), renamed: w.waits(t, "Old Name"), stray: w.waits(t, "w2")}
}

func (c carriedScan) equal(o carriedScan) bool {
	return slices.Equal(c.keys, o.keys) && slices.Equal(c.brought, o.brought) && c.renamed == o.renamed && c.stray == o.stray
}
