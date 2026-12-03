package requests

import (
	"context"
	"errors"
	"maps"
	"slices"
	"sync"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type Availability uint8

const (
	AvailabilityNone Availability = iota
	AvailabilityPartly
	AvailabilityRequested
	AvailabilityPlayable
)

type Searching struct {
	// Type is nil for every requestable type that is on.
	Type  *works.TypeID
	Query string
}

type Found struct {
	Ref       WorkRef
	Candidate works.Candidate
	Standing  Standing
}

type Searched struct {
	// Found is by type in status order, catalog order within a type.
	Found []Found
	// Missing are the types whose catalog failed while another answered.
	Missing []works.TypeID
}

// Search errors: ErrNotRequestable (the type is off, or none is on),
// *TooOftenError, and works.ErrUnavailable or works.ErrRefused when every
// type's catalog failed.
func (s *Requests) Search(ctx context.Context, by identity.Account, in Searching) (Searched, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return Searched{}, err
	}
	types, err := s.searchable(ctx, in.Type)
	if err != nil {
		return Searched{}, err
	}
	got, missing, err := s.candidates(ctx, by, snap, types, in.Query)
	if err != nil {
		return Searched{}, err
	}
	out := Searched{Missing: missing}
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		out.Found, err = s.found(ctx, r, snap, by.Profile().ID, types, got)
		return err
	})
	return out, err
}

// candidates is the catalog's candidates of query for each of types, from
// the cache, and from the catalog for the types it misses, which count
// once against by's searches a minute. missing are the types whose catalog
// failed while another answered.
func (s *Requests) candidates(ctx context.Context, by identity.Account, snap *snapshot, types []works.TypeID, query string) (got map[works.TypeID][]works.Candidate, missing []works.TypeID, err error) {
	q := normalized(query)
	got, missed := s.suggest.lookup(types, q)
	if len(missed) == 0 {
		return got, nil, nil
	}
	if err := s.searches.take(by, snap.settings.SearchesAMinute); err != nil {
		return nil, nil, err
	}
	fetched, failed := s.fetchAll(context.WithoutCancel(ctx), by, missed, query)
	s.suggest.store(q, fetched)
	maps.Copy(got, fetched)
	for _, t := range missed {
		err, ok := failed[t]
		switch {
		case !ok:
		case !errors.Is(err, works.ErrUnavailable) && !errors.Is(err, works.ErrRefused):
			return nil, nil, err
		default:
			missing = append(missing, t)
		}
	}
	if len(missing) == len(types) {
		return nil, nil, failed[types[0]]
	}
	return got, missing, nil
}

// found is each listed candidate of got, by type in types' order, with
// where it stands for caller in r.
func (s *Requests) found(ctx context.Context, r storage.Reader[storage.Library], snap *snapshot, caller identity.AccountID, types []works.TypeID, got map[works.TypeID][]works.Candidate) ([]Found, error) {
	held, err := heldIn(ctx, r, got)
	if err != nil {
		return nil, err
	}
	var ready map[works.WorkID]files.WorkReadiness
	if len(held) > 0 {
		if ready, err = s.cfg.Files.Readiness(ctx, r, works.Only(slices.Collect(maps.Values(held)))); err != nil {
			return nil, err
		}
	}
	today := s.cfg.Clock()
	var out []Found
	for _, t := range types {
		for _, c := range got[t] {
			if c.Unlisted {
				continue
			}
			ref := WorkRef{Type: t, Key: c.Key}
			var w *files.WorkReadiness
			if rd, ok := ready[held[ref]]; ok {
				w = &rd
			}
			out = append(out, Found{Ref: ref, Candidate: c, Standing: snap.standingOf(ref, held[ref], w, catalogRelease(c, today), caller)})
		}
	}
	return out, nil
}

// searchable is t when Members can request it and it is on, or with t nil
// every requestable type that is on, in status order. It is
// ErrNotRequestable when that leaves none.
func (s *Requests) searchable(ctx context.Context, t *works.TypeID) ([]works.TypeID, error) {
	if t != nil {
		if err := s.askable(ctx, *t); err != nil {
			return nil, err
		}
		return []works.TypeID{*t}, nil
	}
	var on []works.TypeID
	for _, t := range s.cfg.Requestable {
		ok, err := works.Enabled(ctx, s.cfg.Library, t)
		if err != nil {
			return nil, err
		}
		if ok {
			on = append(on, t)
		}
	}
	if len(on) == 0 {
		return nil, ErrNotRequestable
	}
	return on, nil
}

// fetchAll is each of ts's catalog candidates for query, the types read
// side by side, with their WorkIDs zeroed, and the error of each type that
// failed. The caller detaches ctx, so an aborted call still stores what it
// was counted for; works' own Timings.Fetch bounds each read.
func (s *Requests) fetchAll(ctx context.Context, by identity.Account, ts []works.TypeID, query string) (fetched map[works.TypeID][]works.Candidate, failed map[works.TypeID]error) {
	cands, errs := make([][]works.Candidate, len(ts)), make([]error, len(ts))
	var read sync.WaitGroup
	for i, t := range ts {
		read.Go(func() {
			cands[i], errs[i] = s.cfg.Works.SearchForMember(ctx, by, t, query)
			for j := range cands[i] {
				cands[i][j].WorkID = works.WorkID{}
			}
		})
	}
	read.Wait()
	fetched, failed = map[works.TypeID][]works.Candidate{}, map[works.TypeID]error{}
	for i, t := range ts {
		if errs[i] != nil {
			failed[t] = errs[i]
			continue
		}
		fetched[t] = cands[i]
	}
	return fetched, failed
}

// heldIn is the library's Work of each candidate of got it holds.
func heldIn(ctx context.Context, r storage.Reader[storage.Library], got map[works.TypeID][]works.Candidate) (map[WorkRef]works.WorkID, error) {
	held := map[WorkRef]works.WorkID{}
	for t, cands := range got {
		for _, c := range cands {
			sum, ok, err := works.SummaryByKeyIn(ctx, r, t, c.Key)
			if err != nil {
				return nil, err
			}
			if ok {
				held[WorkRef{Type: t, Key: c.Key}] = sum.ID
			}
		}
	}
	return held, nil
}

// asking waits for the first pass, then checks that by may ask for t now
// and counts the call against the searches a minute.
func (s *Requests) asking(ctx context.Context, by identity.Account, t works.TypeID) (*snapshot, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.askable(ctx, t); err != nil {
		return nil, err
	}
	return snap, s.searches.take(by, snap.settings.SearchesAMinute)
}

// askable is ErrNotRequestable unless Members can ask for t and it is on.
func (s *Requests) askable(ctx context.Context, t works.TypeID) error {
	if !slices.Contains(s.cfg.Requestable, t) {
		return ErrNotRequestable
	}
	on, err := works.Enabled(ctx, s.cfg.Library, t)
	switch {
	case err != nil:
		return err
	case !on:
		return ErrNotRequestable
	}
	return nil
}

// activeIn is every active Request for (t, key) in r, earliest first, with
// its picks and Watchers.
func activeIn(ctx context.Context, r storage.Reader[storage.Library], t works.TypeID, key works.Key) ([]stored, error) {
	joined, err := db.New(r).ListActiveByKey(ctx, db.ListActiveByKeyParams{ContentType: t, WorkKey: key})
	if err != nil || len(joined) == 0 {
		return nil, err
	}
	var ids []ID
	for _, j := range joined {
		if !slices.Contains(ids, j.RequestsRequest.ID) {
			ids = append(ids, j.RequestsRequest.ID)
		}
	}
	rows, err := loadStored(ctx, r, false, ids)
	if err != nil {
		return nil, err
	}
	out, _, err := storedOf(ctx, r, rows)
	return out, err
}

func made(a stored, caller identity.AccountID) bool {
	return a.Requester != nil && *a.Requester == caller
}

func follows(a stored, caller identity.AccountID) bool {
	return slices.ContainsFunc(a.Watchers, func(w Watcher) bool { return w.Account == caller })
}

func involves(a stored, caller identity.AccountID) bool { return made(a, caller) || follows(a, caller) }
