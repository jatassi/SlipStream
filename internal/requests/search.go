package requests

import (
	"context"
	"slices"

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
	if in.Type == nil {
		return Searched{}, ErrNotRequestable
	}
	t := *in.Type
	snap, err := s.asking(ctx, by, t)
	if err != nil {
		return Searched{}, err
	}
	cands, err := s.cfg.Works.SearchForMember(ctx, by, t, in.Query)
	if err != nil {
		return Searched{}, err
	}
	var held []works.WorkID
	for _, c := range cands {
		if !c.WorkID.IsZero() {
			held = append(held, c.WorkID)
		}
	}
	out := make([]Found, len(cands))
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var ready map[works.WorkID]files.WorkReadiness
		if len(held) > 0 {
			var err error
			if ready, err = s.cfg.Files.Readiness(ctx, r, works.Only(held)); err != nil {
				return err
			}
		}
		for i, c := range cands {
			active, err := activeIn(ctx, r, t, c.Key)
			if err != nil {
				return err
			}
			w, inLibrary := ready[c.WorkID]
			out[i] = Found{Ref: WorkRef{Type: t, Key: c.Key}, Candidate: c, Standing: Standing{
				Work:         c.WorkID,
				Availability: availabilityOf(w, inLibrary, len(active) > 0),
				Request:      snap.brief(active, by.Profile().ID),
			}}
		}
		return nil
	})
	return Searched{Found: out}, err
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

// brief is the Request of active the caller made or follows, else the
// earliest, nil for none.
func (s *snapshot) brief(active []stored, caller identity.AccountID) *Brief {
	if len(active) == 0 {
		return nil
	}
	pick := active[0]
	if i := slices.IndexFunc(active, func(a stored) bool { return involves(a, caller) }); i >= 0 {
		pick = active[i]
	}
	return s.briefOf(pick, caller)
}

// briefOf is a with the last pass's stage, nil while no pass has read it.
func (s *snapshot) briefOf(a stored, caller identity.AccountID) *Brief {
	row, ok := s.rows[a.ID]
	if !ok {
		return nil
	}
	return &Brief{ID: a.ID, Stage: row.Reading.Stage, Mine: made(a, caller), Following: follows(a, caller)}
}

func made(a stored, caller identity.AccountID) bool {
	return a.Requester != nil && *a.Requester == caller
}

func follows(a stored, caller identity.AccountID) bool {
	return slices.ContainsFunc(a.Watchers, func(w Watcher) bool { return w.Account == caller })
}

func involves(a stored, caller identity.AccountID) bool { return made(a, caller) || follows(a, caller) }
