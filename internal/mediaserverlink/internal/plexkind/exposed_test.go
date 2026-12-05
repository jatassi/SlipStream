package plexkind_test

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jatassi/slipstream/internal/mediaserverlink/internal/plexkind"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/storage"
)

// Plex Pass reads Unknown when GET / doesn't say, never No.
func TestExposedReadsPlexPassAsPlexSaysIt(t *testing.T) {
	for _, c := range []struct {
		name, field string
		want        link.Tri
	}{
		{"Plex Pass", `"myPlexSubscription":true,`, link.Yes},
		{"no Plex Pass", `"myPlexSubscription":false,`, link.No},
		{"not said", "", link.Unknown},
	} {
		t.Run(c.name, func(t *testing.T) {
			bodies := map[string]string{
				"/":               fmt.Sprintf(`{"MediaContainer":{%s"machineIdentifier":%q,"friendlyName":"Den","version":"1.43.5.11079"}}`, c.field, machine),
				"/myplex/account": `{"MyPlex":{"mappingState":"mapped"}}`,
				"/:/prefs":        `{"MediaContainer":{"Setting":[]}}`,
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(bodies[r.URL.Path]))
			}))
			defer srv.Close()
			conn := plexkind.Kind.Dial(link.Dialed{
				Server:  link.ServerRef{ID: link.ServerID{UUID: storage.NewUUID()}, Kind: "plex", Identity: machine},
				Address: srv.URL, Credential: link.Credential{Token: token}, DeviceID: "slipstream-test",
				HTTP: srv.Client(), Timings: link.DefaultTimings(), Versions: noVersions{}, Log: slog.New(slog.NewTextHandler(t.Output(), nil)),
			})
			x, err := conn.Exposed(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if x.PlexPass != c.want {
				t.Errorf("Plex Pass reads %v, want %v", x.PlexPass, c.want)
			}
		})
	}
}
