package handoverapi

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

type handlers struct{ n Node }

var errNoService = errors.New("this Node runs no Controller change service")

func (h handlers) service() (Handover, error) {
	s, ok := h.n.Handover()
	if !ok {
		return nil, errNoService
	}
	return s, nil
}

func (h handlers) running() (Handover, error) {
	s, ok := h.n.Handover()
	if !ok {
		return nil, NotRunning
	}
	return s, nil
}

func nodeID(s string) (role.NodeID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return role.NodeID{}, nodeNotFound
	}
	return role.NodeID{UUID: u}, nil
}

// by is the Admin's name for the record. ReconfirmedSession always has a
// session.
func by(a identity.Admin) string {
	acc, _ := a.Account()
	return acc.Profile().DisplayName
}

func (h handlers) preview(ctx context.Context, _ identity.Admin, in *idInput) (*previewOutput, error) {
	s, err := h.service()
	if err != nil {
		return nil, err
	}
	target, err := nodeID(in.ID)
	if err != nil {
		return nil, err
	}
	p, err := s.Preview(ctx, target)
	if errors.Is(err, handover.ErrNoNode) {
		return nil, nodeNotFound
	}
	if err != nil {
		return nil, err
	}
	return &previewOutput{Body: previewOf(p)}, nil
}

func (h handlers) start(ctx context.Context, a identity.Admin, in *startInput) (*startedOutput, error) {
	s, err := h.service()
	if err != nil {
		return nil, err
	}
	target, err := nodeID(in.ID)
	if err != nil {
		return nil, err
	}
	r := handover.StartRequest{By: by(a), TimeZone: in.Body.TimeZone}
	for _, raw := range in.Body.ContinueWithout {
		u, err := storage.ParseUUID(raw)
		if err != nil {
			return nil, api.Invalid.On("continueWithout", "Use the ids of the Nodes the preview lists.")
		}
		r.ContinueWithout = append(r.ContinueWithout, role.NodeID{UUID: u})
	}
	if z := r.TimeZone; z != nil && *z != "" {
		if _, err := time.LoadLocation(*z); err != nil {
			return nil, api.Invalid.On("timeZone", "There's no time zone named "+*z+". Choose one from the list.")
		}
	}
	id, err := s.Start(ctx, target, r)
	if refused, ok := errors.AsType[*handover.RefusedError](err); ok {
		return nil, Refused.With(refusalOf(refused.Refusal))
	}
	switch {
	case errors.Is(err, handover.ErrNoNode):
		return nil, nodeNotFound
	case errors.Is(err, handover.ErrBusy):
		return nil, api.LifecycleBusy
	case err != nil:
		return nil, err
	}
	return &startedOutput{Body: started{ID: id}}, nil
}

func (h handlers) progress(_ context.Context, a identity.Account, _ *struct{}) (*progressOutput, error) {
	s, err := h.running()
	if err != nil {
		return nil, err
	}
	p, ok := s.Progress()
	if !ok {
		return nil, NotRunning
	}
	out := progress{
		ID:      p.ID,
		Side:    p.Side,
		Stage:   p.Stage,
		Peer:    p.Peer,
		Self:    p.Self,
		Until:   p.Until,
		Abandon: abandon{Since: p.Abandon.Since, Offered: p.Abandon.Offered},
		Reason:  string(p.Reason),
	}
	if _, admin := a.AsAdmin(); admin {
		out.Sent, out.Total, out.Rate, out.LeftSeconds = p.Sent, p.Total, p.Rate, int64(p.Left/time.Second)
	}
	return &progressOutput{Body: out}, nil
}

func (h handlers) cancel(ctx context.Context, a identity.Admin, _ *struct{}) (*struct{}, error) {
	s, err := h.running()
	if err != nil {
		return nil, err
	}
	switch err := s.Cancel(ctx, by(a)); {
	case errors.Is(err, handover.ErrNoRun):
		return nil, NotRunning
	case errors.Is(err, handover.ErrCommitted):
		return nil, Committed
	case err != nil:
		return nil, err
	}
	return &struct{}{}, nil
}

func (h handlers) abandon(ctx context.Context, a identity.Admin, in *abandonInput) (*struct{}, error) {
	s, err := h.running()
	if err != nil {
		return nil, err
	}
	switch err := s.Abandon(ctx, by(a), in.Body.Typed); {
	case errors.Is(err, handover.ErrNoRun):
		return nil, NotRunning
	case errors.Is(err, handover.ErrTyped):
		return nil, TypedMismatch
	case errors.Is(err, handover.ErrNotAbandonable):
		return nil, NotAbandonable
	case err != nil:
		return nil, err
	}
	return &struct{}{}, nil
}

var cases = map[handover.Case]string{
	handover.CaseRefused: "refused",
	handover.CaseAsks:    "asks",
	handover.CaseReady:   "ready",
}

var askKinds = map[handover.AskKind]string{
	handover.AskCantConnect: "cantConnect",
	handover.AskStraggler:   "straggler",
}

func refusalOf(r handover.Refusal) refusal {
	return refusal{Reason: string(r.Reason), Need: r.Need, Free: r.Free, TargetVersion: r.TargetVersion, SelfVersion: r.SelfVersion}
}

func previewOf(p handover.Preview) preview {
	out := preview{
		Case:            cases[p.Case],
		Asks:            make([]ask, 0, len(p.Asks)),
		Tells:           tellsOf(p.Tells),
		Details:         detailsOf(p.Details),
		EstimateSeconds: int64(p.Estimate / time.Second),
		Bytes:           p.Bytes,
		Self:            p.Self,
		Target:          p.Target,
	}
	if p.Refusal != nil {
		r := refusalOf(*p.Refusal)
		out.Refusal = &r
	}
	for _, a := range p.Asks {
		out.Asks = append(out.Asks, ask{Kind: askKinds[a.Kind], NodeID: a.Node.String(), Name: a.Name})
	}
	return out
}

func tellsOf(t handover.Tells) tells {
	out := tells{
		Offline:          nonNil(t.Offline),
		OnlyOnTarget:     t.OnlyOnTarget,
		Rollback:         t.Rollback,
		TimeZone:         t.TimeZone,
		CertificateFiles: t.CertificateFiles,
	}
	if t.Mail != nil {
		out.Mail = &mailTell{Host: t.Mail.Host, Port: int(t.Mail.Port)}
	}
	return out
}

func detailsOf(d handover.Details) details {
	out := details{
		TargetVersion:                d.TargetVersion,
		TargetFree:                   d.TargetFree,
		Need:                         d.Need,
		AllConnect:                   d.AllConnect,
		MediaServers:                 nonNil(d.MediaServers),
		NodeLinkTransfers:            make([]pairFact, 0, len(d.ViaPairs)),
		HomeFolderBecomesDestination: d.HomeFolderBecomesDestination,
		PostersAgain:                 d.PostersAgain,
		PagesThroughTarget:           d.PagesThroughTarget,
		RelayHTTPSPauses:             d.RelayHTTPSPauses,
	}
	for _, f := range d.ViaPairs {
		out.NodeLinkTransfers = append(out.NodeLinkTransfers, pairFact{A: f.A, B: f.B, Count: f.Count})
	}
	return out
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
