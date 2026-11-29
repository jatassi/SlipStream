package requestsapi

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

func requestID(s string) (requests.ID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return requests.ID{}, requestNotFound
	}
	return requests.ID{UUID: u}, nil
}

func requestIDs(ss []string) ([]requests.ID, error) {
	out := make([]requests.ID, len(ss))
	for i, s := range ss {
		u, err := storage.ParseUUID(s)
		if err != nil {
			return nil, api.Invalid.Fields(api.FieldError{Location: "body.ids", Message: "Send Request ids."})
		}
		out[i] = requests.ID{UUID: u}
	}
	return out, nil
}

func getRequest(n Owner) func(context.Context, identity.Admin, *idInput) (*detailOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *idInput) (*detailOutput, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		d, err := owned(n).Detail(ctx, by, id)
		if err != nil {
			return nil, answer(err)
		}
		return &detailOutput{Body: detailOf(minted(n), d)}, nil
	}
}

func approveRequest(n Owner) func(context.Context, identity.Admin, *approveInput) (*approvedOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *approveInput) (*approvedOutput, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		c, err := choicesOf(in)
		if err != nil {
			return nil, err
		}
		ap, err := owned(n).Approve(ctx, by, id, c)
		if err != nil {
			return nil, answer(err)
		}
		out := approved{Request: adminRequestOf(minted(n), ap.Request), WorkID: ap.Work.String(), ItemIDs: make([]string, len(ap.Items))}
		for i, it := range ap.Items {
			out.ItemIDs[i] = it.String()
		}
		return &approvedOutput{Body: out}, nil
	}
}

func choicesOf(in *approveInput) (requests.Choices, error) {
	b := in.Body
	c := requests.Choices{Future: b.Future}
	if b.Search == "by-hand" {
		c.Search = requests.SearchByHand
	}
	if keep := b.Picks.Value(); keep != nil {
		c.Picks = &library.Picks{Levels: keysOf(keep.Levels), Items: keysOf(keep.Items)}
	}
	if b.ProfileID != nil {
		u, err := storage.ParseUUID(*b.ProfileID)
		if err != nil {
			return requests.Choices{}, api.Invalid.On("profileId", "Send a Profile's id.")
		}
		c.Profile = &targets.ProfileID{UUID: u}
	}
	if b.RootID != nil {
		u, err := storage.ParseUUID(*b.RootID)
		if err != nil {
			return requests.Choices{}, api.Invalid.On("rootId", "Send a root's id.")
		}
		c.Root = &roots.ID{UUID: u}
	}
	if b.Reason != nil {
		r, err := requests.ParseReason(*b.Reason)
		if err != nil {
			return requests.Choices{}, api.Invalid.On("reason", "Write 1 to 200 characters, or leave the note out.")
		}
		c.Reason = &r
	}
	return c, nil
}

func keysOf(ss []string) []works.Key {
	out := make([]works.Key, len(ss))
	for i, s := range ss {
		out[i] = works.Key(s)
	}
	return out
}

func denyRequest(n Owner) func(context.Context, identity.Admin, *denyInput) (*struct{}, error) {
	return func(ctx context.Context, by identity.Admin, in *denyInput) (*struct{}, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		r, err := reasonOf(in.Body.Reason)
		if err != nil {
			return nil, err
		}
		if err := owned(n).Deny(ctx, by, id, r); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}

func reasonOf(s string) (requests.Reason, error) {
	r, err := requests.ParseReason(s)
	if err != nil {
		return requests.Reason{}, api.Invalid.On("reason", "Write a reason of 1 to 200 characters for the requester.")
	}
	return r, nil
}

func deleteRequest(n Owner) func(context.Context, identity.Admin, *idInput) (*struct{}, error) {
	return func(ctx context.Context, by identity.Admin, in *idInput) (*struct{}, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		if err := owned(n).Delete(ctx, by, id); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}

func approveRequests(n Owner) func(context.Context, identity.Admin, *batchInput) (*outcomesOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *batchInput) (*outcomesOutput, error) {
		ids, err := requestIDs(in.Body.IDs)
		if err != nil {
			return nil, err
		}
		return outcomesOf(owned(n).ApproveMany(ctx, by, ids))
	}
}

func denyRequests(n Owner) func(context.Context, identity.Admin, *denyManyInput) (*outcomesOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *denyManyInput) (*outcomesOutput, error) {
		ids, err := requestIDs(in.Body.IDs)
		if err != nil {
			return nil, err
		}
		r, err := reasonOf(in.Body.Reason)
		if err != nil {
			return nil, err
		}
		return outcomesOf(owned(n).DenyMany(ctx, by, ids, r))
	}
}

func deleteRequests(n Owner) func(context.Context, identity.Admin, *batchInput) (*outcomesOutput, error) {
	return func(ctx context.Context, by identity.Admin, in *batchInput) (*outcomesOutput, error) {
		ids, err := requestIDs(in.Body.IDs)
		if err != nil {
			return nil, err
		}
		return outcomesOf(owned(n).DeleteMany(ctx, by, ids))
	}
}

func outcomesOf(os []requests.Outcome, err error) (*outcomesOutput, error) {
	if err != nil {
		return nil, err
	}
	out := outcomes{Results: make([]outcome, len(os))}
	for i, o := range os {
		out.Results[i] = outcome{ID: o.ID.String(), Outcome: outcomeWord(o.Is)}
	}
	return &outcomesOutput{Body: out}, nil
}

// requestOf is what every Request row on the wire carries.
func requestOf(m artwork.Minter, r requests.Row) Request {
	out := Request{
		ID: r.ID.String(), ContentType: string(r.Type), Key: string(r.Key), Label: r.Label, Poster: urlOrNull(m, r.Poster),
		Picks: picks{Levels: []pick{}, Items: []itemPick{}}, Future: r.Future, Watchers: len(r.Watchers),
		Note: r.Note.String(), Reason: r.Reason.String(), Stage: stageWord(r.Reading.Stage), Levels: []levelStage{},
		Delayed: r.Reading.Delayed != 0, Gone: r.Reading.Gone,
		MadeAt: r.MadeAt, DecidedAt: timeOrNull(r.DecidedAt), AvailableAt: timeOrNull(r.AvailableAt),
	}
	if r.Work != nil {
		out.WorkID = new(r.Work.String())
	}
	labels := map[works.Key]string{}
	for _, p := range r.Picks.Levels {
		out.Picks.Levels = append(out.Picks.Levels, pick{Key: string(p.Key), Label: p.Label})
		labels[p.Key] = p.Label
	}
	for _, p := range r.Picks.Items {
		ip := itemPick{Key: string(p.Key), Label: p.Label}
		if p.In != nil {
			ip.In = api.Some(pick{Key: string(p.In.Key), Label: p.In.Label})
			labels[p.In.Key] = p.In.Label
		}
		out.Picks.Items = append(out.Picks.Items, ip)
	}
	for _, l := range r.Reading.Levels {
		out.Levels = append(out.Levels, levelStage{Key: string(l.Key), Label: labels[l.Key], Stage: stageWord(l.Stage)})
	}
	if !r.Reading.ReleaseDay.IsZero() {
		out.ReleaseDay = new(r.Reading.ReleaseDay.Format(time.DateOnly))
	}
	if r.Progress != nil {
		out.Progress = api.Some(progress{Done: r.Progress.Done, Total: r.Progress.Total})
	}
	return out
}

func timeOrNull(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// adminRequestOf is r as an Admin reads it.
func adminRequestOf(m artwork.Minter, r requests.Row) AdminRequest {
	out := AdminRequest{Request: requestOf(m, r), Approval: approvalWord(r.Approval), DelayedWhy: delayedOf(r.Reading.Delayed), Blocked: blockedWord(r.Blocked)}
	if r.Requester != nil {
		out.Requester = api.Some(requester{ID: r.Requester.Account.String(), Name: r.Requester.Name, Disabled: r.Requester.Disabled})
	}
	if r.DecidedBy != nil {
		out.DecidedBy = &r.DecidedBy.Name
	}
	return out
}

func detailOf(m artwork.Minter, d requests.Detail) detail {
	out := detail{
		AdminRequest: adminRequestOf(m, d.Row), InLibrary: d.InLibrary, Defaults: placementOf(d.Defaults),
		GonePicks: []pick{}, SearchItems: d.SearchItems,
	}
	for _, p := range d.GonePicks {
		out.GonePicks = append(out.GonePicks, pick{Key: string(p.Key), Label: p.Label})
	}
	if d.Work != nil {
		out.Work = api.Some(placementOf(*d.Work))
	}
	return out
}

func placementOf(p requests.Placement) placement {
	var out placement
	if p.Profile != nil {
		out.ProfileID = new(p.Profile.String())
	}
	if p.Root != nil {
		out.RootID = new(p.Root.String())
	}
	return out
}
