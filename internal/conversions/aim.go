package conversions

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type Action string

const (
	ActionMake   Action = "make"
	ActionAdjust Action = "adjust"
)

// aim is what a Conversion makes, built once per move or snapshot. Every
// reader of what a row aims at calls it; aimOf alone branches on Action.
type aim interface {
	action() Action
	target() targets.Target
	runOn() *role.NodeID
	version() int
	key(src files.Located) encode.Key
	outBytes(src files.Located) int64
	// workBytes is the scratch room the run's intermediates take.
	workBytes(src files.Located) int64
	outPixels(src files.Located) int
	// rate is bytes of source a second, 0 for the pixel model.
	rate(adjustRate float64) float64
	ext() string
	// replaces is that the output takes the source's place.
	replaces() bool
	// unfit is why no Node can run it from src, nil when one can.
	unfit(src files.Located) *encode.Unfit
	// fromSeed is that it reads src's seeding original while its Grab's
	// download is held.
	fromSeed(src files.Located) bool
	// fix fixes what the row runs with, at Placed.
	fix(ctx context.Context, m *move) error
	job(src files.Located, j *cv1.Job)
	verdict(src files.Located, probe media.Record) Code
	title(src files.Located, probe media.Record) release.Read
	// handoff is what the Handoff of probe, checked, says beyond the row
	// and where the file sits.
	handoff(m *move, src files.Located, probe media.Record) Handoff
	// learn moves the Node's speed toward a run that took ran.
	learn(ctx context.Context, m *move, ran time.Duration) error
	words(s Snapshot) aimWords
}

// aimWords is how a failure names what failed.
type aimWords struct {
	// Failed is "The 720p mobile Conversion of Heat" or "Adjusting Heat's
	// 2160p HDR file".
	Failed string
	// Verb is what another Node would do to it: "convert" or "adjust".
	Verb string
	// Run is each run fault's sentence.
	Run map[Code]string
	// Source is a source fault's sentence.
	Source func(Code) string
	// Kept follows a run fault's sentence, "" for none.
	Kept string
}

// aimOf is row's aim at t, false once t makes nothing row could aim at.
// original is the Work's original language, read only by an adjustment
// not yet placed.
func aimOf(row Row, t targets.Target, original release.Language) (aim, bool) {
	switch row.Action {
	case ActionMake:
		if t.Conversion == nil {
			return nil, false
		}
		return making{t: t, c: *t.Conversion, original: original}, true
	case ActionAdjust:
		if t.Steps == nil {
			return nil, false
		}
		if row.Steps != nil {
			return adjusting{t: t, s: *row.Steps}, true
		}
		return adjusting{t: t, s: StepsRow{Steps: t.Steps.Steps, Version: t.Steps.Version, Keep: targets.KeepOf(t), Original: original}}, true
	}
	return nil, false
}

// aimIn is row's aim among goals, false once its Target is gone.
func aimIn(goals map[targets.TargetID]targets.Target, row Row) (aim, bool) {
	if row.Target == nil {
		return nil, false
	}
	t, ok := goals[*row.Target]
	if !ok {
		return nil, false
	}
	return aimOf(row, t, "")
}

// making is a Conversion that makes a file to t's settings.
type making struct {
	t        targets.Target
	c        targets.Conversion
	original release.Language
}

func (making) action() Action                   { return ActionMake }
func (a making) target() targets.Target         { return a.t }
func (a making) runOn() *role.NodeID            { return a.c.RunOn }
func (a making) version() int                   { return a.c.Version }
func (a making) ext() string                    { return string(a.c.Settings.Container) }
func (making) workBytes(files.Located) int64    { return 0 }
func (making) rate(float64) float64             { return 0 }
func (making) replaces() bool                   { return false }
func (making) fix(context.Context, *move) error { return nil }
func (making) fromSeed(files.Located) bool      { return false }

func (a making) key(src files.Located) encode.Key {
	return encode.Key{Shape: a.c.Settings.Shape(), Class: encode.ClassOf(src.Media)}
}

func (a making) outBytes(src files.Located) int64 { return encode.Bytes(src.Media, a.c.Settings) }

func (a making) outPixels(src files.Located) int {
	w, h := encode.Out(src.Media, a.c.Settings)
	return w * h
}

func (a making) unfit(src files.Located) *encode.Unfit {
	return encode.Fits(a.c.Settings, src.Media, encode.Keep{}, "")
}

func (a making) job(_ files.Located, j *cv1.Job) {
	s := a.c.Settings
	j.Settings = &cv1.Settings{
		Codec: string(s.Codec), MaxHeight: uint32(s.MaxHeight), Kbps: uint32(s.Kbps), Depth: uint32(s.Depth), Range: string(s.Range), //nolint:gosec // encode.Parse bounds every number
		KeepDv: s.KeepDV, Curve: string(s.Curve), Audio: string(s.Audio), DropCommentary: s.DropCommentary, Container: string(s.Container),
	}
	keepOn(j, targets.KeepOf(a.t), a.original)
}

// verdict passes probe, made from src, when it holds the streams the
// settings promise, a run fault's to miss, and t takes it, a source
// fault's.
func (a making) verdict(src files.Located, probe media.Record) Code {
	s := a.c.Settings
	if probe.Codec == "" ||
		!encode.CopiesVideo(src.Media, s) && probe.Codec != string(s.Codec) ||
		len(src.Media.Audio) > 0 && len(probe.Audio) == 0 {
		return CodeStreams
	}
	return judged(a.t, a.title(src, probe))
}

func (a making) title(src files.Located, probe media.Record) release.Read {
	return encode.Rewrite(src.Read, probe, encode.CopiesVideo(src.Media, a.c.Settings))
}

func (a making) handoff(m *move, src files.Located, probe media.Record) Handoff {
	return Handoff{
		Title:      a.title(src, probe),
		SourceName: keptName(m.row.Snapshot, a.c.Settings.Container),
		Derived:    &files.Derived{From: src.ID, Target: a.t.ID, Version: m.row.Version},
	}
}

// learn moves the proof's speed toward this run's, scaled to 1080p.
func (a making) learn(ctx context.Context, m *move, ran time.Duration) error {
	src, err := m.source(ctx)
	if err != nil {
		return err
	}
	key := a.key(src)
	p, ok, err := m.proof(ctx, *m.row.Node, key)
	if err != nil || !ok || ran <= 0 || src.Media.Duration <= 0 {
		return err
	}
	measured := src.Media.Duration.Seconds() * float64(a.outPixels(src)) / (ran.Seconds() * 1920 * 1080)
	return m.setSpeed(ctx, *m.row.Node, key, p+m.c.cfg.Run.SpeedWeight*(measured-p))
}

func (making) words(s Snapshot) aimWords {
	of := fmt.Sprintf("The %s Conversion of %s", s.Target, s.Work)
	return aimWords{Failed: of, Verb: "convert", Run: runWords, Source: func(c Code) string { return of + " can't run. " + sourceWords[c](s.Target) }}
}

// adjusting is a Conversion that adjusts a downloaded file by t's
// choices: the Target's until it is placed, the row's after.
type adjusting struct {
	t targets.Target
	s StepsRow
}

func (adjusting) action() Action           { return ActionAdjust }
func (a adjusting) target() targets.Target { return a.t }
func (a adjusting) runOn() *role.NodeID    { return a.t.Steps.RunOn }
func (a adjusting) version() int           { return a.s.Version }
func (adjusting) ext() string              { return "" }
func (adjusting) outPixels(files.Located) int {
	return 0
}
func (adjusting) rate(adjustRate float64) float64 { return adjustRate }
func (adjusting) replaces() bool                  { return true }
func (adjusting) unfit(files.Located) *encode.Unfit {
	return nil
}

// fromSeed is that src is itself an adjusted file, so its download holds
// the tracks an adjustment dropped.
func (adjusting) fromSeed(src files.Located) bool { return src.Steps != nil }

func (a adjusting) source(src files.Located) encode.Source {
	return encode.SourceOf(src.Media, src.Size)
}

func (a adjusting) adjusted(src files.Located) encode.Adjusted {
	return encode.Adjust(a.s.Steps, a.source(src), a.s.Keep, a.s.Original)
}

// key is adjust_dv7 when the steps convert Profile 7 and the read is
// Profile 7: the stored record's, or the seeding original's behind a
// file an adjustment converted.
func (a adjusting) key(src files.Located) encode.Key {
	dv7 := src.Media.DolbyVision != nil && src.Media.DolbyVision.Profile == 7 || src.Steps != nil && src.Steps.Did.DolbyVision
	if a.s.Steps.DV7To81 && dv7 {
		return dv7Key
	}
	return encode.Key{Step: encode.StepAdjust, Class: encode.ClassAny}
}

func (a adjusting) outBytes(src files.Located) int64 {
	return a.adjusted(src).AdjustBytes(a.source(src), a.s.Steps)
}

func (a adjusting) workBytes(src files.Located) int64 {
	return a.adjusted(src).WorkBytes(a.source(src))
}

// fix writes the steps the row runs with, with the Work's original
// language, so a change to the Target applies only to rows not yet
// placed.
func (a adjusting) fix(ctx context.Context, m *move) error {
	if m.row.Steps != nil {
		return nil
	}
	ds, err := m.c.cfg.Files.Downloaded(ctx, m.tx, works.Only([]works.WorkID{m.row.Work}))
	if err != nil {
		return fmt.Errorf("read the Work's downloaded files: %w", err)
	}
	i := slices.IndexFunc(ds[m.row.Work], func(d files.Downloaded) bool { return d.File.ID == *m.row.SourceFile })
	if i < 0 {
		return errors.New("the file it adjusts isn't a downloaded file")
	}
	s := a.s
	s.Original = ds[m.row.Work][i].Original
	if err := m.q.SetSteps(ctx, db.SetStepsParams{Steps: ptr(jsonOf(s)), ID: m.row.ID}); err != nil {
		return fmt.Errorf("store the choices it adjusts by: %w", err)
	}
	m.row.Steps, m.row.Version = &s, s.Version
	m.aimed = adjusting{t: a.t, s: s}
	return nil
}

func (a adjusting) job(_ files.Located, j *cv1.Job) {
	st := a.s.Steps
	j.Steps = &cv1.Steps{
		Container: string(st.Container), DropLanguages: st.DropLanguages, DropCommentary: st.DropCommentary,
		AddStereo: st.AddStereo, AddAc3: st.AddAC3, Dv7To_81: st.DV7To81,
		LoudnessLufs: st.Loudness.LUFS, TruePeakDb: st.Loudness.TruePeak, LoudnessRange: st.Loudness.Range,
		StereoKbps: uint32(st.StereoKbps), Ac3Kbps: uint32(st.AC3Kbps), //nolint:gosec // encode.Steps.Validate bounds both
	}
	j.Pipeline = &cv1.Pipeline{Path: string(encode.CopyPath)}
	keepOn(j, a.s.Keep, a.s.Original)
}

// verdict passes probe when it carries the Dolby Vision the run promised
// and t takes it, both a source fault's to miss.
func (a adjusting) verdict(src files.Located, probe media.Record) Code {
	want := src.Media.DolbyVision
	if a.adjusted(src).ConvertDV {
		want = &media.DolbyVision{Profile: 8, Compatibility: 1}
	}
	if want != nil && (probe.DolbyVision == nil || probe.DolbyVision.Profile != want.Profile || probe.DolbyVision.Compatibility != want.Compatibility) {
		return CodeDVLost
	}
	return judged(a.t, a.title(src, probe))
}

// title is the original's Read with probe applied: an adjusted file is
// the download it came from, never Derived.
func (adjusting) title(src files.Located, probe media.Record) release.Read {
	return release.Read{Name: src.Read.Name, Facts: src.Read.Facts.WithProbe(probe.Probed())}
}

func (a adjusting) handoff(m *move, src files.Located, probe media.Record) Handoff {
	return Handoff{
		Title: a.title(src, probe), SourceName: renamedExt(src.SourceName, probe.Container),
		Replaces: src.ID, ReleaseName: src.ReleaseName, Quality: src.Quality, Grab: m.row.Grab,
		Steps: &files.Stepped{Target: a.t.ID, Version: a.s.Version, Did: value(a.s.Did)},
	}
}

// learn moves the Node's adjust rate toward this run's source bytes a
// second.
func (adjusting) learn(ctx context.Context, m *move, ran time.Duration) error {
	src, err := m.source(ctx)
	if err != nil || ran <= 0 {
		return err
	}
	rate := m.c.cfg.Run.AdjustRate
	switch n, err := m.q.GetNodeSettings(ctx, *m.row.Node); {
	case errors.Is(err, storage.ErrNoRows):
	case err != nil:
		return fmt.Errorf("read the Node's adjust rate: %w", err)
	case n.AdjustRate != nil:
		rate = *n.AdjustRate
	}
	rate += m.c.cfg.Run.SpeedWeight * (float64(src.Size)/ran.Seconds() - rate)
	if err := m.q.SetAdjustRate(ctx, db.SetAdjustRateParams{NodeID: *m.row.Node, AdjustRate: &rate}); err != nil {
		return fmt.Errorf("learn the Node's adjust rate: %w", err)
	}
	return nil
}

const keptWords = "The original stays in the library and still plays."

func (adjusting) words(s Snapshot) aimWords {
	of := "Adjusting " + s.Work + "'s " + s.Target + " file"
	return aimWords{Failed: of, Verb: "adjust", Run: adjustRunWords, Kept: keptWords, Source: func(c Code) string {
		return of + " failed, because " + adjustWhy[c](s.Target) + ". " + keptWords +
			" SlipStream adjusts it again once you retry or the file is replaced."
	}}
}

var adjustRunWords = map[Code]string{
	CodeEncoder:      "The audio encoder failed.",
	CodeFilter:       "Mixing the added audio failed.",
	CodeDevice:       "The GPU stopped responding.",
	CodeCrash:        "ffmpeg, mkvmerge or dovi_tool stopped unexpectedly.",
	CodeStalled:      "It stopped making progress.",
	CodeShortOutput:  "The new file's length didn't match the original's.",
	CodeStreams:      "The new file didn't have the tracks it should.",
	CodeCopyFailed:   "Copying the file to the Node failed.",
	CodeReturnFailed: "Copying the new file back to its library folder failed.",
}

var adjustWhy = map[Code]func(target string) string{
	CodeUnreadable:      func(string) string { return "ffmpeg can't read the file" },
	CodeDVLost:          func(string) string { return "the new file had no Dolby Vision" },
	CodeDVUnconvertible: func(string) string { return "its Dolby Vision Profile 7 can't be converted to Profile 8.1" },
	CodeRefused:         func(t string) string { return "the new file doesn't meet " + t + "'s rules" },
}

// judged is refused when t doesn't take a file read as title.
func judged(t targets.Target, title release.Read) Code {
	if !targets.Judge(t, targets.Scored{Facts: title.Facts}, nil).Meets() {
		return CodeRefused
	}
	return ""
}

// keepOn names the languages k keeps and drops, and the original, on j.
func keepOn(j *cv1.Job, k encode.Keep, original release.Language) {
	for _, l := range k.Only {
		j.KeepLanguages = append(j.KeepLanguages, string(l))
	}
	for _, l := range k.Not {
		j.DropLanguages = append(j.DropLanguages, string(l))
	}
	j.OriginalLanguage = string(original)
}

// renamedExt is name with the extension of format, an ffprobe
// format_name.
func renamedExt(name, format string) string {
	ext := encode.MP4
	if slices.Contains(strings.Split(format, ","), "matroska") {
		ext = encode.MKV
	}
	return strings.TrimSuffix(name, path.Ext(name)) + "." + string(ext)
}

func ptr[T any](v T) *T { return &v }
