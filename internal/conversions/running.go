package conversions

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/conversions/internal/db"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Running is every Conversion placed on a Node, which an update's stop
// puts back in the queue.
func (c *Conversions) Running(ctx context.Context, r storage.Reader[storage.Library]) ([]jobs.Job, error) {
	q := db.New(r)
	placed, err := q.ListPlacedNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the Nodes holding Conversions: %w", err)
	}
	names, err := nodeNames(ctx, r)
	if err != nil {
		return nil, err
	}
	var rows []db.ConversionsConversion
	for _, n := range placed {
		on, err := q.ListOnNode(ctx, n)
		if err != nil {
			return nil, fmt.Errorf("read the Conversions on a Node: %w", err)
		}
		rows = append(rows, on...)
	}
	ws := make([]works.WorkID, len(rows))
	for i, row := range rows {
		ws[i] = row.WorkID
	}
	titles, err := works.SummariesOf(ctx, r, ws)
	if err != nil {
		return nil, fmt.Errorf("read the Works: %w", err)
	}
	out := make([]jobs.Job, len(rows))
	for i, row := range rows {
		out[i] = jobs.Job{Kind: "conversion", Label: titles[row.WorkID].Label, Node: names[row.NodeID]}
	}
	return out, nil
}

// RunningOn names each Node a Conversion is placed on.
func (c *Conversions) RunningOn(ctx context.Context, r storage.Reader[storage.Library]) ([]string, error) {
	placed, err := db.New(r).ListPlacedNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the Nodes holding Conversions: %w", err)
	}
	names, err := nodeNames(ctx, r)
	if err != nil {
		return nil, err
	}
	out := make([]string, len(placed))
	for i, n := range placed {
		out[i] = names[n]
	}
	return out, nil
}

// PutBackAll queues every placed Conversion again and moves every pinned
// retry on, in tx: an update stops them, which isn't a failure.
func (c *Conversions) PutBackAll(ctx context.Context, tx *storage.Tx[storage.Library]) error {
	placed, err := db.New(tx).ListPlacedNodes(ctx)
	if err != nil {
		return fmt.Errorf("read the Nodes holding Conversions: %w", err)
	}
	for _, n := range placed {
		if err := c.putBack(ctx, tx, n); err != nil {
			return err
		}
		if err := c.unpin(ctx, tx, n); err != nil {
			return err
		}
	}
	return nil
}

func nodeNames(ctx context.Context, r storage.Reader[storage.Library]) (map[nodes.ID]string, error) {
	named, err := nodes.Names(ctx, r)
	if err != nil {
		return nil, err
	}
	out := make(map[nodes.ID]string, len(named))
	for _, n := range named {
		out[n.ID] = n.Name
	}
	return out, nil
}
