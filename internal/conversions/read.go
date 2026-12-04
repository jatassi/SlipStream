package conversions

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/files"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/transfers/source"
)

// reading is what a Conversion reads: its source file, or the seeding
// original an adjusted file was made from while its Grab's download is
// held.
type reading struct {
	src  files.Located
	grab storage.UUID
	seed *Seed
}

func (c *Conversions) readingOf(ctx context.Context, r storage.Reader[storage.Library], row Row, src files.Located, a aim) (reading, error) {
	out := reading{src: src, grab: row.Grab}
	if !a.fromSeed(src) {
		return out, nil
	}
	seeds, err := c.cfg.Seeds.Of(ctx, r, []files.ID{src.ID})
	if err != nil {
		return reading{}, fmt.Errorf("read the file's download: %w", err)
	}
	if s, ok := seeds[src.ID]; ok {
		out.seed = &s
	}
	return out, nil
}

// node is where the read lies.
func (rd reading) node() role.NodeID {
	if rd.seed != nil {
		return rd.seed.Node
	}
	return rd.src.Node
}

func (rd reading) size() int64 {
	if rd.seed != nil {
		return rd.seed.Size
	}
	return rd.src.Size
}

// scratch is the read's copy under node's scratch folder.
func (rd reading) scratch() string {
	if rd.seed != nil {
		return seedScratch(rd.grab)
	}
	return scratchSource(rd.src)
}

// input is the job's input on node: the read where it lies, else its
// copy.
func (rd reading) input(j *cv1.Job, node role.NodeID) {
	switch {
	case rd.node() != node:
		j.Input = &cv1.Job_Scratch{Scratch: rd.scratch()}
	case rd.seed != nil:
		t := rd.seed.Ref
		j.Input = &cv1.Job_Seed{Seed: &cv1.Seed{Ref: &cv1.Seed_Torrent{Torrent: &cv1.Torrent{InfoHash: t.Hash[:], File: uint32(t.File)}}}} //nolint:gosec // a torrent's file index
	default:
		j.Input = &cv1.Job_Library{Library: &cv1.LibraryPath{RootId: rd.src.Root.Bytes(), Rel: rd.src.Rel.String()}}
	}
}

// copyTo is the Transfer that copies the read to node's scratch folder.
func (rd reading) copyTo(node role.NodeID) transfers.Request {
	r := transfers.Request{
		Purpose: transfers.Conversion, Job: sourceJob(node, rd.src.ID), Source: rd.node(),
		Destination: transfers.Scratch{Node: node, Name: rd.scratch()}, Priority: transfers.Low,
		Files: []transfers.FileRequest{{Name: rd.src.Name, Source: source.Library{Root: [16]byte(rd.src.Root.Bytes()), Rel: rd.src.Rel.String()}, Size: rd.src.Size}},
	}
	if rd.seed != nil {
		r.Job, r.Files[0].Source, r.Files[0].Size = seedJob(node, rd.grab), rd.seed.Ref, rd.seed.Size
	}
	return r
}

// seedJob is a seeding original's copy's Transfer job: one per Node and
// Grab.
func seedJob(node role.NodeID, grab storage.UUID) string {
	return "src/" + node.String() + "/g-" + grab.String()
}

func seedScratch(grab storage.UUID) string { return "in/g-" + grab.String() }
