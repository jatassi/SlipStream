package conversions

import (
	"cmp"
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
)

// withCommentary is surround with an English commentary track beside it.
var withCommentary = media.Record{
	Version: media.Version, Container: "matroska,webm", Duration: 2 * time.Hour,
	Video: media.Video{Codec: "hevc", Width: 3840, Height: 2160, BitDepth: 10},
	Audio: []media.Audio{
		{Codec: "truehd", Channels: 8, Language: "en", Default: true},
		{Codec: "ac3", Channels: 2, Language: "en", Title: "Director's commentary"},
	},
}

// downloadedFile is a file of the Work filling t, as Files reads it, and
// located on Attic's root.
func (l *life) downloadedFile(t *testing.T, tg targets.Target, rec media.Record, placedBy string) files.Downloaded {
	t.Helper()
	src, rel := l.file(t)
	d := files.Downloaded{
		Work: l.work, Edition: targets.AnyEdition, Fills: []targets.TargetID{tg.ID}, LandedAt: l.now, Original: "en", PlacedBy: placedBy,
		File: files.File{ID: src, WorkID: l.work, Path: rel.String(), Size: 40 << 30, Media: rec},
	}
	l.files.mu.Lock()
	l.files.at[src] = files.Located{ID: src, Root: l.root, Rel: rel, Node: l.attic, Size: d.File.Size, Media: rec}
	l.files.mu.Unlock()
	return d
}

// TestAdjustsListWhatTheChoicesChangeAndWhatTheyCost is the impact of a
// Target's choices: each file they change, not adjusted at the version and
// not adjusting, by Work; its extra disk the added track, plus the
// original's size while a hard link to its held download keeps it; and
// its dropped audio lost once no held download keeps it; and its time,
// what it reads over the Node's adjust rate, in whole seconds rounded up.
func TestAdjustsListWhatTheChoicesChangeAndWhatTheyCost(t *testing.T) {
	stereoBytes := int64(192 * 1000 / 8 * 2 * 60 * 60)
	for _, c := range []struct {
		name     string
		held     bool
		placedBy string
		adjusted int
		open     bool
		listed   bool
		bytes    int64
		lost     bool
		rate     float64
		seconds  int64
	}{
		{name: "linked to its held download", held: true, placedBy: "link", listed: true, bytes: 40<<30 + stereoBytes, seconds: 640},
		{name: "adjusted in under a second", held: true, placedBy: "link", listed: true, bytes: 40<<30 + stereoBytes, rate: 80 << 30, seconds: 1},
		{name: "copied beside its held download", held: true, placedBy: "copy", listed: true, bytes: stereoBytes, seconds: 640},
		{name: "its download gone", placedBy: "link", listed: true, bytes: stereoBytes, lost: true, seconds: 640},
		{name: "adjusted by older choices", held: true, placedBy: "converted", adjusted: 1, listed: true, bytes: stereoBytes, seconds: 960},
		{name: "adjusted at the version", held: true, placedBy: "converted", adjusted: 2},
		{name: "already adjusting", held: true, placedBy: "link", open: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newController(t)
			l.hold(l.attic)
			l.proveStep(t, l.attic)
			l.c.cfg.Run.AdjustRate = cmp.Or(c.rate, l.c.cfg.Run.AdjustRate)
			steps := stereo()
			steps.DropCommentary = true
			tg := l.stepsTarget(t, "2160p HDR", steps)
			d := l.downloadedFile(t, tg, withCommentary, c.placedBy)
			if c.adjusted > 0 {
				d.File.Steps = &files.Stepped{Target: tg.ID, Version: c.adjusted}
				l.files.mu.Lock()
				f := l.files.at[d.File.ID]
				f.Steps = d.File.Steps
				l.files.at[d.File.ID] = f
				l.files.mu.Unlock()
			}
			l.downloads(d)
			if c.open {
				l.queue(t, files.Ask{Work: l.work, Why: files.ArrivalAdjust, Since: l.now, Backfill: true, File: d.File.ID})
			}
			l.c.cfg.Seeds = seeding{at: map[bool]*role.NodeID{true: &l.attic}[c.held]}
			var got files.AdjustImpact
			l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				var err error
				got, err = l.seam().Adjusts(ctx, tx, tg.ID, 2, nil, true)
				return err
			})
			if !c.listed {
				if len(got.Works) != 0 {
					t.Fatalf("Adjusts = %+v, want no Work", got)
				}
				return
			}
			want := files.AdjustWork{
				Work: l.work, Title: "Heat", Drops: files.AdjustDrops{Commentary: 1}, Adds: []encode.AddKind{encode.AddStereo},
				Bytes: c.bytes, Lost: c.lost,
			}
			lost := map[bool]int{true: 1}[c.lost]
			if len(got.Works) != 1 || !sameAdjustWork(got.Works[0], want) || got.Bytes != c.bytes || got.Lost != lost || got.Seconds != c.seconds {
				t.Fatalf("Adjusts = %+v, want %+v, %d lost and %d s", got, want, lost, c.seconds)
			}
		})
	}
}

// proveStep gives node a passing adjust test run under adjust signature
// sigB.
func (w *controller) proveStep(t *testing.T, node role.NodeID) {
	t.Helper()
	w.mu.Lock()
	w.facts[node].AdjustSignature = sigB
	w.mu.Unlock()
	shape, class := encode.Key{Step: encode.StepAdjust, Class: encode.ClassAny}.Stored()
	speed := 1.0
	w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).UpsertProof(ctx, db.UpsertProofParams{NodeID: node, Signature: sigB, Shape: shape, Class: class,
			Path: "copy", Speed: &speed, ProvenAt: storage.FromTime(w.now)})
	})
}

func sameAdjustWork(a, b files.AdjustWork) bool {
	return a.Work == b.Work && a.Title == b.Title && slices.Equal(a.Drops.Languages, b.Drops.Languages) &&
		a.Drops.Commentary == b.Drops.Commentary && slices.Equal(a.Adds, b.Adds) && a.Bytes == b.Bytes && a.Lost == b.Lost
}

// TestTheStepsViewCountsTheFilesAndNamesNodesWithoutMKVMerge: a Target
// converting Dolby Vision Profile 7 asks every holder to prove it before
// any file needs it, and the view names the holders whose run found no
// mkvmerge, and whether one proved it, beside its counts of the Target's
// files.
func TestTheStepsViewCountsTheFilesAndNamesNodesWithoutMKVMerge(t *testing.T) {
	w := newController(t)
	w.hold(w.attic, w.den)
	steps := stereo()
	steps.DV7To81 = true
	tg := w.stepsTarget(t, "2160p HDR", steps)
	waiting := w.downloadedFile(t, tg, surround, "link")
	older := w.downloadedFile(t, tg, surround, "converted")
	older.File.Steps = &files.Stepped{Target: tg.ID, Version: 0}
	w.downloads(waiting, older)

	speed := 1.0
	for _, n := range []role.NodeID{w.attic, w.den} {
		base, class := encode.Key{Shape: encode.Defaults().Shape(), Class: encode.ClassH264x8}.Stored()
		w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return db.New(tx).UpsertProof(ctx, db.UpsertProofParams{NodeID: n, Signature: sigA, Shape: base, Class: class, Path: "processor", Speed: &speed, ProvenAt: storage.FromTime(w.now)})
		})
	}
	w.pass(t)
	for _, n := range []role.NodeID{w.attic, w.den} {
		if !slices.Contains(w.asked, n.String()+" "+string(encode.StepAdjustDV7)) {
			t.Errorf("test runs asked = %v, want adjust_dv7 of %s with no job due", w.asked, n)
		}
	}
	for n, missing := range map[role.NodeID]bool{w.attic: true, w.den: false} {
		w.mu.Lock()
		w.facts[n].AdjustSignature = sigB
		w.mu.Unlock()
		p := db.UpsertProofParams{NodeID: n, Signature: sigB, Shape: string(encode.StepAdjustDV7), Class: string(encode.ClassAny), Path: "copy"}
		if missing {
			p.FailedAt, p.Error = storage.FromTime(w.now), new(converting.MKVMergeMissing)
		} else {
			p.ProvenAt, p.Speed = storage.FromTime(w.now), &speed
		}
		w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return db.New(tx).UpsertProof(ctx, p)
		})
	}

	views, err := w.c.StepsViews(t.Context(), []targets.Target{tg})
	if err != nil {
		t.Fatal(err)
	}
	want := StepsView{Works: 1, SurroundOnlyLossless: 1, StaysMKV: 1, Older: 1, NotAdjusted: 1, Adjusted: 1, MKVMergeMissing: []role.NodeID{w.attic}, DV7Proved: true}
	if got := views[tg.ID]; !sameStepsView(got, want) {
		t.Errorf("StepsViews = %+v, want %+v", got, want)
	}
}

func sameStepsView(a, b StepsView) bool {
	return a.Works == b.Works && a.SurroundOnlyLossless == b.SurroundOnlyLossless && a.StaysMKV == b.StaysMKV && a.Older == b.Older &&
		a.NotAdjusted == b.NotAdjusted && a.Adjusted == b.Adjusted && a.NoNode == b.NoNode && a.DV7Proved == b.DV7Proved &&
		slices.Equal(a.MKVMergeMissing, b.MKVMergeMissing)
}

// TestADownloadedFilesAdjustmentStates is what the Work page says of each
// downloaded file: its open adjustment's state, a canceled one, or that
// the choices would change it and haven't, or changed since.
func TestADownloadedFilesAdjustmentStates(t *testing.T) {
	for _, c := range []struct {
		name  string
		stage Stage
		state FileStateKind
	}{
		{"queued", StageQueued, FileWaiting},
		{"running", StageRunning, FileAdjusting},
		{"failed", StageFailed, FileFailed},
		{"canceled", StageCanceled, FileCanceled},
		{"never adjusted", "", FileNotAdjusted},
		{"adjusted by older choices", "older", FileOlder},
		{"adjusted at the version", "adjusted", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLife(t)
			tg := l.stepsTarget(t, "2160p HDR", stereo())
			d := l.fileIn(t, tg, c.stage)
			l.downloads(d)
			states, err := l.c.FileStates(t.Context(), l.work)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := states[d.File.ID]
			if c.state == "" {
				if ok {
					t.Fatalf("FileStates = %+v, want nothing for the file", states)
				}
				return
			}
			if got.State != c.state || (got.State == FileWaiting) != (got.Place == 1) {
				t.Fatalf("FileStates = %+v, want %s, first in line when waiting", got, c.state)
			}
		})
	}
}

// fileIn is a downloaded file of the Work filling tg: adjusting at stage,
// or, with none, never adjusted, adjusted by older choices or adjusted at
// the version.
func (l *life) fileIn(t *testing.T, tg targets.Target, stage Stage) files.Downloaded {
	t.Helper()
	if steps, ok := map[Stage]*files.Stepped{"": nil, "older": {Target: tg.ID}, "adjusted": {Target: tg.ID, Version: 1}}[stage]; ok {
		d := l.downloadedFile(t, tg, surround, "link")
		d.File.Steps = steps
		return d
	}
	r := l.adjustment(t, tg, map[Stage]seed{
		StageQueued: {Stage: StageQueued}, StageRunning: {Stage: StageRunning, Node: &l.attic, Attempt: 1},
		StageFailed: {Stage: StageFailed, Attempt: 1}, StageCanceled: {Stage: StageCanceled, Finished: l.now},
	}[stage])
	l.files.mu.Lock()
	loc := l.files.at[*r.SourceFile]
	l.files.mu.Unlock()
	if stage == StageCanceled {
		l.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return db.New(tx).Decline(ctx, db.DeclineParams{SourceFileID: loc.ID, TargetID: tg.ID})
		})
	}
	return files.Downloaded{Work: l.work, Fills: []targets.TargetID{tg.ID}, File: files.File{ID: loc.ID, Size: loc.Size, Media: loc.Media}}
}
