package mail_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"strings"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/mail/mailtest"
	"github.com/jatassi/slipstream/internal/secret/secrettest"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

var grace = mail.Address{Name: "Grace Hopper", Email: "grace@example.com"}

func TestTestMessageRendersOnTheLayout(t *testing.T) {
	cases := []struct {
		name  string
		email mail.TestEmail
	}{
		{"SlipStream", mail.TestEmail{}},
		{"media-pc", mail.TestEmail{ServerName: "media-pc", URL: "http://media-pc:8484"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, err := mail.TestMessage(grace, c.email)
			if err != nil {
				t.Fatal(err)
			}
			if m.To != grace || !strings.Contains(m.Subject, c.name) || !strings.Contains(m.Text, c.name) || !strings.Contains(m.HTML, c.name) {
				t.Fatalf("to %+v subject %q text %q, want %+v and each naming %s", m.To, m.Subject, m.Text, grace, c.name)
			}
			link := c.email.URL != ""
			if strings.Contains(m.Text, "http") != link || strings.Contains(m.HTML, `href="http`) != link || !strings.Contains(m.HTML, "<html") {
				t.Fatalf("text %q and HTML\n%s\nwant the layout, with a button to the server only when it has an address", m.Text, m.HTML)
			}
		})
	}
}

func TestABlockTakesOnlyWebLinks(t *testing.T) {
	files := fstest.MapFS{
		"link.html.tmpl":   {Data: []byte(`{{define "body"}}{{button "Open" .}}{{end}}`)},
		"link.txt.tmpl":    {Data: []byte(`{{define "subject"}}Link{{end}}{{define "body"}}{{button "Open" .}}{{end}}`)},
		"images.html.tmpl": {Data: []byte(`{{define "body"}}<p>Hi</p>{{images .}}{{end}}`)},
		"images.txt.tmpl":  {Data: []byte(`{{define "subject"}}Images{{end}}{{define "body"}}Hi{{end}}`)},
	}
	link := mail.MustTemplate[string](files, "link")
	images := mail.MustTemplate[[]mail.Image](files, "images")
	poster := func(path string) mail.Image {
		return mail.Image{URL: "https://slipstream.example.com/api/v1/signup-links/posters/" + path}
	}
	for _, c := range []struct {
		name   string
		render func() (mail.Message, error)
		err    string
	}{
		{"a script button", func() (mail.Message, error) { return link.Render(grace, "javascript:alert(1)") }, `button link "javascript:alert(1)" isn't an http or https URL`},
		{"a script image", func() (mail.Message, error) {
			return images.Render(grace, []mail.Image{poster("a"), {URL: "javascript:alert(1)"}})
		}, `image "javascript:alert(1)" isn't an http or https URL`},
		{"four images", func() (mail.Message, error) {
			return images.Render(grace, []mail.Image{poster("a"), poster("b"), poster("c"), poster("d")})
		}, "an images block holds at most 3 images, not 4"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := c.render(); err == nil || !strings.Contains(err.Error(), c.err) {
				t.Fatalf("Render = %v, want %s", err, c.err)
			}
		})
	}
	m, err := link.Render(grace, "https://slipstream.example.com/signup#token=a&b")
	if err != nil {
		t.Fatal(err)
	}
	if want := `href="https://slipstream.example.com/signup#token=a&amp;b"`; strings.Count(m.HTML, want) != 2 {
		t.Fatalf("HTML has %d of %s, want the VML and the link:\n%s", strings.Count(m.HTML, want), want, m.HTML)
	}
	if want := "Open: https://slipstream.example.com/signup#token=a&b\n"; m.Text != want {
		t.Fatalf("Text = %q, want %q", m.Text, want)
	}
	m, err = images.Render(grace, []mail.Image{poster("a&b"), poster("c")})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(m.HTML, "<img ") != 2 || !strings.Contains(m.HTML, `src="https://slipstream.example.com/api/v1/signup-links/posters/a&amp;b"`) || m.Text != "Hi\n" {
		t.Fatalf("two images = HTML\n%s\ntext %q, want two pictures and a text part without them", m.HTML, m.Text)
	}
}

func TestATemplateWithoutASubjectPanics(t *testing.T) {
	files := fstest.MapFS{
		"bare.html.tmpl": {Data: []byte(`{{define "body"}}Hi{{end}}`)},
		"bare.txt.tmpl":  {Data: []byte(`{{define "body"}}Hi{{end}}`)},
	}
	defer func() {
		if got := recover(); got != "mail: template bare needs body in both files and subject in its text file" {
			t.Fatalf("panic = %v", got)
		}
	}()
	mail.MustTemplate[struct{}](files, "bare")
}

func TestAnUpdateStoresWhenItWasSavedThenCallsSaved(t *testing.T) {
	lib := storagetest.Library(t, mail.Schema())
	var saved []time.Time
	m := mail.New(mail.Config{Library: lib, Saved: func(ctx context.Context) {
		s, err := mail.ReadSettings(ctx, lib)
		if err != nil {
			t.Error(err)
		}
		saved = append(saved, s.SavedAt)
	}})
	before := time.Now()
	host := "smtp.example.com"
	got, err := m.Update(t.Context(), mail.Patch{Host: &host})
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || !saved[0].Equal(got.SavedAt) || got.SavedAt.Before(before.Truncate(time.Microsecond)) || got.SavedAt.After(time.Now()) {
		t.Fatalf("Update saved at %v, Saved read %v, want one call reading the committed save since %v", got.SavedAt, saved, before)
	}
	var port uint16
	if _, err := m.Update(t.Context(), mail.Patch{Port: &port}); err == nil || len(saved) != 1 {
		t.Fatalf("Update to port 0 = %v and Saved called %d times, want the CHECK's error and no second call", err, len(saved))
	}
}

func TestSetUpStoresOnlyWhileNoHostIsSet(t *testing.T) {
	for _, tc := range []struct {
		name, host, want string
		stored           bool
	}{
		{name: "not set up", want: "v1.example.com", stored: true},
		{name: "set up", host: "smtp.example.com", want: "smtp.example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lib := storagetest.Library(t, mail.Schema())
			m := mail.New(mail.Config{Library: lib, Sealer: secrettest.Sealer(t)})
			if tc.host != "" {
				if _, err := m.Update(t.Context(), mail.Patch{Host: &tc.host}); err != nil {
					t.Fatal(err)
				}
			}
			host, password := "v1.example.com", "hunter2"
			var stored bool
			err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				var err error
				stored, err = m.SetUpIn(ctx, tx, mail.Patch{Host: &host, Password: &password})
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			server, _, err := m.Server(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if stored != tc.stored || server.Host != tc.want || (server.Password == password) != tc.stored {
				t.Errorf("SetUpIn stored = %t, leaving %s with password %q, want %t and %s", stored, server.Host, server.Password, tc.stored, tc.want)
			}
		})
	}
}

func TestAServerWithNoHostIsNotSetUp(t *testing.T) {
	got, err := mail.SMTP{Timings: mail.DefaultTimings()}.Send(t.Context(), mail.Message{To: grace})
	if err != nil || got != (mail.Outcome{Kind: mail.NotSetUp}) {
		t.Fatalf("Send = %+v, %v", got, err)
	}
}

// TestReachDialsAsSendWould: a server that takes the connection is reached
// over plaintext, and isn't over implicit TLS when no handshake finishes.
func TestReachDialsAsSendWould(t *testing.T) {
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	addr := netip.MustParseAddrPort(l.Addr().String())
	reach := func(security mail.Security) error {
		s := mail.Server{Host: addr.Addr().String(), Port: addr.Port(), Security: security}
		return mail.SMTP{Server: s, Timings: mail.DefaultTimings()}.Reach(t.Context())
	}
	if err := reach(mail.StartTLS); err != nil {
		t.Fatalf("Reach over plaintext: %v", err)
	}
	if err := reach(mail.TLS); err == nil {
		t.Fatal("reached over implicit TLS with no handshake")
	}
}

func TestSendInsideWritePanics(t *testing.T) {
	lib := storagetest.Library(t)
	for name, s := range map[string]mail.Sender{"smtp": mail.SMTP{}, "mailtest": mailtest.New()} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got := recover(); got != "mail: Send inside Write; send after the commit" {
					t.Fatalf("panic = %v", got)
				}
			}()
			_ = lib.Write(t.Context(), func(ctx context.Context, _ *storage.Tx[storage.Library]) error {
				_, _ = s.Send(ctx, mail.Message{To: grace})
				return nil
			})
		})
	}
}

func newLog() (*slog.Logger, *bytes.Buffer) {
	var b bytes.Buffer
	noTime := func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == slog.TimeKey {
			return slog.Attr{}
		}
		return a
	}
	return slog.New(slog.NewTextHandler(&b, &slog.HandlerOptions{ReplaceAttr: noTime})), &b
}

func TestTheOutboxLogsAMessageTheServerRefused(t *testing.T) {
	sender := mailtest.New()
	sender.Answer(mail.Outcome{Kind: mail.Failed, Reply: "550 5.1.1 Mailbox unavailable"})
	log, out := newLog()
	box := mail.NewOutbox(sender, log)
	box.Post(mail.Message{To: grace, Subject: "Your SlipStream PIN was turned off"})
	if err := box.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := sender.Sent(); len(got) != 1 || got[0].Subject != "Your SlipStream PIN was turned off" {
		t.Fatalf("sent %+v", got)
	}
	want := `level=WARN msg="mail not sent" to=grace@example.com subject="Your SlipStream PIN was turned off" outcome=failed reply="550 5.1.1 Mailbox unavailable"` + "\n"
	if out.String() != want {
		t.Fatalf("log = %q, want %q", out.String(), want)
	}
}

func TestTheOutboxSendsNothingAfterClose(t *testing.T) {
	sender := mailtest.New()
	log, out := newLog()
	box := mail.NewOutbox(sender, log)
	if err := box.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	box.Post(mail.Message{To: grace, Subject: "Your email changed"})
	if got := sender.Sent(); len(got) != 0 {
		t.Fatalf("sent %+v after Close", got)
	}
	want := `level=WARN msg="mail not sent" to=grace@example.com subject="Your email changed" reason="shutting down"` + "\n"
	if out.String() != want {
		t.Fatalf("log = %q, want %q", out.String(), want)
	}
}

type stuck struct{}

func (stuck) Send(ctx context.Context, _ mail.Message) (mail.Outcome, error) {
	<-ctx.Done()
	return mail.Outcome{Kind: mail.Failed, Reply: ctx.Err().Error()}, nil
}

func TestCloseCancelsSendsStillInFlightAtItsDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log, out := newLog()
		box := mail.NewOutbox(stuck{}, log)
		box.Post(mail.Message{To: grace, Subject: "Confirm your new email"})
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		start := time.Now()
		if err := box.Close(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Close = %v", err)
		}
		if waited := time.Since(start); waited != 10*time.Second {
			t.Fatalf("Close returned after %v", waited)
		}
		want := `level=WARN msg="mail not sent" to=grace@example.com subject="Confirm your new email" outcome=failed reply="context canceled"` + "\n"
		if out.String() != want {
			t.Fatalf("log = %q, want %q", out.String(), want)
		}
	})
}
