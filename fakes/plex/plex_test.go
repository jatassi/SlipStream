package plex_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	conformance "github.com/jatassi/slipstream/conformance/plex"
	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/internal/mediaserver"
	"github.com/jatassi/slipstream/fakes/internal/plexaccount"
	"github.com/jatassi/slipstream/fakes/internal/serverfake"
	"github.com/jatassi/slipstream/fakes/plex"
	"github.com/jatassi/slipstream/fakes/plextv"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/storing"
)

func TestFakePlexConforms(t *testing.T) {
	for _, version := range plex.Versions {
		for _, root := range []string{"/media", `C:\Users\jackson\Media`} {
			for _, pass := range []bool{false, true} {
				srv := plex.Server{
					Name: "Den", Version: version, Identifier: "fake-plex-den", Tokens: []string{"server-token"}, Owner: "jackson",
					PlexPass: pass, Root: root,
				}
				name := version + "/" + filepath.Base(filepath.ToSlash(root)) + map[bool]string{false: "", true: "/plex pass"}[pass]
				t.Run(name+"/loopback", func(t *testing.T) {
					media := seeded(t)
					conformance.Run(t, target(t, faketest.Loopback(t, sections(t, srv), scenario.Scenario{Seed: "plex"}, faketest.WithMedia(media), faketest.As("Den")), srv))
				})
				t.Run(name+"/in memory", func(t *testing.T) {
					synctest.Test(t, func(t *testing.T) {
						media := seeded(t)
						conformance.Run(t, target(t, faketest.InMemory(t, sections(t, srv), scenario.Scenario{Seed: "plex"}, faketest.WithMedia(media), faketest.As("Den")), srv))
					})
				})
			}
		}
	}
}

// seeded is a media dir whose Movies and Movies 4K folders each hold one
// film, so their sections were scanned with content, and whose Fresh
// folder is empty.
func seeded(t *testing.T) string {
	t.Helper()
	media := t.TempDir()
	if err := os.MkdirAll(filepath.Join(media, "Fresh"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, section := range []string{"Movies", "Movies 4K"} {
		file := filepath.Join(media, section, "Metropolis (1927)", "Metropolis (1927).mkv")
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte("Metropolis "+section), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return media
}

func folder(t *testing.T, srv plex.Server, name string) link.ServerPath {
	t.Helper()
	root, err := link.ParsePath(srv.Root)
	if err != nil {
		t.Fatal(err)
	}
	r, err := storing.ParseRel(name)
	if err != nil {
		t.Fatal(err)
	}
	return root.Join(r)
}

func sections(t *testing.T, srv plex.Server) fake.Spec {
	t.Helper()
	srv.Sections = []plex.Section{
		{Key: "3", Title: "Movies", Type: "movie", Folders: []string{folder(t, srv, "Movies").String()}, Scanned: true},
		{Key: "4", Title: "Fresh", Type: "movie", Folders: []string{folder(t, srv, "Fresh").String()}},
		{Key: "5", Title: "Movies 4K", Type: "movie", Folders: []string{folder(t, srv, "Movies 4K").String()}, Scanned: true},
	}
	return plex.Playing(srv)
}

func target(t *testing.T, f faketest.Served, srv plex.Server) conformance.Target {
	t.Helper()
	return conformance.Target{
		Address: f.Address.URL(""), Token: "server-token", HTTP: f.Client,
		Section: "3", Folder: folder(t, srv, "Movies"),
		Disk:   conformance.DirDisk{Dir: filepath.Join(f.Media, "Movies")},
		Fresh:  &conformance.Library{Library: "4", Folder: folder(t, srv, "Fresh"), Disk: conformance.DirDisk{Dir: filepath.Join(f.Media, "Fresh")}},
		Second: &conformance.Library{Library: "5", Folder: folder(t, srv, "Movies 4K"), Disk: conformance.DirDisk{Dir: filepath.Join(f.Media, "Movies 4K")}},
		Play: func(t *testing.T, p conformance.Play) func() {
			if p.Audio != nil {
				f.Cue(t, "plex-streams", serverfake.SetStreams{Path: p.Path.String(), Streams: audioTracks(p.Audio.Position)})
			}
			played, _ := f.Cue(t, "plex-play", cued(p)).(plex.Played)
			return func() { f.Cue(t, "plex-stop", plex.Stop{Session: played.Session}) }
		},
		Fake: true, Settle: time.Second, Bound: 10 * time.Second,
		Log: slog.New(slog.NewTextHandler(t.Output(), nil)),
	}
}

// cued is the play cue for p, by jackson on Living Room.
func cued(p conformance.Play) plex.Play {
	return plex.Play{Play: serverfake.Play{
		Path: p.Path.String(), Version: p.Version.String(), User: "jackson", Player: "Living Room", PlayerKey: p.PlayerKey, Platform: p.Platform,
		Video: p.Streams.Video, Audio: p.Streams.Audio, Subtitles: p.Streams.Subtitles, ContainerChanged: p.Streams.ContainerChanged,
		Received: plex.ReceivedOf(p.Received), AudioTrack: serverfake.Track(p.Audio), SubtitleTrack: serverfake.Track(p.Subtitle), Reasons: p.Reasons,
	}}
}

// audioTracks are a file's streams with an audio track at position.
func audioTracks(position int) []mediaserver.Stream {
	out := []mediaserver.Stream{{Type: "video", Codec: "h264", Height: 1080}}
	for range position + 1 {
		out = append(out, mediaserver.Stream{Type: "audio", Codec: "aac", Channels: 2, Language: "eng"})
	}
	return out
}

// readPrefs is /:/prefs as each setting's value by its id.
func readPrefs(t *testing.T, f faketest.Served) map[string]any {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, f.Address.URL("/:/prefs?X-Plex-Token=server-token"), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	res, err := f.Client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	var prefs struct {
		MediaContainer struct {
			Setting []struct {
				ID    string `json:"id"`
				Value any    `json:"value"`
			}
		}
	}
	if err := json.NewDecoder(res.Body).Decode(&prefs); err != nil {
		t.Fatal(err)
	}
	got := map[string]any{}
	for _, s := range prefs.MediaContainer.Setting {
		got[s.ID] = s.Value
	}
	return got
}

// TestPrefsTakeTheWriteAndTheAdminsHand puts customConnections as
// SlipStream does, then allowedNetworks by the Admin's cue, and reads
// both back from /:/prefs. Only the PUT is captured, and an unknown
// setting is refused.
func TestPrefsTakeTheWriteAndTheAdminsHand(t *testing.T) {
	srv := plex.Server{Name: "Den", Version: plex.Versions[0], Identifier: "fake-plex-den", Tokens: []string{"server-token"}, Owner: "jackson", Root: "/media"}
	f := faketest.InMemory(t, plex.Playing(srv), scenario.Scenario{Seed: "plex"}, faketest.As("Den"))
	put := func(query string) int {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, f.Address.URL("/:/prefs?X-Plex-Token=server-token&"+query), http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		res, err := f.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	if got := put("customConnections=http://198.51.100.8:32400,http://[2001:db8:8::8]:32400"); got != http.StatusOK {
		t.Fatalf("PUT customConnections = %d, want 200", got)
	}
	if got := put("FriendlyName=Attic"); got != http.StatusBadRequest {
		t.Errorf("PUT FriendlyName = %d, want 400", got)
	}
	f.Cue(t, plex.SetPrefs.Name, map[string]string{"allowedNetworks": "192.168.1.0/255.255.255.0"})
	got := readPrefs(t, f)
	want := map[string]any{"customConnections": "http://198.51.100.8:32400,http://[2001:db8:8::8]:32400", "allowedNetworks": "192.168.1.0/255.255.255.0"}
	for id, v := range want {
		if got[id] != v {
			t.Errorf("%s reads %v, want %v", id, got[id], v)
		}
	}
	var puts []map[string]string
	for _, r := range f.Records(t) {
		if r.Kind == plex.Prefs.Kind {
			var set map[string]string
			if err := json.Unmarshal(r.Data, &set); err != nil {
				t.Fatal(err)
			}
			puts = append(puts, set)
		}
	}
	if len(puts) != 1 || puts[0]["customConnections"] != want["customConnections"] {
		t.Errorf("plex-prefs records %v, want the one customConnections PUT", puts)
	}
}

// TestTheScenarioSetsPlexsIPv6AndPlexPass plays a Scenario's Plex with
// each of ipv6 and plex_pass off, and turns Plex Pass back on with
// fake-plex-tv's cue, which fake-plex then answers.
func TestTheScenarioSetsPlexsIPv6AndPlexPass(t *testing.T) {
	for _, c := range []struct {
		name, ipv6, pass   string
		wantIPv6, wantPass bool
	}{
		{"both on", "", "", true, true},
		{"ipv6 off", "off", "", false, true},
		{"plex_pass off", "", "off", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := scenario.Scenario{
				Seed:    "plex",
				Nodes:   []scenario.Node{{Name: "home", Setup: scenario.SetupController, MediaServers: []scenario.MediaServer{{Kind: "plex", Name: "Den", IPv6: c.ipv6, PlexPass: c.pass}}}},
				Library: &scenario.Library{Roots: []scenario.LibraryRoot{{ContentType: "movie", Folder: "movies"}}},
			}
			shared := fake.NewShared()
			f := faketest.InMemory(t, plex.Fake, s, faketest.WithShared(shared), faketest.As("home"))
			tv := faketest.InMemory(t, plextv.Fake, s, faketest.WithShared(shared))
			account := plexaccount.Of(shared)
			account.Grant(account.Servers()[0].Identifier, "server-token")
			if got := readPrefs(t, f)["EnableIPv6"]; got != c.wantIPv6 {
				t.Errorf("EnableIPv6 reads %v, want %t", got, c.wantIPv6)
			}
			if got := subscriptions(t, f); got != [2]bool{c.wantPass, c.wantPass} {
				t.Errorf("myPlexSubscription and subscriptionActive read %v, want %t", got, c.wantPass)
			}
			tv.Cue(t, plextv.PlexPass.Name, map[string]bool{"active": !c.wantPass})
			if got := subscriptions(t, f); got != [2]bool{!c.wantPass, !c.wantPass} {
				t.Errorf("after the plextv-plex-pass cue Plex reads %v, want %t", got, !c.wantPass)
			}
		})
	}
}

// subscriptions are / myPlexSubscription and /myplex/account
// subscriptionActive.
func subscriptions(t *testing.T, f faketest.Served) [2]bool {
	t.Helper()
	var root struct {
		MediaContainer struct {
			MyPlexSubscription bool `json:"myPlexSubscription"`
		}
	}
	var account struct {
		MyPlex struct {
			SubscriptionActive bool `json:"subscriptionActive"`
		}
	}
	getJSON(t, f, "/", &root)
	getJSON(t, f, "/myplex/account", &account)
	return [2]bool{root.MediaContainer.MyPlexSubscription, account.MyPlex.SubscriptionActive}
}

func getJSON(t *testing.T, f faketest.Served, path string, out any) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, f.Address.URL(path+"?X-Plex-Token=server-token"), http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	res, err := f.Client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}
