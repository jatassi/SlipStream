package conversions

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/conversions/internal/plan"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/nodes"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1/convertingv1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// controller is the life world with a reconciler: a roster the test
// sets, each Node's facts, a Converting client that records the test
// runs it is asked, and Media Servers that transcode on cue.
type controller struct {
	*life
	mu      sync.Mutex
	holding []role.NodeID
	lapsed  map[role.NodeID]bool
	facts   map[role.NodeID]*cv1.Facts
	asked   []string
	playing map[role.NodeID]bool
}

var (
	sigA = strings.Repeat("a", 64)
	sigB = strings.Repeat("b", 64)
)

func newController(t *testing.T) *controller {
	t.Helper()
	w := &controller{life: newLife(t), lapsed: map[role.NodeID]bool{}, facts: map[role.NodeID]*cv1.Facts{}, playing: map[role.NodeID]bool{}}
	ctl := converting.Def.Serve(w.c.Derive, w.c.Apply)
	role.NewControls(role.ControlsConfig{Library: w.lib}, ctl)
	cfg := &w.c.cfg
	cfg.Control = func() *role.Control[*cv1.Intent, *cv1.Facts, *cv1.Result] { return ctl }
	cfg.Converting = func(n role.NodeID) convertingv1connect.ConvertingServiceClient { return tested{w, n} }
	cfg.TranscodingOn = func(_ context.Context, _ storage.Reader[storage.Library], n role.NodeID) ([]mediaservers.Transcoding, error) {
		w.mu.Lock()
		defer w.mu.Unlock()
		return []mediaservers.Transcoding{{Name: "Living room Plex", Known: true, Now: w.playing[n]}}, nil
	}
	w.c.roster = w.roster
	return w
}

// hold gives ns the Converting Role, each with a scratch volume and
// signature sigA.
func (w *controller) hold(ns ...role.NodeID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.holding = ns
	for _, n := range ns {
		w.facts[n] = &cv1.Facts{Signature: sigA, Scratch: &cv1.Volume{Id: "v", Free: 1 << 50, Total: 1 << 50}}
	}
}

func (w *controller) roster() roster {
	return roster{holders: w, facts: func(n role.NodeID) (*cv1.Facts, bool) {
		w.mu.Lock()
		defer w.mu.Unlock()
		f, ok := w.facts[n]
		return f, ok
	}}
}

func (w *controller) Holds(n nodes.ID) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Contains(w.holding, n)
}
func (w *controller) May(n nodes.ID) bool    { return w.Holds(n) && !w.Lapsed(n) }
func (w *controller) Lapsed(n nodes.ID) bool { w.mu.Lock(); defer w.mu.Unlock(); return w.lapsed[n] }
func (w *controller) Away(n nodes.ID) (nodes.Absence, bool) {
	return nodes.Absence{Lapsed: true}, w.Lapsed(n)
}
func (w *controller) WrittenOff(nodes.ID) bool { return false }
func (w *controller) Serving() []nodes.ID {
	w.mu.Lock()
	defer w.mu.Unlock()
	return slices.Clone(w.holding)
}

func (w *controller) pass(t *testing.T) {
	t.Helper()
	if _, err := w.c.pass(t.Context(), w.roster()); err != nil {
		t.Fatal(err)
	}
	w.c.rec.tests.Wait()
}

// proveAt gives node a proof of the world's key under sig.
func (w *controller) proveAt(t *testing.T, node role.NodeID, sig string, pauses bool) {
	t.Helper()
	k := encode.Key{Shape: w.settings.Shape(), Class: encode.ClassOf(w.media)}
	w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		speed := 4.0
		return db.New(tx).UpsertProof(ctx, db.UpsertProofParams{NodeID: node, Signature: sig, Shape: k.Shape.String(), Class: string(k.Class),
			Path: "hardware", Api: "qsv", Speed: &speed, Pauses: pauses, ProvenAt: storage.FromTime(w.now.Add(-time.Hour))})
	})
}

func (w *controller) proofs(t *testing.T, node role.NodeID) []string {
	t.Helper()
	var out []string
	err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		ps, err := db.New(r).ListProofsOf(ctx, node)
		for _, p := range ps {
			out = append(out, p.Signature)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// tested is the Converting client of one Node: it records each test run
// it is asked and fails it.
type tested struct {
	w    *controller
	node role.NodeID
}

func (c tested) Test(_ context.Context, r *cv1.TestRequest) (*cv1.TestResponse, error) {
	c.w.mu.Lock()
	defer c.w.mu.Unlock()
	c.w.asked = append(c.w.asked, c.node.String()+" "+cmp.Or(r.GetStep(), r.GetClass()))
	return nil, context.Canceled
}

func TestPlacementPlacesAtMostAtOnceAndOneSourcesPerNode(t *testing.T) {
	for _, atOnce := range []int{1, 3} {
		w := newController(t)
		w.hold(w.attic, w.den)
		for _, n := range []role.NodeID{w.attic, w.den} {
			w.proveAt(t, n, sigA, true)
			if _, err := w.c.SetNodeSettings(t.Context(), n, NodeSettings{AtOnce: &atOnce, Processor: true}); err != nil {
				t.Fatal(err)
			}
		}
		var rows []Row
		for range 12 {
			rows = append(rows, w.seed(t, seed{Stage: StageQueued}))
		}
		w.pass(t)
		w.pass(t)
		on := map[role.NodeID]int{}
		for _, r := range rows {
			if got := w.read(t, r.ID); got.Node != nil {
				on[*got.Node]++
			}
		}
		for _, n := range []role.NodeID{w.attic, w.den} {
			if on[n] != atOnce+1 {
				t.Errorf("at once %d: %d placed on a Node, want %d", atOnce, on[n], atOnce+1)
			}
		}
	}
}

func TestACauseOpensOnceForManyRowsAndAgainOnlyAfterItCloses(t *testing.T) {
	w := newController(t)
	opened := func() int { return len(entrytest.Of(w.history, NoNodeCanConvert)) }
	for range 3 {
		w.seed(t, seed{Stage: StageQueued})
	}
	steps := []struct {
		name string
		do   func()
		want int
	}{
		{"no Node has the Role", func() {}, 1},
		{"it stays open", func() { w.seed(t, seed{Stage: StageQueued}) }, 1},
		{"a Node takes the Role and the cause closes", func() { w.hold(w.attic); w.proveAt(t, w.attic, sigA, true) }, 1},
		{"the Role goes and it opens again", func() { w.hold(); w.seed(t, seed{Stage: StageQueued}) }, 2},
	}
	for _, s := range steps {
		s.do()
		w.pass(t)
		if got := opened(); got != s.want {
			t.Fatalf("%s: No Node can convert recorded %d times, want %d", s.name, got, s.want)
		}
	}
}

// TestAFailedProfile7TestRunSaysWhatToDo: a Profile 7 adjustment no Node
// can run records No Node can convert, naming the one Node whose test run
// failed: install MKVToolNix there when the run found no mkvmerge, else
// rerun its test runs.
func TestAFailedProfile7TestRunSaysWhatToDo(t *testing.T) {
	for _, c := range []struct {
		name, err, want string
	}{
		{"no mkvmerge", converting.MKVMergeMissing, "Install MKVToolNix on Attic"},
		{"dovi_tool failed", "dovi_tool exited with code 1.", "Rerun the test runs on Attic"},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newController(t)
			w.hold(w.attic)
			w.proveStep(t, w.attic)
			shape, class := dv7Key.Stored()
			w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				return db.New(tx).UpsertProof(ctx, db.UpsertProofParams{NodeID: w.attic, Signature: sigB, Shape: shape, Class: class,
					Path: "copy", FailedAt: storage.FromTime(w.now), Error: &c.err})
			})
			steps := stereo()
			steps.DV7To81 = true
			adj := w.adjustment(t, w.stepsTarget(t, "2160p HDR", steps), seed{Stage: StageQueued})
			w.files.mu.Lock()
			f := w.files.at[*adj.SourceFile]
			f.Media.DolbyVision = &media.DolbyVision{Profile: 7, Compatibility: 6}
			w.files.at[*adj.SourceFile] = f
			w.files.mu.Unlock()
			w.pass(t)
			got := entrytest.Of(w.history, NoNodeCanConvert)
			if len(got) != 1 || !strings.Contains(got[0].Words, c.want) {
				t.Errorf("No Node can convert = %+v, want one saying %q", got, c.want)
			}
		})
	}
}

type heldWorks map[works.WorkID]bool

func (h heldWorks) Holds(context.Context, storage.Reader[storage.Library], []works.WorkID) (map[works.WorkID]bool, error) {
	return h, nil
}

func TestAMoveHoldsAQueuedConversionUntilItSwitches(t *testing.T) {
	w := newController(t)
	w.hold(w.attic)
	w.proveAt(t, w.attic, sigA, true)
	r := w.seed(t, seed{Stage: StageQueued})
	for _, c := range []struct {
		name  string
		held  heldWorks
		stage Stage
	}{
		{"the Move hasn't switched", heldWorks{w.work: true}, StageQueued},
		{"the Move switched", heldWorks{}, StageReady},
	} {
		w.c.cfg.Moves = c.held
		w.pass(t)
		if got := w.read(t, r.ID).Stage; got != c.stage {
			t.Fatalf("%s: the Conversion is %s, want %s", c.name, got, c.stage)
		}
	}
}

// TestTheSnapshotReadsAnAdjustmentsJob: an adjustment's job is its step
// key, its output and work bytes by the spec's rule, the default rate on
// a Node with none measured, and a make row of its source waits on it.
func TestTheSnapshotReadsAnAdjustmentsJob(t *testing.T) {
	dv7 := surround
	dv7.DolbyVision = &media.DolbyVision{Profile: 7, Compatibility: 6}
	convert := stereo()
	convert.DV7To81 = true
	cases := []struct {
		name  string
		steps encode.Steps
		media media.Record
		key   encode.Step
		added int64
		work  int64
	}{
		{name: "a stereo track", steps: stereo(), media: surround, key: encode.StepAdjust, added: 192_000 / 8 * 7200},
		{name: "a Profile 7 conversion", steps: convert, media: dv7, key: encode.StepAdjustDV7, added: 192_000 / 8 * 7200, work: 2 * (40 << 30)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newController(t)
			w.hold(w.attic)
			adj := w.adjustment(t, w.stepsTarget(t, "2160p HDR", c.steps), seed{Stage: StageQueued})
			w.files.mu.Lock()
			f := w.files.at[*adj.SourceFile]
			f.Media = c.media
			w.files.at[*adj.SourceFile] = f
			w.files.mu.Unlock()
			made := w.seed(t, seed{Stage: StageQueued})
			w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				_, err := tx.ExecContext(ctx, `UPDATE conversions_conversion SET source_file_id = ? WHERE id = ?`, adj.SourceFile, made.ID)
				return err
			})
			var s *snap
			err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
				var err error
				s, err = w.c.snapshot(ctx, r, w.roster())
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			j, m := s.Jobs[s.at[adj.ID]], s.Jobs[s.at[made.ID]]
			want := encode.Key{Step: c.key, Class: encode.ClassAny}
			if j.Key != want || j.OutBytes != 40<<30+c.added || j.WorkBytes != c.work || j.Rate != w.c.cfg.Run.AdjustRate || !j.After.IsZero() {
				t.Errorf("adjustment job %v out %d work %d rate %v after %v, want %v out %d work %d rate %v", j.Key, j.OutBytes, j.WorkBytes, j.Rate, j.After,
					want, 40<<30+c.added, c.work, w.c.cfg.Run.AdjustRate)
			}
			if m.After != adj.ID.UUID || m.Rate != 0 {
				t.Errorf("the make row's job waits on %v at rate %v, want %v and the pixel model", m.After, m.Rate, adj.ID)
			}
		})
	}
}

// TestAStepKeyProofLivesUnderTheAdjustSignature: a change of the make
// signature keeps an adjust proof the Node still reports, and a change of
// the adjust signature takes it.
func TestAStepKeyProofLivesUnderTheAdjustSignature(t *testing.T) {
	sigC, sigD := strings.Repeat("c", 64), strings.Repeat("d", 64)
	step := encode.Key{Step: encode.StepAdjust, Class: encode.ClassAny}
	w := newController(t)
	w.hold(w.attic)
	w.proveAt(t, w.attic, sigA, true)
	w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		shape, class := step.Stored()
		speed := 1.0
		return db.New(tx).UpsertProof(ctx, db.UpsertProofParams{NodeID: w.attic, Signature: sigC, Shape: shape, Class: class,
			Path: "copy", Speed: &speed, ProvenAt: storage.FromTime(w.now)})
	})
	for _, c := range []struct {
		name         string
		sig, adjust  string
		proven, made bool
	}{
		{"both as stored", sigA, sigC, true, true},
		{"a new make signature", sigB, sigC, true, false},
		{"a new adjust signature", sigB, sigD, false, false},
	} {
		f := &cv1.Facts{Signature: c.sig, AdjustSignature: c.adjust, Scratch: &cv1.Volume{Id: "v", Free: 1 << 50, Total: 1 << 50}}
		if _, err := w.c.observe(t.Context(), w.attic, f); err != nil {
			t.Fatal(err)
		}
		w.mu.Lock()
		w.facts[w.attic] = f
		w.mu.Unlock()
		var proofs map[encode.Key]plan.Proof
		err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
			s, err := w.c.snapshot(ctx, r, w.roster())
			if err == nil {
				proofs = s.Nodes[0].Proofs
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		_, proven := proofs[step]
		if made := len(proofs) > 1 || len(proofs) == 1 && !proven; proven != c.proven || made != c.made {
			t.Errorf("%s: adjust proof %t and make proof %t, want %t and %t", c.name, proven, made, c.proven, c.made)
		}
		v, err := w.c.NodeSettings(t.Context(), w.attic)
		if err != nil {
			t.Fatalf("%s: the Node's Converting section: %v", c.name, err)
		}
		if listed := slices.ContainsFunc(v.Proofs, func(p ProofView) bool { return p.Key == step }); listed != c.proven {
			t.Errorf("%s: the Converting section lists the adjust proof %t, want %t", c.name, listed, c.proven)
		}
	}
}

func TestASignatureChangeDeletesOldProofsAndAsksAgain(t *testing.T) {
	w := newController(t)
	w.hold(w.attic)
	w.proveAt(t, w.attic, sigA, true)
	w.seed(t, seed{Stage: StageQueued})
	for _, sig := range []string{sigA, sigB} {
		if _, err := w.c.observe(t.Context(), w.attic, &cv1.Facts{Signature: sig}); err != nil {
			t.Fatal(err)
		}
	}
	w.facts[w.attic].Signature = sigB
	if got := w.proofs(t, w.attic); len(got) != 0 {
		t.Fatalf("proofs after the signature changed = %v, want none", got)
	}
	w.pass(t)
	if len(w.asked) == 0 || !strings.HasPrefix(w.asked[0], w.attic.String()) {
		t.Errorf("test runs asked = %v, want one of Attic", w.asked)
	}
}

func TestDeriveSetsHoldAndKeep(t *testing.T) {
	cases := []struct {
		name    string
		playing bool
		pauses  bool
		hold    bool
	}{
		{"a transcode holds a Node whose runs pause", true, true, true},
		{"no transcode", false, true, false},
		{"a run that can't pause isn't asked to", true, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			w := newController(t)
			w.proveAt(t, w.den, sigA, c.pauses)
			w.playing[w.den] = c.playing
			running := w.seed(t, seed{Stage: StageRunning, Node: &w.den, Attempt: 1})
			ready := w.seed(t, seed{Stage: StageReady, Node: &w.den, Attempt: 1})
			var in *cv1.Intent
			err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
				var err error
				in, err = w.c.Derive(ctx, r, w.den)
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			if in.GetHold() != c.hold {
				t.Errorf("hold = %v, want %v", in.GetHold(), c.hold)
			}
			var want []string
			for _, r := range []Row{running, ready} {
				want = append(want, "in/s-"+r.SourceFile.String()+".mkv", "out/c-"+r.ID.String()+"-1.mkv", "work/c-"+r.ID.String()+"-1")
			}
			if got := in.GetKeep(); !sameSet(got, want) {
				t.Errorf("keep = %v, want %v", got, want)
			}
			if len(in.GetJobs()) != 2 {
				t.Errorf("jobs = %d, want 2", len(in.GetJobs()))
			}
		})
	}
}

func sameSet(a, b []string) bool {
	a, b = slices.Clone(a), slices.Clone(b)
	slices.Sort(a)
	slices.Sort(b)
	return slices.Equal(a, b)
}

// TestATranscodePutsBackARunThatCantPause: a made file's run that can't
// pause goes back to the queue during a transcode, and an adjustment,
// which needs no graphics card, keeps running.
func TestATranscodePutsBackARunThatCantPause(t *testing.T) {
	for _, adjust := range []bool{false, true} {
		w := newController(t)
		w.hold(w.den)
		w.proveAt(t, w.den, sigA, false)
		w.playing[w.den] = true
		s := seed{Stage: StageRunning, Node: &w.den, Attempt: 1}
		r := w.seed(t, s)
		if adjust {
			r = w.adjustment(t, w.stepsTarget(t, "2160p HDR", stereo()), s)
		}
		w.pass(t)
		got, outcome := w.read(t, r.ID).Stage, w.attempts(t, r.ID)[0].Outcome
		switch {
		case adjust && (got != StageRunning || outcome != ""):
			t.Errorf("after the transcode the adjustment is %s with its attempt %q, want running", got, outcome)
		case !adjust && (got == StageRunning || got == StagePaused || outcome != AttemptPutBack):
			t.Errorf("after the transcode the Conversion is %s with its attempt %q, want put back", got, outcome)
		}
	}
}
