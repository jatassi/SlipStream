package conversions

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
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
// its dropped audio lost once no held download keeps it.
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
	}{
		{name: "linked to its held download", held: true, placedBy: "link", listed: true, bytes: 40<<30 + stereoBytes},
		{name: "copied beside its held download", held: true, placedBy: "copy", listed: true, bytes: stereoBytes},
		{name: "its download gone", placedBy: "link", listed: true, bytes: stereoBytes, lost: true},
		{name: "adjusted by older choices", held: true, placedBy: "converted", adjusted: 1, listed: true, bytes: stereoBytes},
		{name: "adjusted at the version", held: true, placedBy: "converted", adjusted: 2},
		{name: "already adjusting", held: true, placedBy: "link", open: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := newLife(t)
			steps := stereo()
			steps.DropCommentary = true
			tg := l.stepsTarget(t, "2160p HDR", steps)
			d := l.downloadedFile(t, tg, withCommentary, c.placedBy)
			if c.adjusted > 0 {
				d.File.Steps = &files.Stepped{Target: tg.ID, Version: c.adjusted}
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
			if len(got.Works) != 1 || !sameAdjustWork(got.Works[0], want) || got.Bytes != c.bytes || got.Lost != lost {
				t.Fatalf("Adjusts = %+v, want %+v and %d lost", got, want, lost)
			}
		})
	}
}

func sameAdjustWork(a, b files.AdjustWork) bool {
	return a.Work == b.Work && a.Title == b.Title && slices.Equal(a.Drops.Languages, b.Drops.Languages) &&
		a.Drops.Commentary == b.Drops.Commentary && slices.Equal(a.Adds, b.Adds) && a.Bytes == b.Bytes && a.Lost == b.Lost
}

// TestTheStepsViewCountsTheFiles: the view counts a Target's files
// waiting on its choices and adjusted by them, older choices among them.
func TestTheStepsViewCountsTheFiles(t *testing.T) {
	w := newController(t)
	w.hold(w.attic)
	tg := w.stepsTarget(t, "2160p HDR", stereo())
	waiting := w.downloadedFile(t, tg, surround, "link")
	older := w.downloadedFile(t, tg, surround, "converted")
	older.File.Steps = &files.Stepped{Target: tg.ID, Version: 0}
	w.downloads(waiting, older)

	views, err := w.c.StepsViews(t.Context(), []targets.Target{tg})
	if err != nil {
		t.Fatal(err)
	}
	want := StepsView{Works: 1, SurroundOnlyLossless: 1, StaysMKV: 1, Older: 1, NotAdjusted: 1, Adjusted: 1}
	if got := views[tg.ID]; got != want {
		t.Errorf("StepsViews = %+v, want %+v", got, want)
	}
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
