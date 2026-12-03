package requestsapi

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/works"
)

func getMyRequestsStatus(n Owner) func(context.Context, identity.Account, *struct{}) (*statusOutput, error) {
	return func(ctx context.Context, by identity.Account, _ *struct{}) (*statusOutput, error) {
		st, err := owned(n).Status(ctx, by)
		if err != nil {
			return nil, answer(err)
		}
		out := memberStatus{
			Open: st.Open, AutoApprove: st.AutoApprove, Zone: zoneName(st.Zone), Types: make([]memberTypeUse, len(st.Types)),
			EmailWhenReady: st.EmailWhenReady, MailSetUp: st.MailSetUp,
		}
		for i, t := range st.Types {
			out.Types[i] = memberTypeUse{
				ContentType: string(t.Type), Noun: noun{One: t.Noun.One, Many: t.Noun.Many},
				Used: t.Used, Limit: weeklyOf(t.Limit), RenewsAt: t.Renews,
			}
		}
		return &statusOutput{Body: out}, nil
	}
}

func setMyRequestEmails(n Owner) func(context.Context, identity.Account, *emailsInput) (*struct{}, error) {
	return func(ctx context.Context, by identity.Account, in *emailsInput) (*struct{}, error) {
		if err := owned(n).SetEmails(ctx, by, in.Body.On); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}

// zoneName is loc's IANA name. A Node given no zone runs in the process's
// Local, which Go can't name, so it answers UTC.
func zoneName(loc *time.Location) string {
	if name := loc.String(); name != "Local" {
		return name
	}
	return "UTC"
}

func makeRequest(n Owner) func(context.Context, identity.Account, *makeRequestInput) (*madeOutput, error) {
	return func(ctx context.Context, by identity.Account, in *makeRequestInput) (*madeOutput, error) {
		a, err := askingOf(in)
		if err != nil {
			return nil, err
		}
		m, err := owned(n).Create(ctx, by, a)
		if e, ok := errors.AsType[*requests.NoPicksError](err); ok {
			return nil, api.Invalid.On("levels", "Pick at least one "+e.Level+" or "+e.Item+".")
		}
		if err != nil {
			return nil, answer(err)
		}
		return &madeOutput{Body: made{Request: memberRequestOf(minted(n), m.Request), Covered: followablesOf(m.Covered)}}, nil
	}
}

// askingOf parses a create's body.
func askingOf(in *makeRequestInput) (requests.Asking, error) {
	b := in.Body
	key, err := works.ParseKey(b.Key)
	if err != nil {
		return requests.Asking{}, api.Invalid.On("key", "Use a key from the search results.")
	}
	a := requests.Asking{Type: works.TypeID(b.ContentType), Key: key, Future: b.Future, Ask: library.Picks{Levels: keysOf(b.Levels), Items: keysOf(b.Items)}}
	if a.Note, _, err = requests.ParseNote(b.Note); err != nil {
		return requests.Asking{}, api.Invalid.On("note", "Use 200 characters or fewer.")
	}
	return a, nil
}

func getMyRequest(n Owner) func(context.Context, identity.Account, *idInput) (*memberRequestOutput, error) {
	return func(ctx context.Context, by identity.Account, in *idInput) (*memberRequestOutput, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		seen, err := owned(n).One(ctx, by, id)
		if err != nil {
			return nil, answer(err)
		}
		return &memberRequestOutput{Body: memberRequestOf(minted(n), seen)}, nil
	}
}

func cancelRequest(n Owner) func(context.Context, identity.Account, *idInput) (*struct{}, error) {
	return func(ctx context.Context, by identity.Account, in *idInput) (*struct{}, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		if err := owned(n).Cancel(ctx, by, id); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}

func followRequest(n Owner) func(context.Context, identity.Account, *idInput) (*struct{}, error) {
	return following(n, true)
}

func unfollowRequest(n Owner) func(context.Context, identity.Account, *idInput) (*struct{}, error) {
	return following(n, false)
}

func following(n Owner, on bool) func(context.Context, identity.Account, *idInput) (*struct{}, error) {
	return func(ctx context.Context, by identity.Account, in *idInput) (*struct{}, error) {
		id, err := requestID(in.ID)
		if err != nil {
			return nil, err
		}
		if err := owned(n).Follow(ctx, by, id, on); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}

func memberRequestOf(m artwork.Minter, s requests.Seen) memberRequest {
	out := memberRequest{Request: requestOf(m, s.Row), Mine: s.Mine, Following: s.Following, FollowedBy: s.FollowedBy}
	if s.Requester != nil {
		out.Requester = &s.Requester.Name
	}
	if s.Mine {
		out.Approval = approvalWord(s.Approval)
	}
	if s.Decision == requests.Denied && s.DecidedBy != nil {
		out.DeniedBy = &s.DecidedBy.Name
	}
	return out
}

func picksWire(p requests.Picks) picks {
	out := picks{Levels: make([]pick, len(p.Levels)), Items: make([]itemPick, len(p.Items))}
	for i, l := range p.Levels {
		out.Levels[i] = pick{Key: string(l.Key), Label: l.Label}
	}
	for i, it := range p.Items {
		out.Items[i] = itemPick{Key: string(it.Key), Label: it.Label}
		if it.In != nil {
			out.Items[i].In = api.Some(pick{Key: string(it.In.Key), Label: it.In.Label})
		}
	}
	return out
}
