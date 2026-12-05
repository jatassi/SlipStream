package conversions

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// StepsView is what a Target's choices do to the files filling it. Works,
// SurroundOnlyLossless, StaysMKV and NotAdjusted count Works; Older and
// Adjusted count files the Target's choices adjusted, Older those before
// the current version. NoNode is no online Node with the Converting Role.
// MKVMergeMissing are the online Nodes with the Role whose Dolby Vision
// Profile 7 test run found no mkvmerge, and DV7Proved is whether one of
// them proved it.
type StepsView struct {
	Works                int
	SurroundOnlyLossless int
	StaysMKV             int
	Older                int
	NotAdjusted          int
	Adjusted             int
	NoNode               bool
	MKVMergeMissing      []role.NodeID
	DV7Proved            bool
}

// StepsViews is the StepsView of each of ts, read once.
func (c *Conversions) StepsViews(ctx context.Context, ts []targets.Target) (map[targets.TargetID]StepsView, error) {
	out := make(map[targets.TargetID]StepsView, len(ts))
	err := c.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		q := db.New(r)
		ds, err := c.downloadedOf(ctx, r, nil, true)
		if err != nil {
			return err
		}
		open, err := openAdjustSources(ctx, q)
		if err != nil {
			return err
		}
		var nodes StepsView
		if err := c.dv7Proofs(ctx, q, &nodes); err != nil {
			return err
		}
		for _, t := range ts {
			v := nodes
			for rest := ds; len(rest) > 0; {
				n := 1 + slices.IndexFunc(rest[1:], func(d files.Downloaded) bool { return d.Work != rest[0].Work })
				if n == 0 {
					n = len(rest)
				}
				v.add(t, rest[:n], open)
				rest = rest[n:]
			}
			out[t.ID] = v
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// add counts the files of one Work that fill t.
func (v *StepsView) add(t targets.Target, ds []files.Downloaded, open map[files.ID]bool) {
	var filling, lossless, stays, notAdjusted bool
	for _, d := range ds {
		if !slices.Contains(d.Fills, t.ID) {
			continue
		}
		filling = true
		src := encode.SourceOf(d.File.Media, d.File.Size)
		lossless = lossless || encode.SurroundOnlyLossless(src)
		stays = stays || len(encode.StaysMKV(src, encode.Steps{Container: encode.StepsMP4, DV7To81: t.Steps != nil && t.Steps.DV7To81})) > 0
		switch {
		case d.File.Steps != nil && d.File.Steps.Target == t.ID:
			v.Adjusted++
			if t.Steps != nil && d.File.Steps.Version < t.Steps.Version {
				v.Older++
			}
		case d.File.Steps == nil && t.Steps != nil && !open[d.File.ID] && changes(t, d):
			notAdjusted = true
		}
	}
	for _, x := range []struct {
		on bool
		n  *int
	}{{filling, &v.Works}, {lossless, &v.SurroundOnlyLossless}, {stays, &v.StaysMKV}, {notAdjusted, &v.NotAdjusted}} {
		if x.on {
			*x.n++
		}
	}
}

// dv7Proofs sets v's NoNode, MKVMergeMissing and DV7Proved from the
// online holders' Profile 7 proofs under their adjust signatures.
func (c *Conversions) dv7Proofs(ctx context.Context, q *db.Queries, v *StepsView) error {
	proofs, err := q.ListProofs(ctx)
	if err != nil {
		return fmt.Errorf("read the proofs: %w", err)
	}
	stored, class := dv7Key.Stored()
	ros := c.roster()
	v.NoNode = true
	for _, n := range ros.holders.Serving() {
		if !ros.holders.Holds(n) || ros.holders.Lapsed(n) {
			continue
		}
		v.NoNode = false
		f, _ := ros.facts(n)
		i := slices.IndexFunc(proofs, func(p db.ConversionsProof) bool {
			return p.NodeID == n && p.Shape == stored && p.Class == class && p.Signature == f.GetAdjustSignature()
		})
		if i < 0 {
			continue
		}
		p := proofs[i]
		switch {
		case !p.ProvenAt.IsZero() && p.LostAt.IsZero():
			v.DV7Proved = true
		case p.Error != nil && *p.Error == converting.MKVMergeMissing:
			v.MKVMergeMissing = append(v.MKVMergeMissing, n)
		}
	}
	return nil
}

func openAdjustSources(ctx context.Context, q *db.Queries) (map[files.ID]bool, error) {
	ids, err := q.ListOpenAdjustSources(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the files being adjusted: %w", err)
	}
	out := make(map[files.ID]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

type GrabConversion struct {
	ID      ID
	Stage   Stage
	Failure *Failure
}

// ForGrabs is the unfinished adjustment of each of ids that has one,
// failed included.
func (c *Conversions) ForGrabs(ctx context.Context, ids []storage.UUID) (map[storage.UUID]GrabConversion, error) {
	out := map[storage.UUID]GrabConversion{}
	err := c.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		raws, err := db.New(r).ListAdjustsOfGrabs(ctx, ids)
		if err != nil {
			return fmt.Errorf("read the Conversions adjusting the Grabs' files: %w", err)
		}
		for _, raw := range raws {
			row, err := rowOf(raw)
			if err != nil {
				return err
			}
			out[row.Grab] = GrabConversion{ID: row.ID, Stage: row.Stage, Failure: row.Failure}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// FileState is a downloaded file's adjustment. ID is zero for
// not_adjusted and older. Place is a waiting one's place in line on Node,
// from 1.
type FileState struct {
	ID      ID
	State   FileStateKind
	Place   int
	Node    *role.NodeID
	Start   *time.Time
	Percent *float64
	Failure *Failure
}

type FileStateKind string

const (
	FileWaiting     FileStateKind = "waiting"
	FileAdjusting   FileStateKind = "adjusting"
	FileFailed      FileStateKind = "failed"
	FileCanceled    FileStateKind = "canceled"
	FileNotAdjusted FileStateKind = "not_adjusted"
	FileOlder       FileStateKind = "older"
)

// FileStates is the adjustment of each downloaded file of w that has one
// to show: its open adjustment, a canceled one, or that its highest
// Target's choices would change it and haven't, or changed since.
func (c *Conversions) FileStates(ctx context.Context, w works.WorkID) (map[files.ID]FileState, error) {
	out := map[files.ID]FileState{}
	err := c.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		ds, err := c.cfg.Files.Downloaded(ctx, r, works.Only([]works.WorkID{w}))
		if err != nil {
			return fmt.Errorf("read the Work's downloaded files: %w", err)
		}
		t, err := c.tab(ctx, r)
		if err != nil {
			return err
		}
		ids := make([]files.ID, len(ds[w]))
		for i, d := range ds[w] {
			ids[i] = d.File.ID
		}
		declined, err := db.New(r).ListDeclinedOf(ctx, ids)
		if err != nil {
			return fmt.Errorf("read the declined pairs: %w", err)
		}
		for _, d := range ds[w] {
			if s, ok := t.fileState(d, declined); ok {
				out[d.File.ID] = s
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (t *tab) fileState(d files.Downloaded, declined []db.ConversionsDeclined) (FileState, bool) {
	rows := t.rows()
	if i := slices.IndexFunc(rows, func(r Row) bool {
		return r.Action == ActionAdjust && r.SourceFile != nil && *r.SourceFile == d.File.ID
	}); i >= 0 {
		return t.rowState(rows[i]), true
	}
	goal, ok := highest(d.Fills, t.s.goals)
	switch {
	case !ok:
		return FileState{}, false
	case slices.ContainsFunc(declined, func(x db.ConversionsDeclined) bool { return x.SourceFileID == d.File.ID && x.TargetID == goal.ID }):
		return FileState{State: FileCanceled}, true
	case d.File.Steps != nil:
		return FileState{State: FileOlder}, d.File.Steps.Target == goal.ID && d.File.Steps.Version < goal.Steps.Version
	}
	return FileState{State: FileNotAdjusted}, changes(goal, d)
}

func (t *tab) rowState(r Row) FileState {
	out := FileState{ID: r.ID, Node: t.on(r), State: FileAdjusting}
	if r.Stage == StageFailed {
		out.State, out.Failure = FileFailed, r.Failure
		return out
	}
	if r.Stage == StageQueued {
		out.State, out.Place, out.Start = FileWaiting, t.place(r), t.f[r.ID.UUID].Start
		return out
	}
	if p, ok := t.progress[r.ID]; ok {
		out.Percent = new(liveRow(r.ID, p, t.s.Jobs[t.s.at[r.ID]].Length).Percent)
	}
	return out
}

// place is r's place among the queued rows forecast on its Node, or among
// every queued row while it has none, from 1.
func (t *tab) place(r Row) int {
	n, on := 1, t.on(r)
	for _, j := range t.s.Jobs {
		q := t.s.rows[ID{UUID: j.ID}]
		if q.ID == r.ID {
			break
		}
		if q.Stage == StageQueued && (on == nil || t.on(q) != nil && *t.on(q) == *on) {
			n++
		}
	}
	return n
}
