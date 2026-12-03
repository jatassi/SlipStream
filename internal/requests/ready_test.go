package requests

import (
	"flag"
	"testing"

	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/mail/mailtest"
)

var update = flag.Bool("update", false, "rewrite the golden emails under testdata/mail")

func TestReadyMailMatchesItsGolden(t *testing.T) {
	sam := mail.Address{Name: "Sam Reed", Email: "sam@example.com"}
	m, err := readyMail.Render(sam, readyData{
		Title: "The Quiet Orchard", App: "Plex", OpenURL: "https://app.plex.tv/desktop#!/server/abc/details?key=%2Flibrary%2Fmetadata%2F7",
		RequestURL: "https://slipstream.example.com/portal/requests/0b6f3a52-6f0e-4d8f-9f43-2d4c1a0e7b19",
	})
	if err != nil {
		t.Fatal(err)
	}
	if m.Subject != "The Quiet Orchard is ready to watch" || m.To != sam {
		t.Fatalf("to %+v subject %q", m.To, m.Subject)
	}
	mailtest.Golden(t, m, "testdata/mail", "ready", *update)
}
