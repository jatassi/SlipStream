package conversions

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// ownBytes are the placements whose library file is a copy of its own, so
// a swap frees its bytes even while its download seeds.
var ownBytes = []string{"copy", "clone", "transfer", "converted"}

// Adjusts is what t's choices at version would adjust among the files of
// ws, or of every Work with preview: each unmade file filling t with no
// open adjustment, not adjusted at version, that the choices change. Each
// Work lists what it drops and adds, its seconds as the forecast runs it
// after the queue in Backfill, and its extra disk. It queues nothing.
func (s Seam) Adjusts(ctx context.Context, tx *storage.Tx[storage.Library], t targets.TargetID, version int,
	ws []works.WorkID, preview bool,
) (files.AdjustImpact, error) {
	c := s.Conversions()
	goals, err := goalsOf(ctx, tx)
	if err != nil {
		return files.AdjustImpact{}, err
	}
	target, ok := goals[t]
	if !ok || target.Steps == nil {
		return files.AdjustImpact{}, nil
	}
	ds, err := c.downloadedOf(ctx, tx, ws, preview)
	if err != nil {
		return files.AdjustImpact{}, err
	}
	open, err := openAdjustSources(ctx, db.New(tx))
	if err != nil {
		return files.AdjustImpact{}, err
	}
	var picked []adjustPick
	for _, d := range ds {
		if !slices.Contains(d.Fills, t) || open[d.File.ID] || d.File.Steps != nil && d.File.Steps.Version >= version {
			continue
		}
		src := encode.SourceOf(d.File.Media, d.File.Size)
		if a := encode.Adjust(target.Steps.Steps, src, targets.KeepOf(target), d.Original); a.Changes(src) {
			picked = append(picked, adjustPick{d: d, src: src, a: a})
		}
	}
	return c.adjustImpact(ctx, tx, t, target.Steps.Steps, picked)
}

type adjustPick struct {
	d   files.Downloaded
	src encode.Source
	a   encode.Adjusted
}

// extraBytes is the disk p's adjustment adds once swapped: its output,
// less the original's size when the original is a copy of its own or its
// download is gone, since the swap frees it.
func (p adjustPick) extraBytes(steps encode.Steps, held bool) int64 {
	bytes := p.a.AdjustBytes(p.src, steps)
	if !held || slices.Contains(ownBytes, p.d.PlacedBy) {
		bytes -= p.src.Size
	}
	return bytes
}

// downloadedOf is the downloaded files of ws, or of every Work with
// preview, in Work order.
func (c *Conversions) downloadedOf(ctx context.Context, r storage.Reader[storage.Library], ws []works.WorkID, preview bool) ([]files.Downloaded, error) {
	among := works.Only(ws)
	if preview {
		all, err := works.Summaries(ctx, r)
		if err != nil {
			return nil, fmt.Errorf("read the Works: %w", err)
		}
		ws = make([]works.WorkID, len(all))
		for i, s := range all {
			ws[i] = s.ID
		}
		among = works.Every(ws)
	}
	byWork, err := c.cfg.Files.Downloaded(ctx, r, among)
	if err != nil {
		return nil, fmt.Errorf("read the downloaded files: %w", err)
	}
	var out []files.Downloaded
	for _, w := range ws {
		out = append(out, byWork[w]...)
	}
	return out, nil
}

func (c *Conversions) adjustImpact(ctx context.Context, tx *storage.Tx[storage.Library], t targets.TargetID, steps encode.Steps, picked []adjustPick) (files.AdjustImpact, error) {
	var out files.AdjustImpact
	if len(picked) == 0 {
		return out, nil
	}
	pairs := make([]files.MadePair, len(picked))
	ids := make([]files.ID, len(picked))
	for i, p := range picked {
		pairs[i], ids[i] = files.MadePair{Work: p.d.Work, Source: p.d.File.ID, Target: t}, p.d.File.ID
	}
	seeds, err := c.cfg.Seeds.Of(ctx, tx, ids)
	if err != nil {
		return files.AdjustImpact{}, fmt.Errorf("read the held downloads: %w", err)
	}
	plans, err := c.forecastPairs(ctx, tx, ActionAdjust, pairs)
	if err != nil {
		return files.AdjustImpact{}, err
	}
	at := map[works.WorkID]int{}
	for i, p := range picked {
		k, ok := at[p.d.Work]
		if !ok {
			k, at[p.d.Work] = len(out.Works), len(out.Works)
			out.Works = append(out.Works, files.AdjustWork{Work: p.d.Work})
		}
		_, held := seeds[p.d.File.ID]
		bytes := p.extraBytes(steps, held)
		w := &out.Works[k]
		addTo(w, p.a.Did(), held)
		w.Seconds += plans[i].seconds
		w.Bytes += bytes
		out.Seconds += plans[i].seconds
		out.Bytes += bytes
		if n := plans[i].node; n != "" && !slices.Contains(out.Nodes, n) {
			out.Nodes = append(out.Nodes, n)
		}
	}
	summaries, err := works.SummariesOf(ctx, tx, slices.Collect(maps.Keys(at)))
	if err != nil {
		return files.AdjustImpact{}, fmt.Errorf("read the Works: %w", err)
	}
	for i, w := range out.Works {
		out.Works[i].Title = summaries[w.Work].Label
		if w.Lost {
			out.Lost++
		}
	}
	return out, nil
}

// addTo adds what one file's adjustment does to its Work's line: its
// dropped audio is lost once no held download keeps it.
func addTo(w *files.AdjustWork, did encode.Did, held bool) {
	for _, l := range did.DroppedLanguages {
		if !slices.Contains(w.Drops.Languages, l) {
			w.Drops.Languages = append(w.Drops.Languages, l)
		}
	}
	w.Drops.Commentary += did.DroppedCommentary
	for _, a := range did.Added {
		if !slices.Contains(w.Adds, a) {
			w.Adds = append(w.Adds, a)
		}
	}
	w.Lost = w.Lost || !held && (len(did.DroppedLanguages) > 0 || did.DroppedCommentary > 0)
}
