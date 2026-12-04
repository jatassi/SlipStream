package identity

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/storage"
)

// Grants are what a Signup link offers besides the Account. Each field
// belongs to one Granter: MediaServers to mediaservers, Requests to
// requests.
type Grants struct {
	MediaServers []ServerGrant  `json:"mediaServers,omitempty"`
	Requests     *RequestGrants `json:"requests,omitempty"`
}

// ServerGrant is one Media Server a Signup link offers, and for a Plex
// server whether the Member joins the Admin's Plex Home and whether the
// library is shared as soon as the Member signs in to Plex. Links issued
// before ShareAtSignIn read false: the Admin presses Share.
type ServerGrant struct {
	Server        storage.UUID `json:"server"`
	PlexHome      bool         `json:"plexHome,omitempty"`
	ShareAtSignIn bool         `json:"shareAtSignIn,omitempty"`
}

// RequestGrants are the Member's request settings a Signup link offers.
// A Content Type left out of Limits uses the default limit.
type RequestGrants struct {
	AutoApprove bool           `json:"autoApprove"`
	Limits      []RequestLimit `json:"limits,omitempty"`
}

type RequestLimit struct {
	ContentType string `json:"contentType"`
	// Weekly is nil for No limit.
	Weekly *int `json:"weekly"`
}

func (g Grants) Empty() bool { return len(g.MediaServers) == 0 && g.Requests == nil }

// Described is Grants as the pending link row, the by-token view and Send
// again show them.
type Described struct {
	MediaServers []GrantedServer
	Requests     *DescribedRequests
}

type GrantedServer struct {
	Server storage.UUID
	Name   string
	// Kind is the kind's label, for copy.
	Kind string
	// Present is false once the server is removed.
	Present bool
	// Shown is whether Show to Members is on.
	Shown         bool
	PlexHome      bool
	ShareAtSignIn bool
}

type DescribedRequests struct {
	AutoApprove bool
	Limits      []DescribedLimit
}

type DescribedLimit struct {
	ContentType string
	// Noun is the type's plural noun, for copy.
	Noun   string
	Weekly *int
	// Present is false once the type is gone.
	Present bool
}

type Noun struct{ One, Many string }

type LibraryCount struct {
	ContentType string
	Noun        Noun
	Works       int
}

// LinkPreview is what a Signup link shows before any form.
type LinkPreview struct {
	// Requests: Requests are open and a requestable type is on.
	Requests bool
	Library  []LibraryCount
	// Posters are newest first, at most maxPosters.
	Posters []artwork.Ref
}

const maxPosters = 16

// Redemption is one Signup link becoming an Account.
type Redemption struct {
	Account AccountID
	// IssuedBy is zero for a link the API key issued.
	IssuedBy AccountID
	Grants   Grants
}

// Granter is what owns a Grants field. identity calls it and never imports
// the owner.
type Granter interface {
	// CheckGrants refuses a grant at issue, inside the issue Write, with
	// *NotGrantableError.
	CheckGrants(ctx context.Context, r storage.Reader[file], g Grants) error
	Describe(ctx context.Context, r storage.Reader[file], g Grants) (Described, error)
	// Preview runs for a live Signup link only, whatever its Grants.
	Preview(ctx context.Context, r storage.Reader[file]) (LinkPreview, error)
	// Redeemed runs inside the redemption Write. identity runs after once
	// the Write commits.
	Redeemed(ctx context.Context, tx *storage.Tx[file], r Redemption) (after func(context.Context), err error)
	// Leaving runs before DeleteAccount's Write and removes what the Account
	// was given. identity calls done once its Write ends, committed or not.
	Leaving(ctx context.Context, account AccountID) (done func(), err error)
}

// NotGrantableError is a grant its owner refuses.
type NotGrantableError struct {
	// Name is the server's, for the problem detail, and empty for Gone.
	Name string
	Why  NotGrantable
}

type NotGrantable uint8

const (
	// NotShown is a server not shown to Members.
	NotShown NotGrantable = iota + 1
	// NotPlexWay is Plex Home asked of a server that isn't Plex.
	NotPlexWay
	// Gone is a server that was removed.
	Gone
	// RequestTypeUnknown is a limit for a Content Type that isn't
	// requestable.
	RequestTypeUnknown
	// RequestLimitOutOfRange is a weekly limit outside 0 to 100.
	RequestLimitOutOfRange
)

func (e *NotGrantableError) Error() string {
	switch e.Why {
	case NotShown:
	case NotPlexWay:
		return e.Name + " isn't a Plex server and has no Plex Home"
	case Gone:
		return "a Media Server on the link was removed"
	case RequestTypeUnknown:
		return e.Name + " isn't a kind of media Members can request"
	case RequestLimitOutOfRange:
		return "the weekly Request limit for " + e.Name + " is outside 0 to 100"
	}
	return e.Name + " isn't shown to Members"
}

// ErrNoGranter is a call with grants, or an Account delete, before
// SetGranter.
var ErrNoGranter = errors.New("nothing has taken the Signup link grants yet")

// SetGranter hands grants to g. startController calls it once. The offline
// admin reset never does.
func (s *Service) SetGranter(g Granter) { s.granter.Store(&g) }

// Granters is one Granter per Grants field, called in order. The first
// refusal wins, each fills its own Described field, and their afters and
// dones run in order.
type Granters []Granter

var _ Granter = Granters(nil)

func (gs Granters) CheckGrants(ctx context.Context, r storage.Reader[file], g Grants) error {
	for _, one := range gs {
		if err := one.CheckGrants(ctx, r, g); err != nil {
			return err
		}
	}
	return nil
}

func (gs Granters) Describe(ctx context.Context, r storage.Reader[file], g Grants) (Described, error) {
	var d Described
	for _, one := range gs {
		part, err := one.Describe(ctx, r, g)
		if err != nil {
			return Described{}, err
		}
		d.MediaServers = append(d.MediaServers, part.MediaServers...)
		if part.Requests != nil {
			d.Requests = part.Requests
		}
	}
	return d, nil
}

// Preview ORs Requests, appends Library, and appends Posters up to
// maxPosters.
func (gs Granters) Preview(ctx context.Context, r storage.Reader[file]) (LinkPreview, error) {
	var p LinkPreview
	for _, one := range gs {
		part, err := one.Preview(ctx, r)
		if err != nil {
			return LinkPreview{}, err
		}
		p.Requests = p.Requests || part.Requests
		p.Library = append(p.Library, part.Library...)
		p.Posters = append(p.Posters, part.Posters[:min(len(part.Posters), maxPosters-len(p.Posters))]...)
	}
	return p, nil
}

func (gs Granters) Redeemed(ctx context.Context, tx *storage.Tx[file], r Redemption) (func(context.Context), error) {
	afters := make([]func(context.Context), 0, len(gs))
	for _, one := range gs {
		after, err := one.Redeemed(ctx, tx, r)
		if err != nil {
			return nil, err
		}
		afters = append(afters, after)
	}
	return func(ctx context.Context) {
		for _, after := range afters {
			after(ctx)
		}
	}, nil
}

// Leaving releases the dones of the Granters before one that fails.
func (gs Granters) Leaving(ctx context.Context, account AccountID) (func(), error) {
	dones := make([]func(), 0, len(gs))
	done := func() {
		for _, d := range dones {
			d()
		}
	}
	for _, one := range gs {
		d, err := one.Leaving(ctx, account)
		if err != nil {
			done()
			return nil, err
		}
		dones = append(dones, d)
	}
	return done, nil
}

// NoGrants is the Granter of a Library with no Media Servers, for test
// harnesses that build identity alone. It refuses every non-empty Grants
// and leaves nothing behind.
type NoGrants struct{}

var _ Granter = NoGrants{}

func (NoGrants) CheckGrants(_ context.Context, _ storage.Reader[file], g Grants) error {
	if g.Empty() {
		return nil
	}
	return &NotGrantableError{Why: Gone}
}

func (NoGrants) Describe(context.Context, storage.Reader[file], Grants) (Described, error) {
	return Described{}, nil
}

func (NoGrants) Preview(context.Context, storage.Reader[file]) (LinkPreview, error) {
	return LinkPreview{}, nil
}

func (NoGrants) Redeemed(context.Context, *storage.Tx[file], Redemption) (func(context.Context), error) {
	return func(context.Context) {}, nil
}

func (NoGrants) Leaving(context.Context, AccountID) (func(), error) { return func() {}, nil }
