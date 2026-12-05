package providers

// Email sends one message to each address through the SMTP server set up
// under Email, on mail's branded layout with a text part, and the poster
// inline for an Admin's connection. The mail protocol itself is the
// Node's, in internal/mail, so this file follows no provider's page.

import (
	"cmp"
	"embed"
	"io/fs"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/mail"
)

// posterCID is the Content-ID the HTML shows the inline poster by.
const posterCID = "poster"

var email = Provider{
	ID:    "email",
	Label: "Email",
	Fields: []Field{
		{Key: "addresses", Label: "Addresses", Kind: List, Help: "Each address gets its own message, sent through the mail server set up under Email."},
	},
	Image:    Bytes,
	Host:     noHost,
	Build:    buildEmail,
	Classify: classifyEmail,
}

//go:embed templates/email.html.tmpl templates/email.txt.tmpl
var templateFiles embed.FS

var emailMail = func() mail.Template[emailData] {
	sub, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		panic(err)
	}
	return mail.MustTemplate[emailData](sub, "email")
}()

type emailData struct {
	Heading string
	Lines   []string
	Buttons []mail.Button
	Poster  bool
	Footer  *Reader
}

func buildEmail(p Payload) (Outbound, error) {
	d := emailDataOf(p)
	m, err := emailMail.Render(mail.Address{}, d)
	if err != nil {
		return Outbound{}, err
	}
	var out []Mail
	for _, to := range p.list("addresses") {
		if slices.Contains(p.Accepted, to) {
			continue
		}
		e := Mail{To: to, Subject: m.Subject, Text: m.Text, HTML: m.HTML}
		if d.Poster {
			e.Inline = []Part{{ContentID: posterCID, Type: p.Poster.Type, Name: p.Poster.Name, Body: p.Poster.Bytes}}
		}
		out = append(out, e)
	}
	return Outbound{Mail: out}, nil
}

func emailDataOf(p Payload) emailData {
	d := emailData{Heading: p.Message.Title, Lines: p.Message.Lines, Poster: p.Poster != nil && p.Reader == nil, Footer: p.Reader}
	for _, o := range p.Message.OpenIn {
		d.Buttons = append(d.Buttons, mail.Button{Label: "Open in " + o.App, URL: o.URL})
	}
	if l := p.Message.Link; l.Path != "" {
		d.Buttons = append(d.Buttons, mail.Button{Label: cmp.Or(l.Label, linkLabel), URL: l.Path})
	}
	return d
}

// classifyEmail reads each address's reply. A refusal of the mail server
// or of an address pauses the connection, since only the Admin can fix
// it. A refusal of the message gives it up. Anything else is retried,
// to the addresses that didn't take it yet.
func classifyEmail(r Reply, _ time.Time) Verdict {
	if r.Mail == nil {
		return Verdict{Outcome: Transient, Reason: r.Down}
	}
	var accepted []string
	for _, m := range r.Mail {
		if m.Sent {
			accepted = append(accepted, m.To)
		}
	}
	for _, m := range r.Mail {
		switch {
		case m.NotSetUp:
			return Verdict{Outcome: RefusedConnection, Reason: Reason{Code: MailNotSetUp}, Accepted: accepted}
		case m.Permanent && (m.Step == StepConnect || m.Step == StepFrom):
			return Verdict{Outcome: RefusedConnection, Reason: Reason{Code: MailAuth}, Accepted: accepted}
		case m.Permanent && m.Step == StepRcpt:
			return Verdict{Outcome: RefusedConnection, Reason: Reason{Code: MailRecipient, To: m.To, Field: "addresses"}, Accepted: accepted}
		case m.Permanent && m.Step == StepData:
			return Verdict{Outcome: RefusedContent, Reason: Reason{Code: MailData}, Accepted: accepted}
		}
	}
	if len(accepted) == len(r.Mail) {
		return Verdict{Outcome: Sent, Accepted: accepted}
	}
	return Verdict{Outcome: Transient, Reason: Reason{Code: Network}, Accepted: accepted}
}
