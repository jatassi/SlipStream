package notificationsapi

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/notifications/providers"
)

type myFeedInput struct {
	Before int64 `query:"before" minimum:"0" doc:"The before of the previous page; left out for the newest"`
	Limit  int   `query:"limit" minimum:"1" maximum:"100" default:"30"`
}

type myRow struct {
	Seq    int64                `json:"seq"`
	At     time.Time            `json:"at"`
	Event  string               `json:"event"`
	Title  string               `json:"title"`
	Line   string               `json:"line" doc:"The message's first line; empty for none"`
	Link   api.Nullable[string] `json:"link" doc:"The portal path the row opens; null when its Work is gone"`
	Unread bool                 `json:"unread"`
}

type myFeed struct {
	Rows    []myRow             `json:"rows" nullable:"false" doc:"Newest first"`
	Unread  int                 `json:"unread" doc:"How many rows are unread, at most 100"`
	Before  api.Nullable[int64] `json:"before" doc:"The cursor for the next page; null at the end"`
	KeptFor int64               `json:"keptFor" doc:"How long History keeps entries, in seconds"`
}

type myFeedOutput struct{ Body myFeed }

type memberSwitch struct {
	Kind  string `json:"kind"`
	Label string `json:"label"`
	On    bool   `json:"on" doc:"On for a new Email and a new connection"`
}

type myEmail struct {
	Events []string `json:"events" nullable:"false" doc:"The switches it has on"`
	Status status   `json:"status"`
}

type myEmailOutput struct{ Body myEmail }

type myConnection struct {
	ID       string                     `json:"id" format:"uuid"`
	Name     string                     `json:"name"`
	Provider string                     `json:"provider"`
	On       bool                       `json:"on"`
	Events   []string                   `json:"events" nullable:"false" doc:"The switches it has on"`
	Values   map[string]json.RawMessage `json:"values" doc:"The provider's settings that aren't secret"`
	Sealed   []string                   `json:"sealed" nullable:"false" doc:"The secret fields that have a value. Secrets are never returned"`
	Shown    map[string]string          `json:"shown" doc:"A part of a secret value that is safe to show, such as a webhook URL's host"`
	Status   status                     `json:"status"`
}

type myConnectionOutput struct{ Body myConnection }

type mine struct {
	MailSetUp   bool           `json:"mailSetUp"`
	Switches    []memberSwitch `json:"switches" nullable:"false" doc:"In the order Your Account shows them"`
	Email       myEmail        `json:"email"`
	Connections []myConnection `json:"connections" nullable:"false" doc:"By name"`
}

type mineOutput struct{ Body mine }

type myDraftBody struct {
	Name     string                     `json:"name" maxLength:"100"`
	Provider string                     `json:"provider" doc:"One of the ids listMyNotificationProviders lists"`
	On       bool                       `json:"on,omitempty"`
	Events   []string                   `json:"events,omitempty" doc:"Switches; left out, every switch that starts on"`
	Values   map[string]json.RawMessage `json:"values,omitempty" doc:"The provider's settings that aren't secret, by key"`
	Secrets  map[string]string          `json:"secrets,omitempty" doc:"The secret settings by key. Write-only"`
}

type myEditBody struct {
	Name    api.Patch[string]            `json:"name,omitempty"`
	On      api.Patch[bool]              `json:"on,omitempty"`
	Events  api.Patch[[]string]          `json:"events,omitempty" doc:"Switches"`
	Values  map[string]json.RawMessage   `json:"values,omitempty" doc:"Settings to change, by key; the others keep their values"`
	Secrets map[string]api.Patch[string] `json:"secrets,omitempty" doc:"A secret to replace. Left out or empty keeps it; null removes an optional one. Write-only"`
}

type myEmailBody struct {
	Events []string `json:"events" nullable:"false" doc:"The switches to turn on"`
}

type myDraftInput struct{ Body myDraftBody }

type myEditInput struct {
	ID   string `path:"id" format:"uuid"`
	Body myEditBody
}

type myEmailInput struct{ Body myEmailBody }

// answerMine is err as the problem a Member reads.
func answerMine(h handlers, err error, provider string) error {
	if errors.Is(err, notifications.ErrProviderNotOffered) {
		return notOffered.Because("Members can't add " + h.providerLabel(provider) + " connections.")
	}
	if _, ok := errors.AsType[*entry.UnknownSwitchError](err); ok {
		return unknownEvent
	}
	return answer(err)
}

func (h handlers) providerLabel(id string) string {
	for _, p := range h.svc().Providers() {
		if string(p.ID) == id {
			return p.Label
		}
	}
	return id
}

func names(ks []entry.Kind) []string {
	out := make([]string, len(ks))
	for i, k := range ks {
		out[i] = string(k)
	}
	return out
}

func (b myDraftBody) draft() notifications.MyDraft {
	d := notifications.MyDraft{Name: b.Name, Provider: providers.ID(b.Provider), On: b.On, Settings: b.Values, Secrets: b.Secrets}
	if b.Events != nil {
		d.Events = kinds(b.Events)
	}
	return d
}

func (b myEditBody) edit() notifications.MyEdit {
	e := notifications.MyEdit{Name: b.Name.Value(), On: b.On.Value(), Settings: b.Values}
	if v := b.Events.Value(); v != nil {
		events := kinds(*v)
		e.Events = &events
	}
	if b.Secrets != nil {
		e.Secrets = map[string]*string{}
		for k, v := range b.Secrets {
			e.Secrets[k] = v.Value()
		}
	}
	return e
}

func (h handlers) myWire(v notifications.View) myConnection {
	d := h.svc().Describe(v)
	return myConnection{
		ID: v.ID.String(), Name: v.Name, Provider: string(v.Provider), On: v.On, Events: names(v.Events),
		Values: v.Settings, Sealed: d.Sealed, Shown: d.Shown, Status: statusWire(v.Status, d.Reason),
	}
}

func (h handlers) myEmailWire(by identity.Account, e notifications.MyEmail) myEmail {
	owner := by.Profile().ID
	d := h.svc().Describe(notifications.View{Connection: notifications.Connection{Provider: providers.ID("email"), Owner: &owner}, Status: e.Status})
	return myEmail{Events: names(e.On), Status: statusWire(e.Status, d.Reason)}
}

func (h handlers) listMyNotifications(ctx context.Context, by identity.Account, in *myFeedInput) (*myFeedOutput, error) {
	var before *notifications.Seq
	if in.Before != 0 {
		b := notifications.Seq(in.Before)
		before = &b
	}
	f, err := h.svc().MyFeed(ctx, by, before, in.Limit)
	if err != nil {
		return nil, err
	}
	keep, err := h.history().Keep(ctx)
	if err != nil {
		return nil, err
	}
	out := &myFeedOutput{Body: myFeed{Rows: make([]myRow, len(f.Rows)), Unread: f.Unread, KeptFor: int64(keep / time.Second)}}
	for i, r := range f.Rows {
		row := myRow{Seq: int64(r.Seq), At: r.At, Event: string(r.Kind), Title: r.Message.Title, Unread: r.Unread}
		if len(r.Message.Lines) > 0 {
			row.Line = r.Message.Lines[0]
		}
		if r.Message.Link.Path != "" {
			row.Link = api.Some(r.Message.Link.Path)
		}
		out.Body.Rows[i] = row
	}
	if f.Before != nil {
		out.Body.Before = api.Some(int64(*f.Before))
	}
	return out, nil
}

func (h handlers) markMyNotificationsSeen(ctx context.Context, by identity.Account, in *seenInput) (*struct{}, error) {
	if err := h.svc().MySeen(ctx, by, notifications.Seq(in.Body.Through)); err != nil {
		return nil, err
	}
	return &struct{}{}, nil
}

func (h handlers) listMyNotificationProviders(context.Context, identity.Account, *struct{}) (*providersOutput, error) {
	return providersOf(h.svc().MemberProviders()), nil
}

func (h handlers) listMyConnections(ctx context.Context, by identity.Account, _ *struct{}) (*mineOutput, error) {
	m, err := h.svc().Mine(ctx, by)
	if err != nil {
		return nil, err
	}
	out := &mineOutput{Body: mine{
		MailSetUp: m.MailSetUp, Switches: make([]memberSwitch, len(m.Switches)), Email: h.myEmailWire(by, m.Email),
		Connections: make([]myConnection, len(m.Connections)),
	}}
	for i, s := range m.Switches {
		out.Body.Switches[i] = memberSwitch{Kind: string(s.Kind), Label: s.Label, On: s.On}
	}
	for i, v := range m.Connections {
		out.Body.Connections[i] = h.myWire(v)
	}
	return out, nil
}

func (h handlers) editMyEmail(ctx context.Context, by identity.Account, in *myEmailInput) (*myEmailOutput, error) {
	e, err := h.svc().EditMyEmail(ctx, by, kinds(in.Body.Events))
	if err != nil {
		return nil, answerMine(h, err, "")
	}
	return &myEmailOutput{Body: h.myEmailWire(by, e)}, nil
}

func (h handlers) testMyEmail(ctx context.Context, by identity.Account, _ *struct{}) (*testOutput, error) {
	return tested(h.svc().TestMyEmail(ctx, by))
}

func (h handlers) createMyConnection(ctx context.Context, by identity.Account, in *myDraftInput) (*myConnectionOutput, error) {
	v, err := h.svc().CreateMine(ctx, by, in.Body.draft())
	if err != nil {
		return nil, answerMine(h, err, in.Body.Provider)
	}
	return &myConnectionOutput{Body: h.myWire(v)}, nil
}

func (h handlers) editMyConnection(ctx context.Context, by identity.Account, in *myEditInput) (*myConnectionOutput, error) {
	id, err := connectionID(in.ID)
	if err != nil {
		return nil, err
	}
	v, err := h.svc().EditMine(ctx, by, id, in.Body.edit())
	if err != nil {
		return nil, answerMine(h, err, "")
	}
	return &myConnectionOutput{Body: h.myWire(v)}, nil
}

func (h handlers) deleteMyConnection(ctx context.Context, by identity.Account, in *idInput) (*struct{}, error) {
	id, err := connectionID(in.ID)
	if err != nil {
		return nil, err
	}
	if err := h.svc().DeleteMine(ctx, by, id); err != nil {
		return nil, answer(err)
	}
	return &struct{}{}, nil
}

func (h handlers) testMyConnectionDraft(ctx context.Context, by identity.Account, in *myDraftInput) (*testOutput, error) {
	res, err := h.svc().TestMyDraft(ctx, by, in.Body.draft())
	if err != nil {
		return nil, answerMine(h, err, in.Body.Provider)
	}
	return tested(res, nil)
}

func (h handlers) testMyConnection(ctx context.Context, by identity.Account, in *myEditInput) (*testOutput, error) {
	id, err := connectionID(in.ID)
	if err != nil {
		return nil, err
	}
	res, err := h.svc().TestMine(ctx, by, id, in.Body.edit())
	if err != nil {
		return nil, answerMine(h, err, "")
	}
	return tested(res, nil)
}
