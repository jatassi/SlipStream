package mediaservers_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	fakeplex "github.com/jatassi/slipstream/fakes/plex"
	fakeplextv "github.com/jatassi/slipstream/fakes/plextv"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/mediaservers/mstest"
	"github.com/jatassi/slipstream/internal/storage"
)

const (
	adminURL = "https://plex.example.test:443"
	relay4   = "http://198.51.100.8:32400"
	relay6   = "http://[2001:db8:8::8]:32400"
	newRelay = "http://203.0.113.50:32400"
)

// publish is one PublishRelay run. A crash before the PUT is the link
// failing SetCustom; a crash after it is also failing, which rolls back the
// second write.
type publish struct {
	want                 []string
	crashBefore, crashAt bool
	manual               []string
}

// TestPublishRelayConvergesOnWant runs PublishRelay on a Plex home reaches,
// which lists the Admin's own URL, and reads what Plex lists after the
// last run, what each run handed the Admin to add by hand, and what Plex
// listed when also ran.
func TestPublishRelayConvergesOnWant(t *testing.T) {
	for _, c := range []struct {
		name     string
		listed   []string
		unwrites bool
		runs     []publish
		want     []string
		puts     int
	}{
		{name: "keeps the Admin's URLs", listed: []string{adminURL}, runs: []publish{{want: []string{relay4, relay6}}}, want: []string{adminURL, relay4, relay6}, puts: 1},
		{name: "removes only its own", listed: []string{adminURL}, runs: []publish{{want: []string{relay4}}, {want: []string{newRelay}}}, want: []string{adminURL, newRelay}, puts: 2},
		{
			name: "never records an already-listed URL", listed: []string{adminURL, relay4},
			runs: []publish{{want: []string{relay4, relay6}}, {}}, want: []string{adminURL, relay4}, puts: 2,
		},
		{
			name: "converges after a crash before the PUT", listed: []string{adminURL},
			runs: []publish{{want: []string{relay4}, crashBefore: true}, {want: []string{relay4}}, {}}, want: []string{adminURL}, puts: 2,
		},
		{
			name: "converges after a crash after the PUT", listed: []string{adminURL},
			runs: []publish{{want: []string{relay4}, crashAt: true}, {}}, want: []string{adminURL}, puts: 2,
		},
		{
			name: "unmeasured writes nothing and hands over what Plex doesn't list", listed: []string{adminURL, relay4}, unwrites: true,
			runs: []publish{{want: []string{relay4, relay6}, manual: []string{relay6}}}, want: []string{adminURL, relay4},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				if !c.unwrites {
					mediaservers.MeasurePlexPrefsWrite(t)
				}
				w, id := relayedPlex(t, c.listed)
				for i, r := range c.runs {
					r.check(t, w, id, i, !c.unwrites)
				}
				if got, puts := listed(t, w, id), w.SetCustomCalls(id); !slices.Equal(got, c.want) || puts != c.puts {
					t.Errorf("Plex lists %v after %d writes, want %v after %d", got, puts, c.want, c.puts)
				}
			})
		})
	}
}

var errCrash = errors.New("the Controller stopped")

func (r publish) check(t *testing.T, w *mstest.World, id link.ServerID, i int, writes bool) {
	t.Helper()
	if r.crashBefore {
		w.RefuseSetCustom(w.Home)
	}
	var atAlso []string
	got, err := w.Moves().PublishRelay(t.Context(), id, r.want, func(context.Context, *storage.Tx[storage.Library]) error {
		atAlso = listed(t, w, id)
		if r.crashAt {
			return errCrash
		}
		return nil
	})
	if crashed := r.crashBefore || r.crashAt; crashed != (err != nil) {
		t.Fatalf("run %d: %v", i, err)
	}
	if err == nil && (got.Wrote != writes || !slices.Equal(got.Manual, r.manual)) {
		t.Errorf("run %d published %+v, want manual %v", i, got, r.manual)
	}
	if !r.crashBefore && writes && !sameSet(atAlso, append(without(listed(t, w, id), r.want), r.want...)) {
		t.Errorf("run %d: also ran while Plex listed %v", i, atAlso)
	}
}

// relayedPlex is a World with SlipStream signed in to Plex and a Plex home
// reaches saved, whose custom URLs are listed.
func relayedPlex(t *testing.T, custom []string) (*mstest.World, link.ServerID) {
	t.Helper()
	w := mstest.New(t)
	const machine = "fake-plex-living-room"
	p := w.Plex(t, fakeplex.Server{Name: "Living room", Version: "1.43.5.11029", Identifier: machine, Owner: "plex-admin", Root: "/media", Remote: true, Custom: custom},
		fakeplextv.Account{Username: "plex-admin", PlexPass: true})
	pin, err := w.Service.StartPlexPin(t.Context(), "https://slipstream.example.test/settings/system/media-servers")
	if err != nil {
		t.Fatal(err)
	}
	p.Approve(t, pin.AuthURL)
	time.Sleep(time.Second)
	if s, err := w.Service.PlexPin(t.Context(), pin.ID); err != nil || s.State != "signed_in" {
		t.Fatalf("the Plex sign-in is %+v, %v", s, err)
	}
	v, err := w.Service.Add(t.Context(), mediaservers.Draft{Kind: "plex", Name: "Living room Plex", PlexServer: machine, Reaching: w.Home})
	if err != nil {
		t.Fatal(err)
	}
	u, err := storage.ParseUUID(v.ID)
	if err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
	return w, link.ServerID{UUID: u}
}

func listed(t *testing.T, w *mstest.World, id link.ServerID) []string {
	t.Helper()
	x, err := w.Exposure(t.Context(), id)
	if err != nil || x.Exposed == nil {
		t.Fatalf("read the Plex: %+v, %v", x, err)
	}
	return x.Exposed.Custom
}

func without(from, drop []string) []string {
	return slices.DeleteFunc(slices.Clone(from), func(u string) bool { return slices.Contains(drop, u) })
}

func sameSet(a, b []string) bool { return len(without(a, b)) == 0 && len(without(b, a)) == 0 }
