package requests

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/requests/internal/picks"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// haveIn is what a create of (t, key) subtracts, read in r: the picks of
// each active Request of the key, earliest first, and the Playable and
// monitored Items of held, the Work under the key when it is in the
// library.
func (s *Requests) haveIn(ctx context.Context, r storage.Reader[storage.Library], t works.TypeID, key works.Key, held *works.Summary) (picks.Have, error) {
	rows, err := db.New(r).ListActiveByKey(ctx, db.ListActiveByKeyParams{ContentType: t, WorkKey: key})
	if err != nil {
		return picks.Have{}, err
	}
	have := picks.Have{Playable: map[works.Key]bool{}, Monitored: map[works.Key]bool{}}
	for _, row := range rows {
		id := row.RequestsRequest.ID.UUID
		if n := len(have.Active); n == 0 || have.Active[n-1].Request != id {
			have.Active = append(have.Active, picks.Named{Request: id, Levels: map[works.Key]bool{}, Items: map[works.Key]bool{}})
		}
		named := &have.Active[len(have.Active)-1]
		switch {
		case row.LevelKey != nil:
			named.Levels[*row.LevelKey] = true
		case row.ItemKey != nil:
			named.Items[*row.ItemKey] = true
		}
	}
	if held == nil {
		return have, nil
	}
	ready, err := s.cfg.Files.Readiness(ctx, r, works.Only([]works.WorkID{held.ID}))
	if err != nil {
		return picks.Have{}, err
	}
	w := ready[held.ID]
	for _, it := range w.Tree.Items {
		have.Playable[it.Key] = w.Items[it.ID].Playable
		have.Monitored[it.Key] = it.Monitored
	}
	return have, nil
}

// memberIn is a's request settings in r: auto-approve off and every
// default when a has no row.
func memberIn(ctx context.Context, r storage.Reader[storage.Library], a identity.AccountID) (Member, error) {
	row, err := db.New(r).GetMember(ctx, a)
	switch {
	case errors.Is(err, storage.ErrNoRows):
		return Member{}, nil
	case err != nil:
		return Member{}, err
	}
	var stored map[works.TypeID]*int64
	if err := json.Unmarshal([]byte(row.Limits), &stored); err != nil {
		return Member{}, fmt.Errorf("read the Request limits of Account %s: %w", a, err)
	}
	m := Member{AutoApprove: row.AutoApprove, Limits: make(map[works.TypeID]Limit, len(stored))}
	for t, weekly := range stored {
		if m.Limits[t], err = limitOf(weekly); err != nil {
			return Member{}, err
		}
	}
	return m, nil
}
