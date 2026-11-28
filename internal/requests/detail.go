package requests

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Placement is a Work's Profile and root, nil where none is set.
type Placement struct {
	Profile *targets.ProfileID
	Root    *roots.ID
}

// Detail is one Request as the approval sheet reads it.
type Detail struct {
	Row
	InLibrary bool
	// Defaults are what an approval gives a new Work.
	Defaults Placement
	// Work is the Work's own, nil when it isn't in the library.
	Work *Placement
	// SearchItems is how many Items "Approve and search by hand" opens.
	SearchItems int
}

// Detail is Request id with what approving it would do: the Work's own
// Profile and root when its key is in the library, else the type's
// defaults and the Work as an add would make it.
func (s *Requests) Detail(ctx context.Context, by identity.Admin, id ID) (Detail, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Detail{}, err
	}
	row, ok := snap.rows[id]
	if !ok {
		return Detail{}, ErrNotFound
	}
	d := Detail{Row: *row}
	var tree works.Tree
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		if d.Defaults, err = defaultsIn(ctx, r, row.Type); err != nil {
			return err
		}
		w, held, err := works.SummaryByKeyIn(ctx, r, row.Type, row.Key)
		if err != nil || !held {
			return err
		}
		d.InLibrary = true
		if d.Work, err = placementIn(ctx, r, w.ID); err != nil {
			return err
		}
		trees, err := works.OutlinesIn(ctx, r, works.Only([]works.WorkID{w.ID}))
		if err != nil {
			return err
		}
		tree = trees[0]
		return nil
	})
	if err != nil {
		return Detail{}, err
	}
	if !d.InLibrary {
		pv, err := s.cfg.Composer.Preview(ctx, by, row.Type, row.Key)
		if err != nil {
			return Detail{}, err
		}
		tree = pv.Tree
	}
	within, _ := row.Picks.Within().Resolve(tree)
	items, err := tree.ItemsWithin(within)
	if err != nil {
		return Detail{}, err
	}
	d.SearchItems = len(items)
	return d, nil
}

// defaultsIn is the Profile and root an approval gives a new Work of t.
func defaultsIn(ctx context.Context, r storage.Reader[storage.Library], t works.TypeID) (Placement, error) {
	var out Placement
	profile, err := targets.ProfileIn(ctx, r, t, nil)
	switch {
	case err == nil:
		out.Profile = &profile
	case !errors.Is(err, targets.ErrNoProfile):
		return Placement{}, err
	}
	root, ok, err := roots.DefaultIn(ctx, r, t)
	if ok {
		out.Root = &root
	}
	return out, err
}

// placementIn is Work w's own Profile and root.
func placementIn(ctx context.Context, r storage.Reader[storage.Library], w works.WorkID) (*Placement, error) {
	goals, err := targets.GoalsIn(ctx, r, w)
	if err != nil {
		return nil, err
	}
	out := &Placement{Profile: &goals.Profile.ID}
	homes, err := roots.HomesOf(ctx, r, works.Only([]works.WorkID{w}))
	if root, ok := homes[w]; ok {
		out.Root = &root
	}
	return out, err
}
