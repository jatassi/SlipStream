package requestsapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/works"
)

func owned(n Owner) *requests.Requests {
	s, ok := n.Requests()
	if !ok {
		panic("requestsapi: a Requests operation ran on a Node that is no Controller")
	}
	return s
}

func minted(n Owner) artwork.Minter {
	m, ok := n.Minter()
	if !ok {
		panic("requestsapi: a Requests operation ran on a Node that is no Controller")
	}
	return m
}

func urlOrNull(m artwork.Minter, r artwork.Ref) *string {
	if r.IsZero() {
		return nil
	}
	return new(m.URL(r))
}

func searchRequestable(n Owner) func(context.Context, identity.Account, *searchInput) (*searchOutput, error) {
	return func(ctx context.Context, by identity.Account, in *searchInput) (*searchOutput, error) {
		t := works.TypeID(in.ContentType)
		searched, err := owned(n).Search(ctx, by, requests.Searching{Type: &t, Query: in.Query})
		if err != nil {
			return nil, answer(err)
		}
		m, out := minted(n), searchResults{Results: make([]found, len(searched.Found))}
		for i, f := range searched.Found {
			c := f.Candidate
			out.Results[i] = found{
				Key: string(c.Key), Label: c.Label, Year: yearOf(c.Fields), Poster: urlOrNull(m, c.Poster), Overview: c.Overview, WorkID: workIDOf(c.WorkID),
				Availability: availabilityWord(f.Standing.Availability), Request: briefWire(f.Standing.Request),
			}
		}
		return &searchOutput{Body: out}, nil
	}
}

func getRequestable(n Owner) func(context.Context, identity.Account, *catalogInput) (*sheetOutput, error) {
	return func(ctx context.Context, by identity.Account, in *catalogInput) (*sheetOutput, error) {
		key, err := works.ParseKey(in.Key)
		if err != nil {
			return nil, api.Invalid.On("key", "Use a key from a search result.")
		}
		sh, err := owned(n).Sheet(ctx, by, works.TypeID(in.ContentType), key)
		if errors.Is(err, works.ErrNotFound) || errors.Is(err, works.ErrNotOnSource) {
			return nil, catalogNotFound.Because("Search again and pick one of the results.")
		}
		if err != nil {
			return nil, answer(err)
		}
		out := sheet{
			ContentType: string(sh.Type), Key: string(sh.Key), Label: sh.Label, Grows: sh.Grows,
			Levels: make([]sheetLevel, len(sh.Levels)), Items: sheetItems(sh.Items),
		}
		if sh.Work != nil {
			out.WorkID = workIDOf(*sh.Work)
		}
		for i, l := range sh.Levels {
			out.Levels[i] = sheetLevel{Key: string(l.Key), Label: l.Label, Aside: l.Aside, Items: sheetItems(l.Items)}
		}
		return &sheetOutput{Body: out}, nil
	}
}

func sheetItems(items []requests.SheetItem) []sheetItem {
	out := make([]sheetItem, len(items))
	for i, it := range items {
		out[i] = sheetItem{Key: string(it.Key), Label: it.Label, Playable: it.Playable, Monitored: it.Monitored, Released: it.Released}
		if !it.ReleaseDay.IsZero() {
			out[i].ReleaseDay = new(it.ReleaseDay.Format("2006-01-02"))
		}
		if r := it.Request; r != nil {
			out[i].Request = api.Some(itemRequest{ID: r.ID.String(), Mine: r.Mine, Following: r.Following})
		}
	}
	return out
}

func briefWire(b *requests.Brief) api.Nullable[brief] {
	if b == nil {
		return api.Nullable[brief]{}
	}
	return api.Some(brief{ID: b.ID.String(), Stage: stageWord(b.Stage), Mine: b.Mine, Following: b.Following})
}

func workIDOf(id works.WorkID) *string {
	if id.IsZero() {
		return nil
	}
	return new(id.String())
}

// yearOf is a result's year field, nil when it has none.
func yearOf(fields []works.FieldValue) *int {
	for _, f := range fields {
		if f.Key == "year" && f.Kind == works.KindNumber {
			return new(int(f.Number))
		}
	}
	return nil
}
