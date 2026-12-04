package requestsapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/works"
)

var librarySorts = map[string]requests.LibrarySort{"added": requests.LibraryAdded, "title": requests.LibraryTitle}

func listMemberLibrary(n Owner) func(context.Context, identity.Account, *libraryInput) (*libraryPageOutput, error) {
	return func(ctx context.Context, by identity.Account, in *libraryInput) (*libraryPageOutput, error) {
		ask := requests.LibraryAsk{Query: in.Q, Sort: librarySorts[in.Sort], Limit: in.Limit, After: in.Cursor}
		if in.ContentType != "" {
			t := works.TypeID(in.ContentType)
			ask.Type = &t
		}
		p, err := owned(n).Library(ctx, by, ask)
		if errors.Is(err, requests.ErrBadCursor) {
			return nil, staleCursor
		}
		if err != nil {
			return nil, answer(err)
		}
		m, out := minted(n), libraryPage{Rows: make([]libraryRow, len(p.Rows)), Next: p.Next}
		for i, s := range p.Rows {
			out.Rows[i] = libraryRow{
				ContentType: string(s.Ref.Type), Key: string(s.Ref.Key), Label: s.Row.Label, Year: yearOf(s.Row.Values),
				Poster: urlOrNull(m, s.Row.Poster), Cuts: s.Cuts, AddedAt: s.AddedAt, Standing: standingOf(s.Standing),
			}
		}
		return &libraryPageOutput{Body: out}, nil
	}
}
