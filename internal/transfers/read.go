package transfers

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jatassi/slipstream/internal/bencode"
	tv1 "github.com/jatassi/slipstream/internal/pb/slipstream/transfer/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/transfers/internal/ledger"
	"github.com/jatassi/slipstream/internal/transfers/source"
)

var ErrNotFound = errors.New("no Transfer has that id")

type Filter struct {
	// Node is a Transfer's source or destination Node, zero for every
	// Node.
	Node role.NodeID
	// Source is a torrent one of its files comes from, nil for any.
	Source *bencode.InfoHash
}

func (f Filter) matches(v View) bool {
	if !f.Node.IsZero() && v.Source != f.Node && v.DestNode != f.Node {
		return false
	}
	return f.Source == nil || slices.ContainsFunc(v.Files, func(file File) bool {
		t, ok := file.Source.(source.Torrent)
		return ok && t.Hash == *f.Source
	})
}

// List is every Transfer f matches, in (Created, ID) order.
func (t *Transfers) List(ctx context.Context, f Filter) ([]View, error) {
	j, err := t.judgeNow(ctx, t.cfg.Board())
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(j.views, func(v View) bool { return !f.matches(v) }), nil
}

// Get is Transfer id, ErrNotFound when no record has it.
func (t *Transfers) Get(ctx context.Context, id ID) (View, error) {
	j, err := t.judgeNow(ctx, t.cfg.Board())
	if err != nil {
		return View{}, err
	}
	v, ok := j.view(id)
	if !ok {
		return View{}, ErrNotFound
	}
	return v, nil
}

// ViewsOf is p's Transfer for each of jobs that has one.
func (t *Transfers) ViewsOf(ctx context.Context, p PurposeKind, jobs []string) (map[string]View, error) {
	j, err := t.judgeNow(ctx, t.cfg.Board())
	if err != nil {
		return nil, err
	}
	out := map[string]View{}
	for _, v := range j.views {
		if v.Purpose == p && slices.Contains(jobs, v.Job) {
			out[v.Job] = v
		}
	}
	return out, nil
}

// Board is the roster now.
func (t *Transfers) Board() Board { return t.cfg.Board() }

// Speeds is every pair's recent speed and last route.
func (t *Transfers) Speeds(ctx context.Context) ([]Pair, error) {
	var rows []ledger.Pair
	err := t.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		var err error
		rows, err = ledger.New(rd).ListPairs(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]Pair, len(rows))
	for i, row := range rows {
		out[i] = pairOf(row)
	}
	return out, nil
}

// Routes is each pair's last route that moved bytes, read in rd, keyed
// by (source, destination). A pair with no route is left out.
func Routes(ctx context.Context, rd storage.Reader[storage.Library]) (map[[2]role.NodeID]Pair, error) {
	rows, err := ledger.New(rd).ListPairs(ctx)
	if err != nil {
		return nil, err
	}
	out := map[[2]role.NodeID]Pair{}
	for _, row := range rows {
		if row.Route != nil {
			out[[2]role.NodeID{row.SourceNode, row.DestinationNode}] = pairOf(row)
		}
	}
	return out, nil
}

func pairOf(row ledger.Pair) Pair {
	p := Pair{Source: row.SourceNode, Destination: row.DestinationNode, Rate: row.Rate, RateAt: row.RateAt.Time()}
	if row.Route != nil {
		p.Route, p.RouteAt = tv1.Route(*row.Route), row.RouteAt.Time() //nolint:gosec // G115: the column checks it is 1, 2, 3 or 5
	}
	return p
}

// Rates is each pair's recent speed in bytes a second, read in rd, keyed
// by (source, destination). A pair with no measurement is left out.
func Rates(ctx context.Context, rd storage.Reader[storage.Library]) (map[[2]role.NodeID]float64, error) {
	rows, err := ledger.New(rd).ListPairs(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[[2]role.NodeID]float64, len(rows))
	for _, row := range rows {
		out[[2]role.NodeID{row.SourceNode, row.DestinationNode}] = float64(row.Rate)
	}
	return out, nil
}

// JobNames is the name in words of each of vs' jobs, by Transfer, as its
// purpose's Names reads it.
func (t *Transfers) JobNames(ctx context.Context, vs []View) (map[ID]string, error) {
	jobs := map[PurposeKind][]string{}
	for _, v := range vs {
		jobs[v.Purpose] = append(jobs[v.Purpose], v.Job)
	}
	out := make(map[ID]string, len(vs))
	err := t.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[storage.Library]) error {
		names := map[PurposeKind]map[string]string{}
		for kind, js := range jobs {
			var err error
			if names[kind], err = t.purposes[kind].Names(ctx, rd, js); err != nil {
				return fmt.Errorf("name the %s jobs: %w", kind, err)
			}
		}
		for _, v := range vs {
			out[v.ID] = names[v.Purpose][v.Job]
		}
		return nil
	})
	return out, err
}
