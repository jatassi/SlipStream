package conversions

import (
	"context"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/conversions/internal/plan"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	mediav1 "github.com/jatassi/slipstream/internal/pb/slipstream/media/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/media/v1/mediav1connect"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// downloading is Files with the downloaded files the test gives each
// Work.
type downloading struct {
	Files
	mu sync.Mutex
	at map[works.WorkID][]files.Downloaded
}

func (d *downloading) Downloaded(_ context.Context, _ storage.Reader[storage.Library], ws works.Among[works.WorkID]) (map[works.WorkID][]files.Downloaded, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := map[works.WorkID][]files.Downloaded{}
	for _, w := range ws.IDs() {
		out[w] = d.at[w]
	}
	return out, nil
}

// downloads gives the Work ds from now on.
func (l *life) downloads(ds ...files.Downloaded) {
	d, ok := l.c.cfg.Files.(*downloading)
	if !ok {
		l.cells()
		d = &downloading{Files: l.c.cfg.Files, at: map[works.WorkID][]files.Downloaded{}}
		l.c.cfg.Files = d
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.at[l.work] = ds
}

// stepsTarget is a new Target with choices s, turned on an hour ago, as
// stored. targets can't create it once the Work is in, since no Content
// Type is registered.
func (l *life) stepsTarget(t *testing.T, name string, s encode.Steps) targets.Target {
	t.Helper()
	id := storage.NewUUID()
	l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO targets_target (id, name, created_at) VALUES (?, ?, 0)`, id, name); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO targets_steps (target_id, version, since, container, drop_languages, drop_commentary,
			add_stereo, add_ac3, dv7_to_81, loudness_lufs, true_peak_db, loudness_range, stereo_kbps, ac3_kbps)
			VALUES (?, 1, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, storage.FromTime(l.now.Add(-time.Hour)), s.Container, s.DropLanguages,
			s.DropCommentary, s.AddStereo, s.AddAC3, s.DV7To81, s.Loudness.LUFS, s.Loudness.TruePeak, s.Loudness.Range, s.StereoKbps, s.AC3Kbps)
		return err
	})
	var out targets.Target
	err := l.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		goals, err := goalsOf(ctx, r)
		out = goals[targets.TargetID{UUID: id}]
		return err
	})
	if err != nil || out.Steps == nil {
		t.Fatalf("read the Target back: %v", err)
	}
	return out
}

// grab is a Grab of the Work.
func (l *life) grab(t *testing.T) storage.UUID {
	t.Helper()
	id, item := storage.NewUUID(), storage.NewUUID()
	l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO works_item (id, work_id, key, label, position) VALUES (?, ?, ?, 'Heat', 1)`, item, l.work, item.String()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO grabs_grab (id, work_id, item_id, edition, source, node_id, release_title, release_size, release_magnet,
			stage, created_at, updated_at) VALUES (?, ?, ?, 'any', 'search', ?, 'Heat.1995.2160p.UHD.BluRay.REMUX', 1,
			'magnet:?xt=urn:btih:0123456789abcdef0123456789abcdef01234567', 'fetching', 0, 0)`, id, l.work, item, l.attic)
		return err
	})
	return id
}

func stereo() encode.Steps {
	s := encode.DefaultSteps()
	s.AddStereo = true
	return s
}

// surround is a source with one 7.1 English TrueHD track, which a stereo
// track can be added beside.
var surround = media.Record{
	Version: media.Version, Container: "matroska,webm", Duration: 2 * time.Hour,
	Video: media.Video{Codec: "hevc", Width: 3840, Height: 2160, BitDepth: 10},
	Audio: []media.Audio{{Codec: "truehd", Channels: 8, Language: "en", Default: true}},
}

type adjustCase struct {
	name      string
	grab      bool
	early     bool
	adjusted  bool
	declined  bool
	picked    bool
	replaced  bool
	stepsOff  bool
	noChange  bool
	twoSteps  bool
	thenStops bool
	// lane is the queued adjustment's, "" when none is queued.
	lane Lane
}

// TestTheDrainQueuesDueAndPickedAdjustments is the due rule: a Grab's
// file, never adjusted, landed after its Target's choices were turned on,
// that the choices change, queues once at its highest Target with choices
// on; an Admin's pick queues in Backfill over a decline.
func TestTheDrainQueuesDueAndPickedAdjustments(t *testing.T) {
	cases := []adjustCase{
		{name: "a Grab's file landed after the choices queues in new", grab: true, lane: LaneNew},
		{name: "a file whose landing replaced one queues in upgrade", grab: true, replaced: true, lane: LaneUpgrade},
		{name: "a file landed before the choices waits", grab: true, early: true},
		{name: "a file no Grab brought waits", grab: false},
		{name: "an adjusted file waits", grab: true, adjusted: true},
		{name: "a declined file waits", grab: true, declined: true},
		{name: "a file the choices leave as it is waits", grab: true, noChange: true},
		{name: "a file whose Targets have no choices waits", grab: true, stepsOff: true},
		{name: "a picked file queues in backfill", grab: false, picked: true, lane: LaneBackfill},
		{name: "a pick queues a declined file", grab: true, declined: true, picked: true, lane: LaneBackfill},
		{name: "two Targets with choices queue the higher", grab: true, twoSteps: true, lane: LaneNew},
		{name: "a file that stops filling its Target cancels", grab: true, thenStops: true, lane: LaneNew},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := newLife(t)
			high, d := c.arrange(t, l)
			ask := files.Ask{Work: l.work, Why: files.ArrivalNew, Since: l.now}
			if c.picked {
				ask = files.Ask{Work: l.work, Why: files.ArrivalAdjust, Since: l.now, Backfill: true, File: d.File.ID}
			}
			l.queue(t, ask)
			c.check(t, l, high, d)
		})
	}
}

// arrange is the Target with choices the file fills highest, and the
// downloaded file, given to the drain.
func (c adjustCase) arrange(t *testing.T, l *life) (targets.Target, files.Downloaded) {
	t.Helper()
	steps := stereo()
	if c.noChange {
		steps = encode.DefaultSteps()
		steps.DropCommentary = true
	}
	high := l.stepsTarget(t, "2160p HDR", steps)
	fills := []targets.TargetID{high.ID}
	if c.twoSteps {
		fills = append(fills, l.stepsTarget(t, "1080p Dub", stereo()).ID)
	}
	if c.stepsOff {
		fills = []targets.TargetID{l.target}
	}
	src, _ := l.file(t)
	d := files.Downloaded{
		Work: l.work, Edition: targets.AnyEdition, Items: []works.ItemID{{UUID: storage.NewUUID()}}, Fills: fills,
		LandedAt: high.Steps.Since.Add(time.Minute), Replaced: c.replaced, Original: "en",
		File: files.File{ID: src, WorkID: l.work, Path: "Heat (1995)/Heat.mkv", Size: 40 << 30, Media: surround},
	}
	if c.grab {
		d.File.GrabID = l.grab(t)
	}
	if c.early {
		d.LandedAt = high.Steps.Since.Add(-time.Minute)
	}
	if c.adjusted {
		d.File.Steps = &files.Stepped{Target: high.ID, Version: high.Steps.Version}
	}
	if c.declined {
		l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return db.New(tx).Decline(ctx, db.DeclineParams{SourceFileID: src, TargetID: high.ID})
		})
	}
	l.downloads(d)
	return high, d
}

func (c adjustCase) check(t *testing.T, l *life, high targets.Target, d files.Downloaded) {
	t.Helper()
	got := adjustsOf(l.open(t))
	if c.lane == "" {
		if len(got) != 0 {
			t.Fatalf("queued %+v, want nothing", got)
		}
		return
	}
	if len(got) != 1 || got[0].Lane != c.lane || *got[0].SourceFile != d.File.ID || *got[0].Target != high.ID ||
		got[0].Grab != d.File.GrabID || !slices.Equal(got[0].Items, d.Items) || got[0].Steps != nil || c.picked == (got[0].Backfill == nil) {
		t.Fatalf("queued %+v, want one adjustment of %s for %s in %s", got, d.File.ID, high.ID, c.lane)
	}
	if again := l.queue(t, files.Ask{Work: l.work, Why: files.ArrivalNew, Since: l.now}); len(again) != 0 {
		t.Errorf("the second drain changed %v", again)
	}
	if !c.thenStops {
		return
	}
	d.Fills = nil
	l.downloads(d)
	l.queue(t, files.Ask{Work: l.work, Why: files.ArrivalChanged, Since: l.now})
	if r := l.read(t, got[0].ID); r.Stage != StageCanceled || r.CancelWhy != NotWanted {
		t.Errorf("the adjustment is %s %s, want canceled %s", r.Stage, r.CancelWhy, NotWanted)
	}
}

func adjustsOf(rows []Row) []Row {
	return slices.DeleteFunc(rows, func(r Row) bool { return r.Action != ActionAdjust })
}

// adjustment is a Conversion adjusting a new source file for t, as a row
// written at s would be, placed with t's choices once s is past queued.
func (l *life) adjustment(t *testing.T, tg targets.Target, s seed) Row {
	t.Helper()
	r := l.seed(t, s)
	var steps any
	if s.Stage != StageQueued {
		steps = jsonOf(StepsRow{Steps: tg.Steps.Steps, Version: tg.Steps.Version, Keep: targets.KeepOf(tg), Original: "en"})
	}
	l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, `UPDATE conversions_conversion SET action = 'adjust', target_id = ?, version = ?, steps = ? WHERE id = ?`,
			tg.ID, tg.Steps.Version, steps, r.ID)
		return err
	})
	l.files.mu.Lock()
	f := l.files.at[*r.SourceFile]
	f.Media = surround
	l.files.at[*r.SourceFile] = f
	l.files.mu.Unlock()
	return l.read(t, r.ID)
}

func TestMoveUpPullsTheSourcesQueuedAdjustment(t *testing.T) {
	for _, stage := range []Stage{StageQueued, StageRunning} {
		t.Run(string(stage), func(t *testing.T) {
			l := newLife(t)
			high := l.stepsTarget(t, "2160p HDR", stereo())
			s := seed{Stage: stage}
			if stage == StageRunning {
				s = seed{Stage: stage, Node: &l.attic, Attempt: 1}
			}
			adj := l.adjustment(t, high, s)
			made := l.seed(t, seed{Stage: StageQueued})
			l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				_, err := tx.ExecContext(ctx, `UPDATE conversions_conversion SET source_file_id = ? WHERE id = ?`, adj.SourceFile, made.ID)
				return err
			})
			if _, err := l.c.MoveUp(t.Context(), made.ID); err != nil {
				t.Fatal(err)
			}
			a, m := l.read(t, adj.ID), l.read(t, made.ID)
			if m.Lane != LaneMovedUp {
				t.Errorf("the made-from row is in %s, want %s", m.Lane, LaneMovedUp)
			}
			pulled := a.Lane == LaneMovedUp && a.Position < m.Position
			if want := stage == StageQueued; pulled != want || !want && (a.Lane != adj.Lane || a.Position != adj.Position) {
				t.Errorf("the %s adjustment at %s %s, want pulled ahead %v", stage, a.Lane, a.Position, want)
			}
		})
	}
}

// TestAnAdjustmentsStageRows: placing fixes its steps, its exit stores
// what it did and learns the Node's rate, and its new fault codes cost
// what the faults table says, worded for an adjustment.
func TestAnAdjustmentsStageRows(t *testing.T) {
	l := newLife(t)
	high := l.stepsTarget(t, "2160p HDR", stereo())
	src, _ := l.file(t)
	l.downloads(files.Downloaded{Work: l.work, File: files.File{ID: src}, Original: "fr"})
	did := &encode.Did{Container: encode.MKV, DroppedLanguages: []release.Language{}, Added: []encode.AddKind{encode.AddStereo}, Stays: []encode.Stay{}}
	probe := &media.Record{Version: media.Version, Container: "matroska,webm", Duration: 2 * time.Hour, Video: media.Video{Codec: "hevc"}}
	failedSource := func(code Code) check {
		return both(l.failedWith(code, SourceClass), expect("words naming the adjustment and the kept original", func(_ *testing.T, _, a Row) bool {
			return strings.HasPrefix(a.Failure.Words, "Adjusting "+a.Snapshot.Work+"'s "+a.Snapshot.Target+" file") && strings.Contains(a.Failure.Words, keptWords)
		}))
	}
	cases := []struct {
		name  string
		seed  seed
		ev    func(Row) Event
		want  Stage
		check check
	}{
		{name: "placed fixes the steps with the Work's original", seed: seed{Stage: StageQueued},
			ev: placed(l.attic, &plan.Proof{Pipeline: encode.Pipeline{Path: encode.CopyPath}}, false), want: StageReady,
			check: expect("steps and version of the Target's choices, original fr", func(_ *testing.T, _, a Row) bool {
				return a.Steps != nil && a.Steps.Steps == high.Steps.Steps && a.Steps.Version == high.Steps.Version && a.Version == high.Steps.Version && a.Steps.Original == "fr"
			})},
		{name: "exited stores what it did and learns the rate", seed: seed{Stage: StageRunning, Node: &l.attic, Attempt: 1},
			ev: func(r Row) Event {
				return Event{On: Exited, Node: l.attic, Attempt: r.Attempt, Fenced: true, Bytes: 1, Did: did}
			}, want: StageChecking,
			check: expect("the did stored and a rate learned", func(t *testing.T, _, a Row) bool {
				var rate *float64
				err := l.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
					n, err := db.New(r).GetNodeSettings(ctx, l.attic)
					rate = n.AdjustRate
					return err
				})
				return err == nil && rate != nil && *rate > 0 && a.Steps.Did != nil && slices.Equal(a.Steps.Did.Added, did.Added)
			})},
		{name: "dv_unconvertible fails at once", seed: seed{Stage: StageRunning, Node: &l.attic, Attempt: 1},
			ev: fault(CodeDVUnconvertible, l.attic), want: StageFailed, check: failedSource(CodeDVUnconvertible)},
		{name: "dv_lost fails at once", seed: seed{Stage: StageChecking, Node: &l.attic, Attempt: 1},
			ev: checked(probe, CodeDVLost), want: StageFailed, check: failedSource(CodeDVLost)},
		{name: "seed_gone puts it back", seed: seed{Stage: StageRunning, Node: &l.attic, Attempt: 1},
			ev: fault(CodeSeedGone, l.attic), want: StageQueued, check: l.putBackWith(AttemptPutBack)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before := l.adjustment(t, high, tc.seed)
			if tc.seed.Stage == StageQueued {
				l.files.mu.Lock()
				l.files.at[src] = l.files.at[*before.SourceFile]
				l.files.mu.Unlock()
				l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
					_, err := tx.ExecContext(ctx, `UPDATE conversions_conversion SET source_file_id = ? WHERE id = ?`, src, before.ID)
					return err
				})
				before = l.read(t, before.ID)
			}
			if err := l.advance(t, before.ID, tc.ev(before)); err != nil {
				t.Fatal(err)
			}
			after := l.read(t, before.ID)
			if after.Stage != tc.want {
				t.Fatalf("%s, want %s", after.Stage, tc.want)
			}
			tc.check(t, before, after)
		})
	}
}

// probed is a root's Node that reads every file as rec, counting probes.
type probed struct {
	mediav1connect.UnimplementedMediaServiceHandler
	rec media.Record
	n   *atomic.Int32
}

func (p probed) Probe(context.Context, *mediav1.ProbeRequest) (*mediav1.ProbeResponse, error) {
	p.n.Add(1)
	return &mediav1.ProbeResponse{Record: []byte(jsonOf(p.rec))}, nil
}

// TestACheckingAdjustmentWaitsForItsOriginalsPlays: a checking adjustment
// whose original a session plays isn't probed, stays checking and is
// listed waiting for that many plays; once nothing uses it, it is checked.
func TestACheckingAdjustmentWaitsForItsOriginalsPlays(t *testing.T) {
	for _, tc := range []struct {
		name  string
		busy  Busyness
		plays int
	}{
		{"two plays", Busyness{Plays: 2}, 2},
		{"a Transfer sends it", Busyness{Sending: true}, 0},
		{"a subtitle is written beside it", Busyness{Writing: true}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l := newLife(t)
			var probes atomic.Int32
			l.c.cfg.Probes = func(role.NodeID) mediav1connect.MediaServiceHandler { return probed{rec: surround, n: &probes} }
			var busy atomic.Pointer[Busyness]
			busy.Store(&tc.busy)
			l.c.cfg.Busy = func(context.Context, storage.Reader[storage.Library], files.ID) (Busyness, error) {
				return *busy.Load(), nil
			}
			r := l.adjustment(t, l.stepsTarget(t, "2160p HDR", stereo()), seed{Stage: StageChecking, Node: &l.attic, Attempt: 1})
			l.checkOutputs(t)
			if got := l.read(t, r.ID).Stage; got != StageChecking || probes.Load() != 0 {
				t.Fatalf("%s after %d probes, want checking unprobed", got, probes.Load())
			}
			if w := l.waitOf(t, r); tc.plays == 0 && w != nil || tc.plays > 0 && (w == nil || w.Code != WaitPlaying || w.Plays != tc.plays) {
				t.Errorf("wait = %+v, want %d plays", w, tc.plays)
			}
			busy.Store(&Busyness{})
			l.now = l.now.Add(l.c.cfg.Timings.Landing)
			l.checkOutputs(t)
			if got := l.read(t, r.ID).Stage; got == StageChecking || probes.Load() != 1 {
				t.Errorf("%s after %d probes once free, want checked after one", got, probes.Load())
			}
		})
	}
}

// waitOf is r's wait as the Conversions tab lists it in Up next.
func (l *life) waitOf(t *testing.T, r Row) *Wait {
	t.Helper()
	list, err := l.c.List(t.Context(), ListQuery{Work: &r.Work})
	if err != nil {
		t.Fatal(err)
	}
	for _, lane := range list.Next {
		for _, e := range lane.Rows {
			if e.Row != nil && e.Row.Row.ID == r.ID {
				return e.Row.Wait
			}
		}
	}
	t.Fatalf("Up next = %+v, want %s", list.Next, r.ID)
	return nil
}

func (l *life) checkOutputs(t *testing.T) {
	t.Helper()
	if _, _, err := l.c.checks(t.Context()); err != nil {
		t.Fatal(err)
	}
}
