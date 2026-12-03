package requests

import (
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type LibrarySort uint8

const (
	LibraryAdded LibrarySort = iota
	LibraryTitle
)

type LibraryAsk struct {
	Type *works.TypeID
	// Query matches stored titles, never the catalog.
	Query string
	Sort  LibrarySort
	// Limit is 1 to 50.
	Limit int
	// After is the opaque cursor, ErrBadCursor when this sort didn't make it.
	After string
}

// Shelved is one library row.
type Shelved struct {
	Ref     WorkRef
	Row     works.Row
	AddedAt time.Time
	// Cuts are the Edition names beyond Standard with a Playable file.
	Cuts     []string
	Standing Standing
}

type LibraryPage struct {
	Rows []Shelved
	// Next is "" on the last page.
	Next string
}

var ErrBadCursor = errors.New("the cursor is not from this list")

var pageSorts = map[LibrarySort]files.PageSort{LibraryAdded: files.PageAdded, LibraryTitle: files.PageTitle}

var cursorTags = map[LibrarySort]string{LibraryAdded: "added", LibraryTitle: "title"}

// Library is a page of the Works of ask's types that by can watch now, by
// ask's sort. It never counts against by's searches. A Work the page's SQL
// saw with a live file but whose readiness holds no Playable Item drops,
// so a page can hold fewer than ask.Limit and still have a next one.
// Library errors: ErrNotRequestable (the type is off, or none is on) and
// ErrBadCursor.
func (s *Requests) Library(ctx context.Context, by identity.Account, ask LibraryAsk) (LibraryPage, error) {
	snap, err := s.wait(ctx)
	if err != nil {
		return LibraryPage{}, err
	}
	types, err := s.searchable(ctx, ask.Type)
	if err != nil {
		return LibraryPage{}, err
	}
	var page LibraryPage
	err = s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		pa := files.PageAsk{Types: types, Sort: pageSorts[ask.Sort], Limit: ask.Limit}
		var err error
		if pa.After, err = keyAfter(ctx, r, ask.Sort, ask.After); err != nil {
			return err
		}
		if ask.Query != "" {
			if pa.Only, err = s.cfg.Works.MatchIn(ctx, r, ask.Query, ask.Type); err != nil || len(pa.Only) == 0 {
				return err
			}
		}
		shelf, err := s.cfg.Files.ReadyPage(ctx, r, pa)
		if err != nil || len(shelf) == 0 {
			return err
		}
		if page.Rows, err = s.shelved(ctx, r, snap, by.Profile().ID, shelf); err != nil {
			return err
		}
		if len(shelf) == ask.Limit {
			page.Next = shelfCursor(ask.Sort, shelf[len(shelf)-1].Work)
		}
		return nil
	})
	return page, err
}

// shelved is each Work of shelf with a Playable Item, with its row, its
// cuts and where it stands for caller.
func (s *Requests) shelved(ctx context.Context, r storage.Reader[storage.Library], snap *snapshot, caller identity.AccountID, shelf []files.Shelf) ([]Shelved, error) {
	ids := make([]works.WorkID, len(shelf))
	for i, sh := range shelf {
		ids[i] = sh.Work
	}
	ready, err := s.cfg.Files.Readiness(ctx, r, works.Only(ids))
	if err != nil {
		return nil, err
	}
	rows, err := s.cfg.Works.RowsIn(ctx, r, works.Scope{Works: ids})
	if err != nil {
		return nil, err
	}
	byID := make(map[works.WorkID]works.Row, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	known, err := s.cfg.Targets.CutsIn(ctx, r)
	if err != nil {
		return nil, err
	}
	var out []Shelved
	for _, sh := range shelf {
		w, ref := ready[sh.Work], WorkRef{Type: sh.Type, Key: sh.Catalog}
		st := snap.standingOf(ref, sh.Work, &w, Release{}, caller)
		if st.Availability != AvailabilityPlayable && st.Availability != AvailabilityPartly {
			continue
		}
		out = append(out, Shelved{Ref: ref, Row: byID[sh.Work], AddedAt: sh.At.AddedAt.Time(), Cuts: liveCuts(w, known), Standing: st})
	}
	return out, nil
}

// liveCuts is the name of each cut but Standard that a Playable file of
// w's live Items holds, in tree order.
func liveCuts(w files.WorkReadiness, known targets.Cuts) []string {
	var keys []release.CutKey
	for _, it := range w.Tree.Items {
		if !it.Live() {
			continue
		}
		for _, k := range w.Items[it.ID].Cuts {
			if !slices.Contains(keys, k) {
				keys = append(keys, k)
			}
		}
	}
	return cutNames(known, keys)
}

// shelfCursor names work as the last SQL row of a page in sort.
func shelfCursor(sort LibrarySort, work works.WorkID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(cursorTags[sort] + "|" + work.String()))
}

// keyAfter is the key in sort of the Work cursor names, nil for no
// cursor, and ErrBadCursor when sort didn't make it or its Work is gone.
func keyAfter(ctx context.Context, r storage.Reader[storage.Library], sort LibrarySort, cursor string) (*files.PageKey, error) {
	if cursor == "" {
		return nil, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, ErrBadCursor
	}
	tag, id, ok := strings.Cut(string(raw), "|")
	u, err := storage.ParseUUID(id)
	if !ok || err != nil || tag != cursorTags[sort] {
		return nil, ErrBadCursor
	}
	w, err := works.SummaryOf(ctx, r, works.WorkID{UUID: u})
	if errors.Is(err, works.ErrNoWork) {
		return nil, ErrBadCursor
	}
	if err != nil {
		return nil, err
	}
	return &files.PageKey{AddedAt: w.AddedAt, Title: w.SortLabel, Work: w.ID}, nil
}
