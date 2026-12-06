package requestsapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/works"
	"github.com/jatassi/slipstream/internal/worksapi"
)

func getMemberWork(n Owner) func(context.Context, identity.Account, *workInput) (*memberWorkOutput, error) {
	return func(ctx context.Context, by identity.Account, in *workInput) (*memberWorkOutput, error) {
		key, err := works.ParseKey(in.Key)
		if err != nil {
			return nil, api.Invalid.On("key", "Use a key from a search result.")
		}
		w, err := owned(n).Work(ctx, by, requests.WorkRef{Type: works.TypeID(in.ContentType), Key: key})
		if errors.Is(err, works.ErrNotFound) || errors.Is(err, works.ErrNotOnSource) {
			return nil, catalogNotFound.Because("Search again and pick one of the results.")
		}
		if err != nil {
			return nil, answer(err)
		}
		m := minted(n)
		out := memberWork{
			ContentType: string(w.Ref.Type), Key: string(w.Ref.Key), Label: w.Tree.Label, Year: yearOf(w.Tree.Fields),
			Overview: w.Overview, Poster: urlOrNull(m, w.Poster),
			Fields: worksapi.FieldsOf(m, w.Fields), Ratings: worksapi.RatingsOf(w.Tree.Ratings),
			InLibrary: !w.Standing.Work.IsZero(), Standing: standingOf(w.Standing), Grows: w.Grows,
			Levels: make([]workLevel, len(w.Levels)), Items: workItems(w.Items),
			Requests: make([]memberRequest, len(w.Requests)), OpenIn: make([]openIn, len(w.OpenIn)),
		}
		for i, l := range w.Levels {
			out.Levels[i] = workLevel{Key: string(l.Key), Label: l.Label, Aside: l.Aside, Items: workItems(l.Items)}
		}
		for i, s := range w.Requests {
			out.Requests[i] = memberRequestOf(m, s)
		}
		for i, o := range w.OpenIn {
			out.OpenIn[i] = openIn{Server: o.Server, App: o.App, URL: o.URL}
		}
		return &memberWorkOutput{Body: out}, nil
	}
}

func workItems(items []requests.WorkItem) []workItem {
	out := make([]workItem, len(items))
	for i, it := range items {
		out[i] = workItem{
			Key: string(it.Key), Label: it.Label, Code: it.Code, Playable: it.Playable, Released: it.Released,
			ReleaseDay: dayOrNull(it.ReleaseDay), Cuts: append([]string{}, it.Cuts...), Request: briefWire(it.Request),
		}
	}
	return out
}
