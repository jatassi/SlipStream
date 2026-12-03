package requestsapi

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/grabs"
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
		var q requests.Searching
		q.Query = in.Query
		if in.ContentType != "" {
			t := works.TypeID(in.ContentType)
			q.Type = &t
		}
		searched, err := owned(n).Search(ctx, by, q)
		if err != nil {
			return nil, answer(err)
		}
		m, out := minted(n), searchResults{Results: make([]found, len(searched.Found)), Missing: make([]string, len(searched.Missing))}
		for i, f := range searched.Found {
			c := f.Candidate
			out.Results[i] = found{
				ContentType: string(f.Ref.Type), Key: string(c.Key), Label: c.Label, Year: yearOf(c.Fields), Poster: urlOrNull(m, c.Poster), Overview: c.Overview,
				Standing: standingOf(f.Standing),
			}
		}
		for i, t := range searched.Missing {
			out.Missing[i] = string(t)
		}
		return &searchOutput{Body: out}, nil
	}
}

func standingOf(s requests.Standing) standing {
	out := standing{
		WorkID: workIDOf(s.Work), Availability: availabilityWord(s.Availability),
		Ready:      ready{Levels: make([]readyLevel, len(s.Ready.Levels)), Items: s.Ready.Items, Released: s.Ready.Released, Playable: s.Ready.Playable},
		Unreleased: s.Unreleased, ReleaseDay: dayOrNull(s.ReleaseDay), Request: briefWire(s.Request),
	}
	for i, l := range s.Ready.Levels {
		out.Ready.Levels[i] = readyLevel{Key: string(l.Key), Label: l.Label, Number: l.Number}
	}
	return out
}

func briefWire(b *requests.Brief) api.Nullable[brief] {
	if b == nil {
		return api.Nullable[brief]{}
	}
	return api.Some(brief{
		ID: b.ID.String(), Stage: stageWord(b.Stage), Delayed: b.Delayed, Unreleased: b.Unreleased, ReleaseDay: dayOrNull(b.ReleaseDay),
		Progress: progressOf(b.Progress), Gone: b.Gone, Mine: b.Mine, Following: b.Following, Requester: b.Requester,
	})
}

func progressOf(p *grabs.Progress) api.Nullable[progress] {
	if p == nil {
		return api.Nullable[progress]{}
	}
	return api.Some(progress{Done: p.Done, Total: p.Total})
}

func dayOrNull(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	return new(t.Format(time.DateOnly))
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
