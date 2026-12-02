// Package mediaserverlink is the holder half of the Media Server link Role
// and the registry of kinds. Its wire conversion is the one boundary
// between the proto and link's types, and its Ports are how the
// Controller's sender reaches a server.
package mediaserverlink

import (
	"context"

	"github.com/jatassi/slipstream/internal/mediaserverlink/internal/mbkind"
	"github.com/jatassi/slipstream/internal/mediaserverlink/internal/plexkind"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	msv1 "github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1/mediaserverv1connect"
)

// Kinds is the one list of kinds. Adding a kind is a line here.
var Kinds = link.Registry{
	plexkind.Kind,
	mbkind.Jellyfin,
	mbkind.Emby,
}

// PlexMoveMeasured is whether the recorded Plex run measured how Plex
// takes a Move. The conformance cases that depend on it skip until then.
func PlexMoveMeasured() bool { return plexkind.MoveMeasured() }

// PlexSameSectionPart is whether Plex shows a copy in another folder of
// the item's section as a second Part of the item, as the recorded run
// measures it.
func PlexSameSectionPart() bool { return plexkind.SameSectionPart() }

// PlexPrefsWriteMeasured is whether a recorded run confirmed Plex takes
// SetCustom's write. Until then SlipStream writes nothing to Plex.
func PlexPrefsWriteMeasured() bool { return plexkind.PrefsWriteMeasured() }

// ExposedMeasured is whether a recorded run confirmed the names Exposed
// reads on kind n. Its conformance case skips until then.
func ExposedMeasured(n link.KindName) bool {
	if n == plexkind.Kind.About().Name {
		return plexkind.ExposedMeasured()
	}
	k, _ := Kinds.Of(n)
	return mbkind.ExposedMeasured(k)
}

// Port is how the Controller's sender runs one step on a server. A
// link.Conn the Controller dials itself at the fallback address is one.
type Port interface {
	Advance(ctx context.Context, j link.Job) (link.Advanced, error)
}

// Linked is the part of MediaServerLinkService a Port calls.
type Linked interface {
	Advance(ctx context.Context, req *msv1.AdvanceRequest) (*msv1.AdvanceResponse, error)
}

// Remote is the reaching Node's Advance, the Controller's own through
// Local. An rpc error comes back as it is, the link's. A server's failure
// comes back as a *link.ServerError.
func Remote(c Linked) Port { return remote{c} }

type remote struct{ c Linked }

func (r remote) Advance(ctx context.Context, j link.Job) (link.Advanced, error) {
	resp, err := r.c.Advance(ctx, AdvanceRequestOf(j))
	if err != nil {
		return link.Advanced{}, err
	}
	return AdvancedOf(j.Server, resp)
}

// Direct is Advance in this process on the server d dials: the
// Controller's fallback.
func Direct(k link.Kind, d link.Dialed) Port { return k.Dial(d) }

// UsersOf is c's users, false for a kind without them.
func UsersOf(c link.Conn) (link.Users, bool) {
	u, ok := c.(link.Users)
	return u, ok
}

// PrefsOf is c's settings SlipStream writes, false for a kind without
// them.
func PrefsOf(c link.Conn) (link.Prefs, bool) {
	p, ok := c.(link.Prefs)
	return p, ok
}

// RemoteSetCustom sets the custom URLs of the server ref names through its
// reaching Node's SetCustom. An rpc error comes back as it is, the link's.
// A server's failure comes back as a *link.ServerError.
func RemoteSetCustom(ctx context.Context, h mediaserverv1connect.MediaServerLinkServiceHandler, ref link.ServerRef, urls []string) error {
	resp, err := h.SetCustom(ctx, &msv1.SetCustomRequest{ServerId: idOnWire(ref.ID.UUID), SettingsVersion: ref.SettingsVersion, Urls: urls})
	if err != nil {
		return err
	}
	return ServerErrorOf(resp.GetProblem())
}

// MembersLinked is the part of MediaServerLinkService RemoteUsers calls.
type MembersLinked interface {
	Members(ctx context.Context, req *msv1.MembersRequest) (*msv1.MembersResponse, error)
}

// RemoteUsers is the users of the server ref names, through its reaching
// Node's Members: one call per method. An rpc error comes back as it is,
// the link's.
func RemoteUsers(c MembersLinked, ref link.ServerRef) link.Users { return remoteUsers{c, ref} }

type remoteUsers struct {
	c   MembersLinked
	ref link.ServerRef
}

func (r remoteUsers) call(ctx context.Context, req *msv1.MembersRequest) (*msv1.MembersResponse, error) {
	req.ServerId, req.SettingsVersion = idOnWire(r.ref.ID.UUID), r.ref.SettingsVersion
	resp, err := r.c.Members(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp, membersOf(resp)
}

func (r remoteUsers) CreateUser(ctx context.Context, name string) (string, error) {
	resp, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_CreateUser{CreateUser: &msv1.CreateUser{Name: name}}})
	return resp.GetUserId(), err
}

func (r remoteUsers) Restrict(ctx context.Context, user string, libraries []string) error {
	_, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_RestrictUser{RestrictUser: &msv1.RestrictUser{UserId: user, LibraryKeys: libraries}}})
	return err
}

func (r remoteUsers) SetPassword(ctx context.Context, user string, pw link.Password) error {
	_, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_MemberPassword{MemberPassword: &msv1.MemberPassword{UserId: user, Password: pw.Reveal()}}})
	return err
}

func (r remoteUsers) Rename(ctx context.Context, user, name string) error {
	_, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_RenameUser{RenameUser: &msv1.RenameUser{UserId: user, Name: name}}})
	return err
}

func (r remoteUsers) Disable(ctx context.Context, user string) error {
	_, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_DisableUser{DisableUser: user}})
	return err
}

func (r remoteUsers) DeleteUser(ctx context.Context, user string) error {
	_, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_DeleteUser{DeleteUser: user}})
	return err
}

func (r remoteUsers) ListUsers(ctx context.Context) ([]link.User, error) {
	resp, err := r.call(ctx, &msv1.MembersRequest{Op: &msv1.MembersRequest_ListUsers{ListUsers: &msv1.ListUsers{}}})
	if err != nil {
		return nil, err
	}
	out := make([]link.User, len(resp.GetUsers()))
	for i, u := range resp.GetUsers() {
		out[i] = link.User{ID: u.GetId(), Name: u.GetName(), Administrator: u.GetAdministrator(), Disabled: u.GetDisabled()}
	}
	return out, nil
}
