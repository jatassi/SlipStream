package conversions

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/targets"
)

type Action string

const (
	ActionMake   Action = "make"
	ActionAdjust Action = "adjust"
)

// aim is what a Conversion makes, built once per move or snapshot. Every
// reader of what a row aims at calls it; aimOf alone branches on Action.
type aim interface {
	target() targets.Target
	runOn() *role.NodeID
	version() int
	key(src files.Located) encode.Key
	outBytes(src files.Located) int64
	outPixels(src files.Located) int
	ext() string
	// unfit is why no Node can run it from src, nil when one can.
	unfit(src files.Located) *encode.Unfit
	job(src files.Located, j *cv1.Job)
	verdict(src files.Located, probe media.Record) Code
	// handoff is what the Handoff of probe, checked, says beyond the row
	// and where the file sits.
	handoff(m *move, src files.Located, probe media.Record) Handoff
	// learn moves the Node's proof toward a run that took ran.
	learn(ctx context.Context, m *move, ran time.Duration) error
}

// aimOf is row's aim at t, false once t makes nothing row could aim at.
func aimOf(row Row, t targets.Target) (aim, bool) {
	if row.Action != ActionMake || t.Conversion == nil {
		return nil, false
	}
	return making{t: t, c: *t.Conversion}, true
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
	return aimOf(row, t)
}

// making is a Conversion that makes a file to t's settings.
type making struct {
	t targets.Target
	c targets.Conversion
}

func (a making) target() targets.Target { return a.t }
func (a making) runOn() *role.NodeID    { return a.c.RunOn }
func (a making) version() int           { return a.c.Version }
func (a making) ext() string            { return string(a.c.Settings.Container) }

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
	if !targets.Judge(a.t, targets.Scored{Facts: a.title(src, probe).Facts}, nil).Meets() {
		return CodeRefused
	}
	return ""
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
