package conversions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/files"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
)

var stageOf = map[Stage]cv1.Stage{StageReady: cv1.Stage_STAGE_READY, StageRunning: cv1.Stage_STAGE_RUNNING, StagePaused: cv1.Stage_STAGE_PAUSED}

// derive is node's Converting intent: its ready, running and paused
// Conversions, with start set inside its hours, hold set while a Media
// Server there transcodes video and every GPU run can pause, and every
// scratch name an unfinished Conversion there reads or writes.
func (c *Conversions) derive(ctx context.Context, r storage.Reader[storage.Library], node role.NodeID) (*cv1.Intent, error) {
	q := db.New(r)
	set, err := q.GetNodeSettings(ctx, node)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		set = db.ConversionsNode{Processor: true}
	case err != nil:
		return nil, fmt.Errorf("read the Node's Converting settings: %w", err)
	}
	in := &cv1.Intent{AtOnce: uint32(DefaultAtOnce)}
	if set.AtOnce != nil {
		in.AtOnce = uint32(*set.AtOnce) //nolint:gosec // conversions_node holds 1 to 16
	}
	start := !set.HoursOn || insideHours(setting.Span{Start: int(set.HoursStart), End: int(set.HoursEnd)}, c.cfg.Clock().In(c.cfg.Zone()))
	raws, err := q.ListOnNode(ctx, node)
	if err != nil {
		return nil, fmt.Errorf("read the Node's Conversions: %w", err)
	}
	goals, err := goalsOf(ctx, r)
	if err != nil {
		return nil, err
	}
	pauses := true
	for _, raw := range raws {
		row, err := rowOf(raw)
		if err != nil {
			return nil, err
		}
		j, pausing, err := c.intentOf(ctx, r, in, row, goals, node)
		if err != nil {
			return nil, err
		}
		if j == nil {
			continue
		}
		j.Start = start
		pauses = pauses && pausing
		in.Jobs = append(in.Jobs, j)
	}
	transcoding, err := c.transcoding(ctx, r, node)
	if err != nil {
		return nil, err
	}
	in.Hold = transcoding && pauses
	return in, nil
}

// intentOf adds row's scratch names and its attempt's work folder to in's
// keep, and is its job while it is ready, running or paused, with whether
// a hold leaves it be: it can pause, or it needs no GPU.
func (c *Conversions) intentOf(ctx context.Context, r storage.Reader[storage.Library], in *cv1.Intent, row Row, goals map[targets.TargetID]targets.Target, node role.NodeID) (*cv1.Job, bool, error) {
	a, ok := aimIn(goals, row)
	if row.SourceFile == nil || !ok {
		return nil, true, nil
	}
	src, err := c.cfg.Files.Located(ctx, r, *row.SourceFile)
	if err != nil {
		return nil, false, fmt.Errorf("read a source file: %w", err)
	}
	remote := src.Node != node
	in.Keep = appendNew(in.Keep, workFolder(row.ID, row.Attempt))
	if remote && row.Stage != StageReturning {
		in.Keep = appendNew(in.Keep, scratchSource(src))
	}
	if remote && row.Stage != StageCopying {
		in.Keep = appendNew(in.Keep, scratchOutput(row.ID, row.Attempt, a.ext()))
	}
	stage, ok := stageOf[row.Stage]
	if !ok {
		return nil, true, nil
	}
	j, proof, err := jobOf(ctx, db.New(r), row, src, a, remote)
	if err != nil {
		return nil, false, err
	}
	j.Stage = stage
	return j, row.Stage == StageReady || proof.Pauses || !a.key(src).GPU(), nil
}

func workFolder(id ID, attempt int) string {
	return "work/c-" + id.String() + "-" + strconv.Itoa(attempt)
}

func jobOf(ctx context.Context, q *db.Queries, row Row, src files.Located, a aim, remote bool) (*cv1.Job, db.ConversionsProof, error) {
	record, err := json.Marshal(src.Media)
	if err != nil {
		return nil, db.ConversionsProof{}, fmt.Errorf("encode the source's record: %w", err)
	}
	at, err := q.GetAttempt(ctx, db.GetAttemptParams{ConversionID: row.ID, N: int64(row.Attempt)})
	if err != nil {
		return nil, db.ConversionsProof{}, fmt.Errorf("read the Conversion's attempt: %w", err)
	}
	shape, class := a.key(src).Stored()
	proof, err := q.GetProof(ctx, db.GetProofParams{NodeID: *row.Node, Shape: shape, Class: class})
	if err != nil && !errors.Is(err, storage.ErrNoRows) {
		return nil, db.ConversionsProof{}, fmt.Errorf("read the Conversion's proof: %w", err)
	}
	j := &cv1.Job{
		ConversionId: row.ID.Bytes(), Attempt: uint32(row.Attempt), //nolint:gosec // attempts count up from 1
		Source:   &cv1.Source{Record: record},
		Pipeline: &cv1.Pipeline{Path: at.Path, Api: at.Api},
		Device:   proof.Device,
	}
	a.job(src, j)
	if remote {
		j.Input = &cv1.Job_Scratch{Scratch: scratchSource(src)}
		j.Output = &cv1.Job_ScratchOut{ScratchOut: scratchOutput(row.ID, row.Attempt, a.ext())}
	} else {
		j.Input = &cv1.Job_Library{Library: &cv1.LibraryPath{RootId: src.Root.Bytes(), Rel: src.Rel.String()}}
		j.Output = &cv1.Job_Holding{Holding: &cv1.LibraryPath{RootId: src.Root.Bytes(), Rel: holdingRel(row.ID, row.Attempt, a.ext()).String()}}
	}
	return j, proof, nil
}

func appendNew(names []string, name string) []string {
	if slices.Contains(names, name) {
		return names
	}
	return append(names, name)
}

// insideHours is whether local's minute of the day is inside span,
// which may run past midnight.
func insideHours(span setting.Span, local time.Time) bool {
	m := local.Hour()*60 + local.Minute()
	if span.Start < span.End {
		return m >= span.Start && m < span.End
	}
	return m >= span.Start || m < span.End
}

// pausedBy names the Media Servers whose video transcodes paused the
// run, at most eight.
func pausedBy(ctx context.Context, m *move) error {
	ts, err := m.c.cfg.TranscodingOn(ctx, m.tx, *m.row.Node)
	if err != nil {
		return fmt.Errorf("read the Media Servers on the Node: %w", err)
	}
	m.row.PausedBy = nil
	for _, t := range ts {
		if t.Known && t.Now && len(m.row.PausedBy) < maxDevices {
			m.row.PausedBy = append(m.row.PausedBy, capName(t.Name))
		}
	}
	return nil
}
