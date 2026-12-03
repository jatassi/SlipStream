package identityapi_test

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

// offersSchema is the stand-in owner's table, which its Redeemed writes
// inside identity's redemption Write.
var offersSchema = storage.NewSchema[storage.Library]("offers", fstest.MapFS{
	"schema/00001_offers.sql": {Data: []byte("-- +goose Up\nCREATE TABLE offers_offer (account_id BLOB NOT NULL, server TEXT NOT NULL) STRICT;\n")},
})

type server struct {
	name, kind string
	shown      bool
	plex       bool
	// refuses fails Redeemed after the offers before it are written.
	refuses bool
}

// kind is a Content Type the stand-in describes request limits for.
type kind struct {
	noun string
	gone bool
}

// granter is a stand-in Media Servers owner. It offers the servers it
// holds and records what identity hands it.
type granter struct {
	lib *storage.DB[storage.Library]

	mu      sync.Mutex
	servers map[storage.UUID]server
	kinds   map[string]kind
	// requests is the request grants each redemption was handed.
	requests []*identity.RequestGrants
	// afters is the offers each after saw committed.
	afters []int
	// steps is Leaving and done, each with whether the Account was there.
	steps         []string
	refuseLeaving bool
	// preview is what every Signup link shows.
	preview identity.LinkPreview
}

var _ identity.Granter = (*granter)(nil)

func newGranter(lib *storage.DB[storage.Library]) *granter {
	return &granter{lib: lib, servers: map[storage.UUID]server{}, kinds: map[string]kind{}}
}

func (g *granter) add(s server) storage.UUID {
	g.mu.Lock()
	defer g.mu.Unlock()
	id := storage.NewUUID()
	g.servers[id] = s
	return id
}

func (g *granter) change(id storage.UUID, f func(*server)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	s := g.servers[id]
	f(&s)
	g.servers[id] = s
}

func (g *granter) CheckGrants(_ context.Context, _ storage.Reader[storage.Library], gs identity.Grants) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, sg := range gs.MediaServers {
		s, ok := g.servers[sg.Server]
		if !ok {
			return &identity.NotGrantableError{Why: identity.Gone}
		}
		if !s.shown {
			return &identity.NotGrantableError{Name: s.name, Why: identity.NotShown}
		}
		if sg.PlexHome && !s.plex {
			return &identity.NotGrantableError{Name: s.name, Why: identity.NotPlexWay}
		}
	}
	return nil
}

func (g *granter) Describe(_ context.Context, _ storage.Reader[storage.Library], gs identity.Grants) (identity.Described, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	var d identity.Described
	for _, sg := range gs.MediaServers {
		s, ok := g.servers[sg.Server]
		d.MediaServers = append(d.MediaServers, identity.GrantedServer{
			Server: sg.Server, Name: s.name, Kind: s.kind, Present: ok, Shown: s.shown, PlexHome: sg.PlexHome,
		})
	}
	if gs.Requests != nil {
		d.Requests = &identity.DescribedRequests{AutoApprove: gs.Requests.AutoApprove}
		for _, l := range gs.Requests.Limits {
			k := g.kinds[l.ContentType]
			d.Requests.Limits = append(d.Requests.Limits, identity.DescribedLimit{ContentType: l.ContentType, Noun: k.noun, Weekly: l.Weekly, Present: !k.gone})
		}
	}
	return d, nil
}

func (g *granter) Redeemed(ctx context.Context, tx *storage.Tx[storage.Library], r identity.Redemption) (func(context.Context), error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, r.Grants.Requests)
	for _, sg := range r.Grants.MediaServers {
		s := g.servers[sg.Server]
		if !s.shown {
			continue
		}
		if s.refuses {
			return nil, errors.New(s.name + " refused the offer")
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO offers_offer (account_id, server) VALUES (?, ?)", r.Account.UUID, s.name); err != nil {
			return nil, err
		}
	}
	return func(ctx context.Context) {
		n := offered(ctx, g.lib)
		g.mu.Lock()
		defer g.mu.Unlock()
		g.afters = append(g.afters, len(n))
	}, nil
}

func (g *granter) Preview(context.Context, storage.Reader[storage.Library]) (identity.LinkPreview, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.preview, nil
}

func (g *granter) Leaving(ctx context.Context, account identity.AccountID) (func(), error) {
	g.step(ctx, "leaving", account)
	if g.refuseLeaving {
		return nil, errors.New("leaving refused")
	}
	if err := g.lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, "DELETE FROM offers_offer WHERE account_id = ?", account.UUID)
		return err
	}); err != nil {
		return nil, err
	}
	return func() { g.step(ctx, "done", account) }, nil
}

func (g *granter) step(ctx context.Context, name string, account identity.AccountID) {
	var n int
	if err := g.lib.QueryRowContext(ctx, "SELECT COUNT(*) FROM identity_account WHERE id = ?", account.UUID).Scan(&n); err != nil {
		panic(err)
	}
	if n == 1 {
		name += " with the Account"
	} else {
		name += " without the Account"
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.steps = append(g.steps, name)
}

func (n *node) afters() []int {
	n.grants.mu.Lock()
	defer n.grants.mu.Unlock()
	return slices.Clone(n.grants.afters)
}

func (n *node) steps() []string {
	n.grants.mu.Lock()
	defer n.grants.mu.Unlock()
	return slices.Clone(n.grants.steps)
}

// offered is every server offered to anyone, as committed.
func (n *node) offered() []string { return offered(n.t.Context(), n.lib) }

func offered(ctx context.Context, lib *storage.DB[storage.Library]) []string {
	rows, err := lib.QueryContext(ctx, "SELECT server FROM offers_offer ORDER BY server")
	if err != nil {
		panic(err)
	}
	defer func() { _ = rows.Close() }()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			panic(err)
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		panic(err)
	}
	return out
}

// owner is one field's stand-in owner inside identity.Granters. It writes
// each call to log under its name.
type owner struct {
	name                  string
	log                   *[]string
	refuses, leaveRefused bool
	described             identity.Described
}

func (o owner) CheckGrants(context.Context, storage.Reader[storage.Library], identity.Grants) error {
	*o.log = append(*o.log, "check "+o.name)
	if o.refuses {
		return &identity.NotGrantableError{Name: o.name, Why: identity.RequestTypeUnknown}
	}
	return nil
}

func (o owner) Describe(context.Context, storage.Reader[storage.Library], identity.Grants) (identity.Described, error) {
	return o.described, nil
}

func (o owner) Redeemed(context.Context, *storage.Tx[storage.Library], identity.Redemption) (func(context.Context), error) {
	*o.log = append(*o.log, "redeemed "+o.name)
	return func(context.Context) { *o.log = append(*o.log, "after "+o.name) }, nil
}

func (owner) Preview(context.Context, storage.Reader[storage.Library]) (identity.LinkPreview, error) {
	return identity.LinkPreview{}, nil
}

func (o owner) Leaving(context.Context, identity.AccountID) (func(), error) {
	*o.log = append(*o.log, "leaving "+o.name)
	if o.leaveRefused {
		return nil, errors.New(o.name + " refused the leave")
	}
	return func() { *o.log = append(*o.log, "done "+o.name) }, nil
}

func TestGrantersCallEachOwnerInOrder(t *testing.T) {
	weekly := 3
	servers := identity.Described{MediaServers: []identity.GrantedServer{{Name: "Den", Kind: "Plex", Present: true, Shown: true}}}
	requests := identity.Described{Requests: &identity.DescribedRequests{AutoApprove: true, Limits: []identity.DescribedLimit{{ContentType: "feature", Noun: "Movies", Weekly: &weekly, Present: true}}}}
	for _, c := range []struct {
		name   string
		owners []owner
		call   func(context.Context, identity.Granters) (identity.Described, error)
		log    []string
		want   identity.Described
		failed bool
	}{
		{
			name:   "the first refusal wins",
			owners: []owner{{name: "a"}, {name: "b", refuses: true}, {name: "c", refuses: true}},
			call: func(ctx context.Context, gs identity.Granters) (identity.Described, error) {
				err := gs.CheckGrants(ctx, nil, identity.Grants{})
				if e, ok := errors.AsType[*identity.NotGrantableError](err); !ok || e.Name != "b" {
					t.Fatalf("CheckGrants = %v, want b's refusal", err)
				}
				return identity.Described{}, err
			},
			log:    []string{"check a", "check b"},
			failed: true,
		},
		{
			name:   "Describe fills each owner's field",
			owners: []owner{{name: "servers", described: servers}, {name: "requests", described: requests}},
			call: func(ctx context.Context, gs identity.Granters) (identity.Described, error) {
				return gs.Describe(ctx, nil, identity.Grants{})
			},
			want: identity.Described{MediaServers: servers.MediaServers, Requests: requests.Requests},
		},
		{
			name:   "afters run in order once every owner redeemed",
			owners: []owner{{name: "a"}, {name: "b"}},
			call: func(ctx context.Context, gs identity.Granters) (identity.Described, error) {
				after, err := gs.Redeemed(ctx, nil, identity.Redemption{})
				if err == nil {
					after(ctx)
				}
				return identity.Described{}, err
			},
			log: []string{"redeemed a", "redeemed b", "after a", "after b"},
		},
		{
			name:   "dones run in order",
			owners: []owner{{name: "a"}, {name: "b"}},
			call: func(ctx context.Context, gs identity.Granters) (identity.Described, error) {
				done, err := gs.Leaving(ctx, identity.AccountID{})
				if err == nil {
					done()
				}
				return identity.Described{}, err
			},
			log: []string{"leaving a", "leaving b", "done a", "done b"},
		},
		{
			name:   "a later Leaving failure releases the earlier dones",
			owners: []owner{{name: "a"}, {name: "b", leaveRefused: true}, {name: "c"}},
			call: func(ctx context.Context, gs identity.Granters) (identity.Described, error) {
				_, err := gs.Leaving(ctx, identity.AccountID{})
				return identity.Described{}, err
			},
			log:    []string{"leaving a", "leaving b", "done a"},
			failed: true,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			var log []string
			gs := make(identity.Granters, len(c.owners))
			for i, o := range c.owners {
				o.log = &log
				gs[i] = o
			}
			got, err := c.call(t.Context(), gs)
			if (err != nil) != c.failed || !slices.Equal(log, c.log) || !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %+v, err %v, calls %q; want %+v, failed %t, calls %q", got, err, log, c.want, c.failed, c.log)
			}
		})
	}
}

func TestSendAgainKeepsTheRequestLimitsOfPresentTypes(t *testing.T) {
	n := newNode(t)
	_, a := n.claimed()
	n.setAddress(a)
	den := n.grants.add(server{name: "Den", kind: "Plex", shown: true, plex: true})
	cellar := n.grants.add(server{name: "Cellar", kind: "Emby", shown: true})
	n.grants.kinds["feature"] = kind{noun: "Movies"}
	n.grants.kinds["album"] = kind{noun: "Albums", gone: true}
	n.grants.kinds["tv"] = kind{noun: "TV"}
	first := decode[issuedLink](t, n.as(a, http.MethodPost, "/api/v1/signup-links",
		`{"email":"grace@example.com","mediaServers":[{"server":"`+den.String()+`"},{"server":"`+cellar.String()+`"}]}`), http.StatusCreated)
	n.mail.Wait(t, "grace@example.com")
	if err := n.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, `UPDATE identity_link SET grants = json_set(grants, '$.requests', json(?)) WHERE kind = 'signup' AND ended_at IS NULL`,
			`{"autoApprove":true,"limits":[{"contentType":"feature","weekly":3},{"contentType":"album","weekly":null},{"contentType":"tv","weekly":null}]}`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	n.grants.change(cellar, func(s *server) { s.shown = false })

	second := decode[issuedLink](t, n.as(a, http.MethodPost, "/api/v1/signup-links/"+first.Link.ID+"/resend", ""), http.StatusCreated)
	if want := []string{"Cellar", "Albums"}; !slices.Equal(second.Dropped, want) {
		t.Fatalf("Send again dropped %q, want %q", second.Dropped, want)
	}
	n.mail.Wait(t, "grace@example.com")
	if w := n.join(tokenOf(t, second.URL)); w.Code != http.StatusOK {
		t.Fatalf("joining the resent link = %d %s", w.Code, w.Body)
	}
	three := 3
	want := &identity.RequestGrants{AutoApprove: true, Limits: []identity.RequestLimit{{ContentType: "feature", Weekly: &three}, {ContentType: "tv"}}}
	n.grants.mu.Lock()
	defer n.grants.mu.Unlock()
	if len(n.grants.requests) != 1 || !reflect.DeepEqual(n.grants.requests[0], want) {
		t.Fatalf("the resent link granted %+v, want %+v", n.grants.requests, want)
	}
}
