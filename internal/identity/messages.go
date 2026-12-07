package identity

import (
	"embed"
	"io/fs"
	"time"

	"github.com/jatassi/slipstream/internal/mail"
)

//go:embed templates/*.tmpl
var templateFiles embed.FS

var templates = func() fs.FS {
	sub, err := fs.Sub(templateFiles, "templates")
	if err != nil {
		panic(err)
	}
	return sub
}()

var (
	signupMail       = mail.MustTemplate[linkMailData](templates, "signup")
	resetMail        = mail.MustTemplate[linkMailData](templates, "reset")
	setPINMail       = mail.MustTemplate[linkMailData](templates, "set-pin")
	confirmEmailMail = mail.MustTemplate[linkMailData](templates, "confirm-email")
	pinOffMail       = mail.MustTemplate[pinOffData](templates, "pin-off")
	emailChangedMail = mail.MustTemplate[emailChangedData](templates, "email-changed")
)

// linkMailData is what an email carrying a link says. Expires and
// Replaces are already written out in the Controller's zone.
type linkMailData struct {
	AdminName  string
	ServerName string
	Email      string
	URL        string
	Expires    string
	// Replaces is when the link this one withdrew was sent, "" for none.
	Replaces string
	// Title and Posters are a Signup link page's title and first posters.
	Title   string
	Posters []mail.Image
}

// mailPosters is how many posters a Signup email shows.
const mailPosters = 3

type pinOffData struct {
	Email string
	Count int
}

type emailChangedData struct{ NewEmail string }

func (s *Service) when(t time.Time) string {
	zone := time.UTC
	if s.zone != nil {
		zone = s.zone()
	}
	return t.In(zone).Format("Monday, January 2, 2006 at 3:04 PM MST")
}

func orYourAdmin(name string) string {
	if name == "" {
		return "Your Admin"
	}
	return name
}

func post[D any](s *Service, to mail.Address, t mail.Template[D], data D) error {
	m, err := t.Render(to, data)
	if err != nil {
		return err
	}
	s.outbox.Post(m)
	return nil
}
