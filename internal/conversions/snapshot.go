package conversions

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/conversions/internal/plan"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/works"
)

// WaitCode is why an unfinished Conversion hasn't started.
type WaitCode = plan.WaitCode

const (
	WaitInLine      = plan.InLine
	WaitHours       = plan.Hours
	WaitRoom        = plan.Room
	WaitCopying     = plan.Copying
	WaitAway        = plan.Away
	WaitDownload    = plan.Download
	WaitTesting     = plan.Testing
	WaitTranscode   = plan.Transcode
	WaitNoNode      = plan.NoNode
	WaitNoSource    = plan.NoSource
	WaitSourceSteps = plan.SourceSteps
	WaitMoving      = plan.MovingWait
	WaitPlaying     = plan.Playing
)

// snap is plan.Run's snapshot with what it was read from: the rows by id,
// their source files and Targets, the Nodes' names, the open adjustment of
// each source and the Works a Move holds.
type snap struct {
	plan.Snapshot
	rows       map[ID]Row
	at         map[ID]int
	srcs       map[files.ID]files.Located
	goals      map[targets.TargetID]targets.Target
	names      map[role.NodeID]string
	adjusting  map[files.ID]ID
	moving     map[works.WorkID]bool
	settings   []db.ConversionsNode
	noMKVMerge map[role.NodeID]bool
}

// snapshot reads the queue, the Nodes, their proofs, rates, room, hours
// and transcodes in one read.
func (c *Conversions) snapshot(ctx context.Context, r storage.Reader[storage.Library], ros roster) (*snap, error) {
	q := db.New(r)
	s := &snap{
		Snapshot: plan.Snapshot{
			Now: c.cfg.Clock(), AssumedRate: float64(c.cfg.Timings.AssumedRate), TestsAtOnce: c.cfg.Timings.TestsAtOnce,
			Tests: c.rec.inFlight(),
		},
		rows: map[ID]Row{}, at: map[ID]int{}, srcs: map[files.ID]files.Located{}, names: map[role.NodeID]string{},
		adjusting: map[files.ID]ID{}, noMKVMerge: map[role.NodeID]bool{},
	}
	rows, ws, err := c.rowsOf(ctx, r, q, s)
	if err != nil {
		return nil, err
	}
	if s.goals, err = goalsOf(ctx, r); err != nil {
		return nil, err
	}
	s.Owed = owedSteps(s.goals)
	if s.moving, err = c.cfg.Moves.Holds(ctx, r, ws); err != nil {
		return nil, fmt.Errorf("read the Works a Move holds: %w", err)
	}
	if s.settings, err = q.ListNodeSettings(ctx); err != nil {
		return nil, fmt.Errorf("read the Nodes' Converting settings: %w", err)
	}
	if s.Rates, err = transfers.Rates(ctx, r); err != nil {
		return nil, fmt.Errorf("read the Transfer rates: %w", err)
	}
	named, err := nodes.Names(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("read the Nodes' names: %w", err)
	}
	for _, n := range named {
		s.names[n.ID] = n.Name
	}
	rooms := map[roots.ID]int64{}
	for _, row := range rows {
		j, err := c.jobOf(ctx, r, s, row, rooms)
		if err != nil {
			return nil, err
		}
		s.at[row.ID] = len(s.Jobs)
		s.Jobs = append(s.Jobs, j)
	}
	if err := c.nodesOf(ctx, r, q, s, ros); err != nil {
		return nil, err
	}
	return s, nil
}

// rowsOf reads the unfinished rows into s with their source files and
// each source's open adjustment, and is the rows in queue order and their
// Works.
func (c *Conversions) rowsOf(ctx context.Context, r storage.Reader[storage.Library], q *db.Queries, s *snap) ([]Row, []works.WorkID, error) {
	raws, err := q.ListUnfinished(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read the unfinished Conversions: %w", err)
	}
	var rows []Row
	var ws []works.WorkID
	for _, raw := range raws {
		row, err := rowOf(raw)
		if err != nil {
			return nil, nil, err
		}
		rows = append(rows, row)
		s.rows[row.ID] = row
		if !slices.Contains(ws, row.Work) {
			ws = append(ws, row.Work)
		}
		if row.SourceFile == nil {
			continue
		}
		if row.Action == ActionAdjust {
			s.adjusting[*row.SourceFile] = row.ID
		}
		if _, ok := s.srcs[*row.SourceFile]; ok {
			continue
		}
		l, err := c.cfg.Files.Located(ctx, r, *row.SourceFile)
		switch {
		case errors.Is(err, files.ErrNoFile), errors.Is(err, storage.ErrNoRows):
		case err != nil:
			return nil, nil, fmt.Errorf("read a source file: %w", err)
		default:
			s.srcs[*row.SourceFile] = l
		}
	}
	return rows, ws, nil
}

// aim is what row makes, false once its Target is gone.
func (s *snap) aim(row Row) (aim, bool) { return aimIn(s.goals, row) }

// owedSteps asks every holder for the Profile 7 step key once a Target
// converts Dolby Vision Profile 7, so the Target's editor can say which
// Node lacks mkvmerge before a file needs one.
func owedSteps(goals map[targets.TargetID]targets.Target) []encode.Key {
	for _, t := range goals {
		if t.Steps != nil && t.Steps.DV7To81 {
			return []encode.Key{dv7Key}
		}
	}
	return nil
}

var dv7Key = encode.Key{Step: encode.StepAdjustDV7, Class: encode.ClassAny}

// source is row's source file, false once it is gone.
func (s *snap) source(row Row) (files.Located, bool) {
	if row.SourceFile == nil {
		return files.Located{}, false
	}
	src, ok := s.srcs[*row.SourceFile]
	return src, ok
}

func (c *Conversions) jobOf(ctx context.Context, r storage.Reader[storage.Library], s *snap, row Row, rooms map[roots.ID]int64) (plan.Job, error) {
	j := plan.Job{
		ID: row.ID.UUID, Stage: string(row.Stage), Attempt: row.Attempt, Node: row.Node, Pin: row.Pin,
		Exclude: map[role.NodeID]bool{}, NotBefore: row.NotBefore,
	}
	for _, n := range row.Exclude {
		j.Exclude[n] = true
	}
	src, ok := s.source(row)
	a, has := s.aim(row)
	if !ok || !has {
		return j, nil
	}
	j.Target, j.RunOn = a.target().ID.UUID, a.runOn()
	j.Key = a.key(src)
	rd, err := c.readingOf(ctx, r, row, src, a)
	if err != nil {
		return plan.Job{}, err
	}
	j.Source, j.SourceNode, j.SourceBytes = src.ID.UUID, rd.node(), rd.size()
	j.OutBytes, j.Length, j.OutPixels = a.outBytes(src), src.Media.Duration, a.outPixels(src)
	j.WorkBytes, j.Rate = a.workBytes(src), a.rate(c.adjustRate(s, cmp.Or(row.Node, &src.Node)))
	j.Root, j.RootNode = src.Root.UUID, src.Node
	j.Moving = s.moving[row.Work]
	if adj, ok := s.adjusting[src.ID]; ok && adj != row.ID {
		j.After = adj.UUID
	}
	room, ok := rooms[src.Root]
	if !ok {
		free, known, err := c.cfg.RootRoom(ctx, r, src.Root)
		if err != nil {
			return plan.Job{}, fmt.Errorf("read the room in a library folder: %w", err)
		}
		if known {
			room = free
		}
		rooms[src.Root] = room
	}
	j.RootRoom = room
	return j, nil
}

// nodesOf is every Node that serves Converting or holds a row, with its
// settings, proofs under its signature, scratch room and running rows.
func (c *Conversions) nodesOf(ctx context.Context, r storage.Reader[storage.Library], q *db.Queries, s *snap, ros roster) error {
	ids := slices.Clone(ros.holders.Serving())
	for _, j := range s.Jobs {
		if j.Node != nil && !slices.Contains(ids, *j.Node) {
			ids = append(ids, *j.Node)
		}
	}
	proofs, err := q.ListProofs(ctx)
	if err != nil {
		return fmt.Errorf("read the proofs: %w", err)
	}
	for _, id := range ids {
		n := c.nodeOf(s, ros, id, s.settings)
		f, reported := ros.facts(id)
		facts := factsOf(f, n.AtOnce, s.lengthsOn(id))
		adjustSig, _ := signatureOf(f.GetAdjustSignature())
		if n.Proofs, err = proofsOf(proofs, id, string(facts.Signature), string(adjustSig), reported); err != nil {
			return err
		}
		dv7Shape, dv7Class := dv7Key.Stored()
		s.noMKVMerge[id] = slices.ContainsFunc(proofs, func(p db.ConversionsProof) bool {
			return p.NodeID == id && p.Shape == dv7Shape && p.Class == dv7Class && p.Signature == string(adjustSig) &&
				p.Error != nil && *p.Error == converting.MKVMergeMissing
		})
		if facts.Scratch != nil {
			n.ScratchFree = facts.Scratch.Free - s.reservedOn(id)
		}
		n.Running = s.running(n, facts.Progress)
		if n.Holds {
			if n.Hold, err = c.transcoding(ctx, r, id); err != nil {
				return err
			}
		}
		s.Nodes = append(s.Nodes, n)
	}
	return nil
}

// adjustRate is node's measured adjustment rate, or the default until it
// has one.
func (c *Conversions) adjustRate(s *snap, node *role.NodeID) float64 {
	i := slices.IndexFunc(s.settings, func(r db.ConversionsNode) bool { return r.NodeID == *node })
	if i < 0 || s.settings[i].AdjustRate == nil {
		return c.cfg.Run.AdjustRate
	}
	return *s.settings[i].AdjustRate
}

// nodeOf is id as the Board stands it, with its Converting settings.
func (c *Conversions) nodeOf(s *snap, ros roster, id role.NodeID, settings []db.ConversionsNode) plan.Node {
	n := plan.Node{
		ID: id, Name: s.names[id], Holds: ros.holders.Holds(id), May: ros.holders.May(id),
		Lapsed: ros.holders.Lapsed(id) || ros.holders.WrittenOff(id), AtOnce: DefaultAtOnce, Processor: true, Zone: c.cfg.Zone(),
	}
	if a, away := ros.holders.Away(id); away && !a.Lapsed {
		n.Away = true
	}
	i := slices.IndexFunc(settings, func(r db.ConversionsNode) bool { return r.NodeID == id })
	if i < 0 {
		return n
	}
	set := settings[i]
	if set.AtOnce != nil {
		n.AtOnce = int(*set.AtOnce)
	}
	if set.HoursOn {
		n.Hours = &setting.Span{Start: int(set.HoursStart), End: int(set.HoursEnd)}
	}
	n.Processor = set.Processor
	return n
}

// running is the time each of n's runs has left, from its progress and
// its whole run.
func (s *snap) running(n plan.Node, progress map[ID]RunProgress) []plan.Running {
	var out []plan.Running
	for id, p := range progress {
		i, ok := s.at[id]
		if !ok || s.Jobs[i].Attempt != p.Attempt {
			continue
		}
		j := s.Jobs[i]
		if (j.Rate <= 0 && n.Proofs[j.Key].Speed <= 0) || j.Length <= 0 {
			continue
		}
		whole := plan.Runtime(j, n.Proofs[j.Key])
		out = append(out, plan.Running{Job: j.ID, Left: max(0, whole-time.Duration(float64(whole)*float64(p.Out)/float64(j.Length)))})
	}
	return out
}

// transcoding is whether a Media Server on node that pauses its
// Conversions transcodes video now.
func (c *Conversions) transcoding(ctx context.Context, r storage.Reader[storage.Library], node role.NodeID) (bool, error) {
	ts, err := c.cfg.TranscodingOn(ctx, r, node)
	if err != nil {
		return false, fmt.Errorf("read the Media Servers on a Node: %w", err)
	}
	return slices.ContainsFunc(ts, func(t mediaservers.Transcoding) bool { return t.Known && t.Now }), nil
}

// proofsOf is node's proofs, a step key's under adjustSig and every other
// under sig, or every one of its proofs while it has reported no facts. A
// Node whose signature isn't one has none.
func proofsOf(all []db.ConversionsProof, node role.NodeID, sig, adjustSig string, reported bool) (map[encode.Key]plan.Proof, error) {
	out := map[encode.Key]plan.Proof{}
	for _, p := range all {
		if p.NodeID != node {
			continue
		}
		k, err := encode.ParseKey(p.Shape, p.Class)
		if err != nil {
			return nil, fmt.Errorf("read a proof: %w", err)
		}
		want := sig
		if k.Step != "" {
			want = adjustSig
		}
		if reported && p.Signature != want {
			continue
		}
		pr := plan.Proof{
			Pipeline: encode.Pipeline{Path: encode.Path(p.Path), API: encode.API(p.Api)}, Pauses: p.Pauses,
			Failed: p.ProvenAt.IsZero(), Lost: !p.LostAt.IsZero(),
		}
		if p.Speed != nil {
			pr.Speed = *p.Speed
		}
		out[k] = pr
	}
	return out, nil
}

// lengthsOn is the source length of each running or paused row on node.
func (s *snap) lengthsOn(node role.NodeID) map[ID]time.Duration {
	out := map[ID]time.Duration{}
	for id, row := range s.rows {
		if row.Node != nil && *row.Node == node && (row.Stage == StageRunning || row.Stage == StagePaused) {
			out[id] = s.Jobs[s.at[id]].Length
		}
	}
	return out
}

// reservedOn is the scratch bytes node's placed rows hold: each copied
// source once, each output written to scratch, and each one's
// intermediates.
func (s *snap) reservedOn(node role.NodeID) int64 {
	var n int64
	sources := map[storage.UUID]bool{}
	for _, j := range s.Jobs {
		if j.Node == nil || *j.Node != node || !slices.Contains(placedStages, Stage(j.Stage)) || j.SourceNode == node {
			continue
		}
		if !sources[j.Source] && Stage(j.Stage) != StageReturning {
			sources[j.Source] = true
			n += j.SourceBytes
		}
		n += j.OutBytes + j.WorkBytes
	}
	return n
}
