package notifications

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/notifying"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/works"
)

// maxResponse is how much of a refusing response a given-up message keeps.
const maxResponse = 1 << 10

// send is one job outside any Write.
func (s *Service) send(ctx context.Context, j job) result {
	r := result{conn: j.conn.ID, event: j.event.ID, kind: j.event.Kind, revision: j.conn.Revision}
	secrets, err := s.open(j.conn.ID, j.conn.Sealed)
	if err != nil {
		s.cfg.Log.Error("open a connection's secrets", "connection", j.conn.ID, "err", err.Error())
		r.verdict = providers.Verdict{Outcome: providers.RefusedConnection, Reason: providers.Reason{Code: secretsUnreadable}}
		return r
	}
	r.verdict, _ = s.attempt(ctx, j.conn, secrets, j.event, j.accepted)
	return r
}

// attempt renders e for c, builds the provider's request and sends it from
// the Node that sends for c now. A Member's message names SlipStream as
// its sender, since a Member doesn't know the Nodes. A 413 on a message
// with a poster is built and sent once more without it.
// It answers the Node it picked, zero when none may send.
func (s *Service) attempt(ctx context.Context, c Connection, secrets providers.Values, e event, accepted []string) (providers.Verdict, role.NodeID) {
	p := s.provider(c.Provider)
	node, why, ok := s.pick(c, e.Kind)
	if !ok {
		return providers.Verdict{Outcome: providers.Transient, Reason: why}, role.NodeID{}
	}
	local, err := s.memberLocal(ctx)
	if err != nil {
		s.cfg.Log.Error("read the notification settings", "err", err.Error())
		return providers.Verdict{Outcome: providers.Transient, Reason: providers.Reason{Code: providers.Unreadable, Node: node}}, node
	}
	rule := c.dial(world{memberLocal: local})
	sender := s.cfg.Roster.Name(node)
	if c.Owner != nil {
		sender = "SlipStream"
	}
	msg, reader, err := s.linked(ctx, c, e, sender)
	if err != nil {
		s.cfg.Log.Error("render a notification", "event", e.ID, "err", err.Error())
		return providers.Verdict{Outcome: providers.RefusedContent, Reason: providers.Reason{Code: providers.Refused}}, node
	}
	settings := c.Settings
	if reader != nil {
		settings = providers.Values{"addresses": jsonValue([]string{reader.Email})}
	}
	pay := providers.Payload{
		Kind: e.Kind, At: e.At, Message: msg, Settings: settings, Secrets: secrets,
		Poster: s.poster(ctx, p.Image, msg.Poster, c.Posters), Endpoints: s.cfg.Endpoints, Accepted: accepted, Reader: reader,
	}
	v := s.try(ctx, p, node, pay, rule)
	if v.Outcome == providers.RefusedContent && v.WithoutImage && pay.Poster != nil {
		pay.Poster = nil
		v = s.try(ctx, p, node, pay, rule)
	}
	v.Response = masked(v.Response, secrets)
	s.logKept(c, v)
	return v, node
}

// try builds pay and sends it. A post the public-address rule refused
// pauses the connection for that host, whatever the provider makes of it.
func (s *Service) try(ctx context.Context, p providers.Provider, node role.NodeID, pay providers.Payload, rule notifying.DialRule) providers.Verdict {
	out, err := p.Build(pay)
	if err != nil {
		return providers.Verdict{Outcome: providers.RefusedContent, Reason: providers.Reason{Code: providers.Refused}}
	}
	reply := s.deliver(ctx, node, out, pay.Accepted, rule)
	if reply.Post != nil && reply.Post.Refused != "" {
		return providers.Verdict{Outcome: providers.RefusedConnection, Reason: providers.Reason{Code: providers.PrivateAddress, Host: reply.Post.Refused, Node: node}}
	}
	v := p.Classify(reply, time.Now())
	if v.Reason.Node.IsZero() {
		v.Reason.Node = node
	}
	return v
}

// pick is the Node that sends kind for c now: a Custom Script's own Node,
// or the Node with the Notifying Role, the Controller first. An Updates
// message no Notifying Node may send goes from the Controller, so a
// message about a behind Worker never waits on that Worker.
func (s *Service) pick(c Connection, kind entry.Kind) (role.NodeID, providers.Reason, bool) {
	if c.script() {
		if !s.cfg.Roster.InStep(c.Node) {
			return role.NodeID{}, providers.Reason{Code: nodeOffline, Node: c.Node}, false
		}
		return c.Node, providers.Reason{}, true
	}
	node, ok := s.cfg.Roster.Pick(role.Notifying, s.cfg.Roster.Self())
	switch {
	case ok:
	case s.spec(kind).Group == entry.Updates:
		node = s.cfg.Roster.Self()
	default:
		return role.NodeID{}, providers.Reason{Code: providers.NoNode}, false
	}
	return node, providers.Reason{}, true
}

// linked is e's message for c now, its link on the Address, or none while
// the Address isn't set. An owned connection's message is in its owner's
// words. The built-in Email's also carries Open in, and its Reader is the
// owner's address now and the link to Your Account's Notifications.
func (s *Service) linked(ctx context.Context, c Connection, e event, sender string) (entry.Message, *providers.Reader, error) {
	address, err := identity.ReadAddress(ctx, s.cfg.Library)
	if err != nil {
		return entry.Message{}, nil, err
	}
	words := entry.Context{Now: time.Now(), Zone: s.cfg.Zone(), Sender: sender}
	if c.Owner != nil {
		words.Reader = &entry.Reader{Account: *c.Owner}
	}
	var reader *providers.Reader
	if c.Builtin() {
		contact, err := identity.Contact(ctx, s.cfg.Library, *c.Owner)
		if err != nil {
			return entry.Message{}, nil, err
		}
		reader = &providers.Reader{Email: contact.Email}
		if !address.IsZero() {
			reader.Settings = address.String() + "/portal/account#notifications"
		}
		words.Reader.OpenIn = s.openIn(ctx, *c.Owner, e.Work)
	}
	msg, err := s.worded(e, words)
	if err != nil || msg.Link.Path == "" {
		return msg, reader, err
	}
	if address.IsZero() {
		msg.Link = entry.Link{}
		return msg, reader, nil
	}
	msg.Link.Path = address.String() + msg.Link.Path
	return msg, reader, nil
}

// openIn is who's Open in for w, none for no Work. The email goes without
// it when the Media Servers can't say.
func (s *Service) openIn(ctx context.Context, who identity.AccountID, w works.WorkID) []entry.OpenIn {
	if w.IsZero() {
		return nil
	}
	links, err := s.cfg.OpenIn(ctx, who, w)
	if err != nil {
		s.cfg.Log.Warn("send a Member's email without Open in", "work", w.String(), "err", err.Error())
		return nil
	}
	return links
}

// posterNames names a poster file by its type.
var posterNames = map[string]string{"image/jpeg": "poster.jpg", "image/png": "poster.png", "image/webp": "poster.webp", "image/svg+xml": "poster.svg"}

// poster is the medium poster the way the provider takes it, or none when
// posters are off, the message has none, or the store can't produce it.
func (s *Service) poster(ctx context.Context, way providers.ImageWay, ref artwork.Ref, on bool) *providers.Poster {
	if !on || ref.IsZero() {
		return nil
	}
	switch way {
	case providers.Bytes:
		img, err := s.cfg.Artwork.Image(ctx, ref, artwork.SizeMedium)
		if err != nil {
			s.cfg.Log.Info("send a notification without its poster", "err", err.Error())
			return nil
		}
		return &providers.Poster{Bytes: img.Body, Type: img.Type, Name: posterNames[img.Type]}
	case providers.PublicURL, providers.BodyURL:
		u, err := s.cfg.Artwork.PublicURL(ref, artwork.SizeMedium)
		if err != nil {
			s.cfg.Log.Info("send a notification without its poster", "err", err.Error())
			return nil
		}
		return &providers.Poster{URL: u}
	case providers.NoImage:
	}
	return nil
}

// masked is a response with every secret value of the connection replaced
// by [secret], cut to maxResponse on a rune boundary.
func masked(response []byte, secrets providers.Values) []byte {
	if response == nil {
		return nil
	}
	text := string(response)
	for _, raw := range secrets {
		for _, v := range leaves(raw) {
			if v != "" {
				text = strings.ReplaceAll(text, v, "[secret]")
			}
		}
	}
	if len(text) > maxResponse {
		text = text[:maxResponse]
	}
	return []byte(strings.ToValidUTF8(text, ""))
}

// leaves are the strings inside a stored value: the value itself, or each
// string in an object or a list, such as Webhook headers.
func leaves(raw json.RawMessage) []string {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil
	}
	var out []string
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			out = append(out, v)
		case []any:
			for _, e := range v {
				walk(e)
			}
		case map[string]any:
			for _, e := range v {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}
