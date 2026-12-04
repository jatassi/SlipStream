package requeststest

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	netmail "net/mail"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	gosmtp "github.com/emersion/go-smtp"
)

var smtpAt = netip.MustParseAddrPort("127.0.0.40:2525")

// Letter is one message the World's mail server received, to one address.
type Letter struct {
	To      string
	Subject string
	Text    string
}

// Mailbox is an SMTP server on the World's network that keeps every
// message it receives.
type Mailbox struct {
	mu      sync.Mutex
	letters []Letter
	open    int
	most    int
	// signIn is the code each sign-in is refused with, 0 for none.
	signIn int
	// refused are the addresses the server refuses.
	refused []string
}

// ServeMail starts a mail server on the World's network and sets the email
// setting to it.
func (w *World) ServeMail(t *testing.T) *Mailbox {
	t.Helper()
	l, err := w.sim.Listen(smtpAt)
	if err != nil {
		t.Fatal(err)
	}
	box := &Mailbox{}
	s := gosmtp.NewServer(box)
	s.Domain = "mail.test"
	go func() { _ = s.Serve(l) }()
	t.Cleanup(func() { _ = s.Close() })
	body := `{"host":"` + smtpAt.Addr().String() + `","port":` + strconv.Itoa(int(smtpAt.Port())) + `,"security":"none","fromAddress":"slipstream@home.test","fromName":"SlipStream"}`
	if a := w.Keyed(t, http.MethodPatch, "/api/v1/mail/settings", body); a.Status != http.StatusOK {
		t.Fatalf("saving the email setting = %d %s, want 200", a.Status, a.Body)
	}
	return box
}

// Letters is every message received so far, oldest first.
func (m *Mailbox) Letters() []Letter {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.letters)
}

// Sessions is the most SMTP sessions the server has had open at once.
func (m *Mailbox) Sessions() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.most
}

// RefuseSignIn has the server refuse each sign-in with code from now on,
// as a server does at MAIL FROM: a 4xx fails the send for now, a 5xx
// refuses it. 0 accepts again.
func (m *Mailbox) RefuseSignIn(code int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.signIn = code
}

// RefuseRecipient has the server refuse every message to address.
func (m *Mailbox) RefuseRecipient(address string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refused = append(m.refused, address)
}

func (m *Mailbox) NewSession(*gosmtp.Conn) (gosmtp.Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.open++
	m.most = max(m.most, m.open)
	return &letter{box: m}, nil
}

type letter struct {
	box *Mailbox
	to  []string
}

func (l *letter) Mail(string, *gosmtp.MailOptions) error {
	l.box.mu.Lock()
	defer l.box.mu.Unlock()
	if l.box.signIn != 0 {
		return &gosmtp.SMTPError{Code: l.box.signIn, Message: "sign-in refused"}
	}
	return nil
}

func (*letter) Reset() {}

func (l *letter) Logout() error {
	l.box.mu.Lock()
	defer l.box.mu.Unlock()
	l.box.open--
	return nil
}

func (l *letter) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	l.box.mu.Lock()
	refused := slices.Contains(l.box.refused, to)
	l.box.mu.Unlock()
	if refused {
		return &gosmtp.SMTPError{Code: 550, Message: "no such mailbox"}
	}
	l.to = append(l.to, to)
	return nil
}

func (l *letter) Data(r io.Reader) error {
	msg, err := netmail.ReadMessage(r)
	if err != nil {
		return fmt.Errorf("read the message: %w", err)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
	if err != nil {
		return fmt.Errorf("read the subject: %w", err)
	}
	text, err := plainText(msg.Header.Get("Content-Type"), msg.Body)
	if err != nil {
		return err
	}
	l.box.mu.Lock()
	defer l.box.mu.Unlock()
	for _, to := range l.to {
		l.box.letters = append(l.box.letters, Letter{To: to, Subject: subject, Text: text})
	}
	return nil
}

// plainText is the text/plain part of a body of type kind.
func plainText(kind string, body io.Reader) (string, error) {
	media, params, err := mime.ParseMediaType(kind)
	if err != nil {
		return "", fmt.Errorf("read the content type: %w", err)
	}
	if !strings.HasPrefix(media, "multipart/") {
		b, err := io.ReadAll(body)
		return strings.ReplaceAll(string(b), "\r\n", "\n"), err
	}
	parts := multipart.NewReader(body, params["boundary"])
	for {
		p, err := parts.NextPart()
		if err != nil {
			return "", fmt.Errorf("find the text part: %w", err)
		}
		inner := p.Header.Get("Content-Type")
		if strings.HasPrefix(inner, "text/plain") || strings.HasPrefix(inner, "multipart/") {
			return plainText(inner, p)
		}
	}
}
