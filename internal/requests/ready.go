package requests

import (
	"context"
	"embed"
	"io/fs"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

//go:embed templates/ready.html.tmpl templates/ready.txt.tmpl
var templateFiles embed.FS

var readyMail = func() mail.Template[readyData] {
	sub, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		panic(err)
	}
	return mail.MustTemplate[readyData](sub, "ready")
}()

// readyTo is one email that a Request is ready to watch.
type readyTo struct {
	Account identity.AccountID
	Address mail.Address
	Request ID
	Work    works.WorkID
	Title   string
}

type readyData struct {
	Title string
	// App is "" when Open in has no link.
	App     string
	OpenURL string
	// RequestURL is "" when the Node has no external address.
	RequestURL string
}

// postReady emails the requester and each Watcher of ids that the Request
// is ready to watch, each whose choice is on. It posts nothing while mail
// isn't set up, and runs after the Write that stamped ids commits.
func (s *Requests) postReady(ctx context.Context, snap *snapshot, ids []ID) {
	if len(ids) == 0 {
		return
	}
	var (
		to      []readyTo
		address identity.Address
	)
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		ms, err := mail.ReadSettings(ctx, r)
		if err != nil || ms.Host == "" {
			return err
		}
		if address, err = identity.AddressIn(ctx, r); err != nil {
			return err
		}
		to, err = s.readyRecipientsIn(ctx, r, snap, ids)
		return err
	})
	if err != nil {
		s.cfg.Log.Error("couldn't read who to email that a Request is ready to watch", "err", err.Error())
		return
	}
	for _, t := range to {
		data := readyData{Title: t.Title}
		if !address.IsZero() {
			data.RequestURL = address.URL().JoinPath("portal", "requests", t.Request.String()).String()
		}
		links, err := s.cfg.OpenIn(ctx, t.Account, t.Work)
		if err != nil {
			s.cfg.Log.Warn("couldn't read Open in for the ready to watch email, so it goes without it", "request", t.Request.String(), "err", err.Error())
		}
		if len(links) > 0 {
			data.App, data.OpenURL = links[0].App, links[0].URL
		}
		msg, err := readyMail.Render(t.Address, data)
		if err != nil {
			s.cfg.Log.Error("couldn't write the ready to watch email", "request", t.Request.String(), "err", err.Error())
			continue
		}
		s.cfg.Outbox.Post(msg)
	}
}

// readyRecipientsIn is the requester and each Watcher of ids with an
// email, an enabled Account and the ready email on.
func (s *Requests) readyRecipientsIn(ctx context.Context, r storage.Reader[storage.Library], snap *snapshot, ids []ID) ([]readyTo, error) {
	type pair struct {
		account identity.AccountID
		row     *Row
	}
	var (
		pairs    []pair
		accounts []identity.AccountID
	)
	for _, id := range ids {
		row := snap.rows[id]
		if row.Requester != nil {
			pairs = append(pairs, pair{row.Requester.Account, row})
			accounts = append(accounts, row.Requester.Account)
		}
		for _, w := range row.Watchers {
			pairs = append(pairs, pair{w.Account, row})
			accounts = append(accounts, w.Account)
		}
	}
	accounts = unique(accounts)
	contacts, err := identity.Contacts(ctx, r, accounts)
	if err != nil {
		return nil, err
	}
	on, err := emailWhenReadyIn(ctx, r, accounts)
	if err != nil {
		return nil, err
	}
	var out []readyTo
	for _, p := range pairs {
		c := contacts[p.account]
		if c.Disabled || c.Email == "" || !on[p.account] {
			continue
		}
		out = append(out, readyTo{
			Account: p.account, Address: mail.Address{Name: c.Name, Email: c.Email},
			Request: p.row.ID, Work: *p.row.Work, Title: p.row.Label,
		})
	}
	return out, nil
}
