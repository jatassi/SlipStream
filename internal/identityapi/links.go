package identityapi

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mailapi"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/storage"
)

type pendingLink struct {
	ID           string                        `json:"id" format:"uuid"`
	Email        string                        `json:"email" format:"email"`
	IssuedBy     string                        `json:"issuedBy,omitempty" doc:"The Admin who issued it; absent for the API key"`
	IssuedAt     time.Time                     `json:"issuedAt"`
	ExpiresAt    time.Time                     `json:"expiresAt"`
	MediaServers []grantedServer               `json:"mediaServers" nullable:"false" doc:"The Media Servers the link offers"`
	Requests     api.Nullable[grantedRequests] `json:"requests" doc:"The Member's request settings the link offers; null when it offers none, and the defaults apply"`
}

type grantedRequests struct {
	AutoApprove bool           `json:"autoApprove"`
	Limits      []grantedLimit `json:"limits" nullable:"false" doc:"A Content Type left out uses the default limit"`
}

type grantedLimit struct {
	ContentType string `json:"contentType"`
	Noun        string `json:"noun" doc:"The Content Type's plural noun, such as Movies"`
	Weekly      *int   `json:"weekly" doc:"Requests a week approved automatically; null for No limit"`
	Present     bool   `json:"present" doc:"False once Members can no longer request the Content Type"`
}

// requestGrant is the Member's request settings a new Signup link offers.
type requestGrant struct {
	AutoApprove bool           `json:"autoApprove"`
	Limits      []requestLimit `json:"limits,omitempty" maxItems:"100" doc:"A Content Type left out uses the default limit"`
}

type requestLimit struct {
	ContentType string `json:"contentType" maxLength:"64"`
	Weekly      *int   `json:"weekly" doc:"Requests a week approved automatically, 0 to 100; null for No limit"`
}

// grantedServer is a Media Server a pending Signup link offers.
type grantedServer struct {
	Server        string `json:"server" format:"uuid"`
	Name          string `json:"name"`
	Kind          string `json:"kind" doc:"The kind's product name, such as Plex"`
	Present       bool   `json:"present" doc:"False once the server is removed"`
	Shown         bool   `json:"shown" doc:"Whether Show to Members is on. A server that is off isn't offered when the link is used"`
	PlexHome      bool   `json:"plexHome" doc:"Plex only: true adds the Member to the Plex Home; false shares the server as a friend"`
	ShareAtSignIn bool   `json:"shareAtSignIn" doc:"Plex only: the library is shared as soon as the Member signs in to Plex"`
}

// offeredServer is a Media Server a Signup link's page names.
type offeredServer struct {
	Name string `json:"name"`
	Kind string `json:"kind" doc:"The kind's product name, such as Plex"`
}

// serverGrant is a Media Server a new Signup link offers.
type serverGrant struct {
	Server        string `json:"server" format:"uuid" doc:"A Media Server shown to Members"`
	PlexHome      bool   `json:"plexHome,omitempty" doc:"Plex only: true adds the Member to the Plex Home; false shares the server as a friend"`
	ShareAtSignIn bool   `json:"shareAtSignIn,omitempty" doc:"Plex only: share the library as soon as the Member signs in to Plex"`
}

func pendingOf(l identity.PendingLink) pendingLink {
	servers := make([]grantedServer, len(l.Offers.MediaServers))
	for i, g := range l.Offers.MediaServers {
		servers[i] = grantedServer{Server: g.Server.String(), Name: g.Name, Kind: g.Kind, Present: g.Present, Shown: g.Shown, PlexHome: g.PlexHome, ShareAtSignIn: g.ShareAtSignIn}
	}
	out := pendingLink{ID: l.ID.String(), Email: l.Email, IssuedBy: l.IssuedBy, IssuedAt: l.IssuedAt, ExpiresAt: l.ExpiresAt, MediaServers: servers}
	if r := l.Offers.Requests; r != nil {
		limits := make([]grantedLimit, len(r.Limits))
		for i, d := range r.Limits {
			limits[i] = grantedLimit{ContentType: d.ContentType, Noun: d.Noun, Weekly: d.Weekly, Present: d.Present}
		}
		out.Requests = api.Some(grantedRequests{AutoApprove: r.AutoApprove, Limits: limits})
	}
	return out
}

// offeredOf is what a Signup link's page names: the servers still shown
// to Members.
func offeredOf(d *identity.Described) *[]offeredServer {
	if d == nil {
		return nil
	}
	out := []offeredServer{}
	for _, g := range d.MediaServers {
		if g.Present && g.Shown {
			out = append(out, offeredServer{Name: g.Name, Kind: g.Kind})
		}
	}
	return &out
}

func grantsOf(in []serverGrant, requests *requestGrant) (identity.Grants, error) {
	var g identity.Grants
	if requests != nil {
		g.Requests = &identity.RequestGrants{AutoApprove: requests.AutoApprove}
		for _, l := range requests.Limits {
			g.Requests.Limits = append(g.Requests.Limits, identity.RequestLimit{ContentType: l.ContentType, Weekly: l.Weekly})
		}
	}
	for _, s := range in {
		id, err := storage.ParseUUID(s.Server)
		if err != nil {
			return g, notShownToMembers
		}
		g.MediaServers = append(g.MediaServers, identity.ServerGrant{Server: id, PlexHome: s.PlexHome, ShareAtSignIn: s.ShareAtSignIn})
	}
	return g, nil
}

type pendingLinks struct {
	Links []pendingLink `json:"links" nullable:"false"`
}

type issuedSignupLink struct {
	Link    pendingLink     `json:"link"`
	URL     string          `json:"url" format:"uri" doc:"The link itself, to copy"`
	Email   mailapi.Outcome `json:"email"`
	Dropped []string        `json:"dropped,omitempty" doc:"Send again only: the names of what the old link offered that the new one doesn't, Media Servers first. A Media Server drops out when it is removed or no longer shown to Members, a Content Type's limit when Members can no longer request that type"`
}

type issuedResetLink struct {
	URL   string          `json:"url" format:"uri" doc:"The link itself, shown only in this response"`
	Email mailapi.Outcome `json:"email"`
}

type resetLinks struct {
	Batch    string      `json:"batch" format:"uuid" doc:"The batch identity.reset-link-sent names as each email settles"`
	Mail     bool        `json:"mail" doc:"Mail is set up, so the links are emailed one at a time; false: copy them only"`
	Lifetime int64       `json:"lifetime" doc:"How long each link works, in seconds"`
	Links    []resetLink `json:"links" nullable:"false" doc:"Shown only in this response"`
}

type resetLink struct {
	Account   string    `json:"account" format:"uuid"`
	Name      string    `json:"name"`
	Email     string    `json:"email" format:"email"`
	URL       string    `json:"url" format:"uri"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type signupLinkURL struct {
	Link pendingLink `json:"link"`
	URL  string      `json:"url" format:"uri"`
}

type liveLink struct {
	State        string           `json:"state" enum:"live"`
	AdminName    string           `json:"adminName,omitempty" doc:"Who issued the link; absent when the API key or the host command did"`
	Email        string           `json:"email" format:"email" doc:"Where the link went: the Account's email, or the new one it confirms"`
	ServerName   string           `json:"serverName"`
	ExpiresAt    time.Time        `json:"expiresAt"`
	Mail         bool             `json:"mail" doc:"Mail is set up, so Joining offers the email row"`
	SetPIN       bool             `json:"setPin,omitempty" doc:"Reset links only: the Account has no PIN yet, so the page reads Set your PIN"`
	MediaServers *[]offeredServer `json:"mediaServers,omitempty" doc:"Signup links only: the Media Servers the link offers that are still shown to Members. Absent on Reset and email links"`
	Requests     *bool            `json:"requests,omitempty" doc:"Signup links only: whether Members can request anything now"`
	Library      *[]libraryCount  `json:"library,omitempty" doc:"Signup links only: Works ready to watch by Content Type"`
	Posters      *[]string        `json:"posters,omitempty" doc:"Signup links only: up to 16 poster image paths, newest first"`
}

type noun struct {
	One  string `json:"one"`
	Many string `json:"many"`
}

type libraryCount struct {
	ContentType string `json:"contentType"`
	Noun        noun   `json:"noun"`
	Works       int    `json:"works" minimum:"0"`
}

type deadLink struct {
	State     string     `json:"state" enum:"dead"`
	Reason    string     `json:"reason" enum:"unknown,withdrawn,expired,used"`
	AdminName string     `json:"adminName,omitempty" doc:"Who to ask: absent for unknown, which names nobody, and for a link the API key or the host command issued"`
	IssuedAt  *time.Time `json:"issuedAt,omitempty" doc:"Every reason but unknown"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty" doc:"Every reason but unknown"`
}

type linkView struct{}

func (linkView) Variants() (discriminator string, variants []any) {
	return "state", []any{liveLink{}, deadLink{}}
}

type linkIDInput struct {
	ID string `path:"id" format:"uuid"`
}

type tokenInput struct {
	Token string `path:"token" maxLength:"128"`
}

type posterInput struct {
	Token string `path:"token" maxLength:"1024" doc:"From a poster path on a Signup link's page"`
	Size  string `query:"size" required:"true" enum:"small,medium,large,original"`
}

type newSignupLinkInput struct {
	Body struct {
		Email        string        `json:"email" format:"email" maxLength:"254"`
		MediaServers []serverGrant `json:"mediaServers,omitempty" maxItems:"100" doc:"The Media Servers to offer the new Member, each shown to Members"`
		Requests     *requestGrant `json:"requests,omitempty" doc:"The Member's request settings; absent uses the defaults"`
	}
}

type resetLinkInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		RemovePasskeys bool `json:"removePasskeys,omitempty" doc:"Also remove the Account's passkeys, for when someone else may have had access"`
	}
}

type joinInput struct {
	Token string `path:"token" maxLength:"128"`
	Body  struct {
		DisplayName string `json:"displayName" minLength:"1" maxLength:"100"`
		PIN         string `json:"pin" pattern:"^[0-9]{4}$"`
	}
}

type newPINInput struct {
	Token string `path:"token" maxLength:"128"`
	Body  struct {
		PIN string `json:"pin" pattern:"^[0-9]{4}$"`
	}
}

type emailChangeInput struct {
	Body struct {
		Email string `json:"email" format:"email" maxLength:"254"`
	}
}

type emailChangeStarted struct {
	Email mailapi.Outcome `json:"email" doc:"What became of the confirmation link's email to the new address"`
}

type (
	pendingLinksOutput  struct{ Body pendingLinks }
	signupIssuedOutput  struct{ Body issuedSignupLink }
	resetIssuedOutput   struct{ Body issuedResetLink }
	resetLinksOutput    struct{ Body resetLinks }
	signupLinkURLOutput struct{ Body signupLinkURL }
	linkViewOutput      struct{ Body api.OneOf[linkView] }
	emailChangeOutput   struct{ Body emailChangeStarted }
)

func linkID(s string) (identity.LinkID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return identity.LinkID{}, linkNotFound
	}
	return identity.LinkID{UUID: u}, nil
}

func accountID(s string) (identity.AccountID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return identity.AccountID{}, accountNotFound
	}
	return identity.AccountID{UUID: u}, nil
}

func signupIssued(i identity.Issued, err error) (*signupIssuedOutput, error) {
	if err != nil {
		return nil, answer(err)
	}
	return &signupIssuedOutput{Body: issuedSignupLink{Link: pendingOf(i.Link), URL: i.URL, Email: mailapi.OutcomeOf(i.Mail), Dropped: i.Dropped}}, nil
}

func issueSignupLink(lib Library) func(context.Context, identity.Admin, *newSignupLinkInput) (*signupIssuedOutput, error) {
	return func(ctx context.Context, a identity.Admin, in *newSignupLinkInput) (*signupIssuedOutput, error) {
		g, err := grantsOf(in.Body.MediaServers, in.Body.Requests)
		if err != nil {
			return nil, err
		}
		return signupIssued(open(lib).IssueSignupLink(ctx, a, in.Body.Email, g))
	}
}

func listSignupLinks(lib Library) func(context.Context, identity.Admin, *struct{}) (*pendingLinksOutput, error) {
	return func(ctx context.Context, a identity.Admin, _ *struct{}) (*pendingLinksOutput, error) {
		links, err := open(lib).SignupLinks(ctx, a)
		if err != nil {
			return nil, err
		}
		out := pendingLinks{Links: make([]pendingLink, len(links))}
		for i, l := range links {
			out.Links[i] = pendingOf(l)
		}
		return &pendingLinksOutput{Body: out}, nil
	}
}

func getSignupLink(lib Library) func(context.Context, identity.Admin, *linkIDInput) (*signupLinkURLOutput, error) {
	return func(ctx context.Context, a identity.Admin, in *linkIDInput) (*signupLinkURLOutput, error) {
		id, err := linkID(in.ID)
		if err != nil {
			return nil, err
		}
		s := open(lib)
		link, url, err := s.SignupLink(ctx, a, id)
		if err != nil {
			return nil, answer(err)
		}
		return &signupLinkURLOutput{Body: signupLinkURL{Link: pendingOf(link), URL: url}}, nil
	}
}

func resendSignupLink(lib Library) func(context.Context, identity.Admin, *linkIDInput) (*signupIssuedOutput, error) {
	return func(ctx context.Context, a identity.Admin, in *linkIDInput) (*signupIssuedOutput, error) {
		id, err := linkID(in.ID)
		if err != nil {
			return nil, err
		}
		return signupIssued(open(lib).ResendSignupLink(ctx, a, id))
	}
}

func withdrawSignupLink(lib Library) func(context.Context, identity.Admin, *linkIDInput) (*struct{}, error) {
	return func(ctx context.Context, a identity.Admin, in *linkIDInput) (*struct{}, error) {
		id, err := linkID(in.ID)
		if err != nil {
			return nil, err
		}
		return nil, answer(open(lib).WithdrawSignupLink(ctx, a, id))
	}
}

func issueResetLink(lib Library) func(context.Context, identity.Admin, *resetLinkInput) (*resetIssuedOutput, error) {
	return func(ctx context.Context, a identity.Admin, in *resetLinkInput) (*resetIssuedOutput, error) {
		id, err := accountID(in.ID)
		if err != nil {
			return nil, err
		}
		i, err := open(lib).IssueResetLink(ctx, a, id, in.Body.RemovePasskeys)
		if err != nil {
			return nil, answer(err)
		}
		return &resetIssuedOutput{Body: issuedResetLink{URL: i.URL, Email: mailapi.OutcomeOf(i.Mail)}}, nil
	}
}

func issueResetLinks(lib Library) func(context.Context, identity.Admin, *struct{}) (*resetLinksOutput, error) {
	return func(ctx context.Context, a identity.Admin, _ *struct{}) (*resetLinksOutput, error) {
		s := open(lib)
		b, err := s.IssueResetLinksToNew(ctx, a)
		if err != nil {
			return nil, answer(err)
		}
		s.SendResetLinks(b, nil)
		out := resetLinks{Batch: b.ID.String(), Mail: b.Mail, Lifetime: int64(b.Lifetime.Seconds()), Links: make([]resetLink, len(b.Links))}
		for i, l := range b.Links {
			out.Links[i] = resetLink{Account: l.Account.String(), Name: l.Name, Email: l.Email, URL: l.URL, ExpiresAt: l.ExpiresAt}
		}
		return &resetLinksOutput{Body: out}, nil
	}
}

func startEmailChange(lib Library) func(context.Context, identity.Account, *emailChangeInput) (*emailChangeOutput, error) {
	return func(ctx context.Context, a identity.Account, in *emailChangeInput) (*emailChangeOutput, error) {
		out, err := open(lib).StartEmailChange(ctx, a, in.Body.Email)
		if err != nil {
			return nil, answer(err)
		}
		return &emailChangeOutput{Body: emailChangeStarted{Email: mailapi.OutcomeOf(out)}}, nil
	}
}

// viewLink is a by-token GET. An Unclaimed Node holds no link, so every
// token there is unknown.
func viewLink(lib Library, k identity.LinkKind) func(context.Context, identity.Anyone, *tokenInput) (*linkViewOutput, error) {
	return func(ctx context.Context, _ identity.Anyone, in *tokenInput) (*linkViewOutput, error) {
		s, ok := lib.Identity()
		if !ok {
			return &linkViewOutput{Body: api.NewOneOf[linkView](deadLink{State: "dead", Reason: string(identity.Unknown)})}, nil
		}
		live, err := s.Link(ctx, k, identity.ParseLinkToken(in.Token))
		if dead, ok := errors.AsType[*identity.DeadError](err); ok {
			v := deadLink{State: "dead", Reason: string(dead.Reason), AdminName: dead.AdminName}
			if dead.Reason != identity.Unknown {
				v.IssuedAt, v.ExpiresAt = &dead.IssuedAt, &dead.ExpiresAt
			}
			return &linkViewOutput{Body: api.NewOneOf[linkView](v)}, nil
		}
		if err != nil {
			return nil, err
		}
		v := liveLink{
			State: "live", AdminName: live.AdminName, Email: live.Email, ServerName: live.ServerName, ExpiresAt: live.ExpiresAt, Mail: live.Mail, SetPIN: live.SetPIN, MediaServers: offeredOf(live.Offers),
		}
		if p := live.Preview; p != nil {
			library := make([]libraryCount, len(p.Library))
			for i, c := range p.Library {
				library[i] = libraryCount{ContentType: c.ContentType, Noun: noun{One: c.Noun.One, Many: c.Noun.Many}, Works: c.Works}
			}
			posters := make([]string, len(live.Posters))
			for i, t := range live.Posters {
				posters[i] = identity.PosterRoute + t
			}
			v.Requests, v.Library, v.Posters = &p.Requests, &library, &posters
		}
		return &linkViewOutput{Body: api.NewOneOf[linkView](v)}, nil
	}
}

// getSignupPoster answers a poster while the link it is bound to is live.
// An Unclaimed Node holds no link, so every token there is dead.
func getSignupPoster(lib Library) func(context.Context, identity.Anyone, *posterInput) (*api.Image, error) {
	return func(ctx context.Context, _ identity.Anyone, in *posterInput) (*api.Image, error) {
		s, ok := lib.Identity()
		if !ok {
			return nil, posterNotFound
		}
		ref, err := s.Poster(ctx, in.Token)
		if errors.Is(err, identity.ErrLinkDead) || errors.Is(err, artwork.ErrForged) {
			return nil, posterNotFound
		}
		if err != nil {
			return nil, err
		}
		img, err := lib.Image(ctx, ref, artwork.Size(in.Size))
		if errors.Is(err, artwork.ErrMissing) {
			return nil, posterNotFound.Logged(err, "SlipStream couldn't fetch this poster. It tries again later.")
		}
		if err != nil {
			return nil, err
		}
		return &api.Image{Type: img.Type, Body: img.Body}, nil
	}
}

func opened(lib Library) (*identity.Service, error) {
	s, ok := lib.Identity()
	if !ok {
		return nil, linkDead
	}
	return s, nil
}

func redeemSignupLink(lib Library) func(context.Context, identity.Anyone, *joinInput) (*signedInOutput, error) {
	return func(ctx context.Context, a identity.Anyone, in *joinInput) (*signedInOutput, error) {
		pin, err := identity.ParsePIN(in.Body.PIN)
		if err != nil {
			return nil, err
		}
		s, err := opened(lib)
		if err != nil {
			return nil, err
		}
		got, err := s.RedeemSignup(ctx, a, identity.ParseLinkToken(in.Token), in.Body.DisplayName, pin)
		if err != nil {
			return nil, answer(err)
		}
		return signedInOf(ctx, lib, got)
	}
}

func redeemResetLink(lib Library) func(context.Context, identity.Anyone, *newPINInput) (*signedInOutput, error) {
	return func(ctx context.Context, a identity.Anyone, in *newPINInput) (*signedInOutput, error) {
		pin, err := identity.ParsePIN(in.Body.PIN)
		if err != nil {
			return nil, err
		}
		s, err := opened(lib)
		if err != nil {
			return nil, err
		}
		got, err := s.RedeemReset(ctx, a, identity.ParseLinkToken(in.Token), pin)
		if err != nil {
			return nil, answer(err)
		}
		return signedInOf(ctx, lib, got)
	}
}

func confirmEmail(lib Library) func(context.Context, identity.Anyone, *tokenInput) (*struct{}, error) {
	return func(ctx context.Context, a identity.Anyone, in *tokenInput) (*struct{}, error) {
		s, err := opened(lib)
		if err != nil {
			return nil, err
		}
		return nil, answer(s.ConfirmEmail(ctx, a, identity.ParseLinkToken(in.Token)))
	}
}
