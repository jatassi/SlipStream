package e2e

import (
	"bufio"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	legoapi "github.com/go-acme/lego/v5/acme/api"

	"github.com/jatassi/slipstream/fakes/acme"
	"github.com/jatassi/slipstream/fakes/events"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/plex"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/mediaserverlink"
)

// relayName is the name the relay Scenarios' DNS points at relay-fra.
const relayName = "slipstream.relay.localhost"

// ipv4Only takes IPv6 off the relay Scenarios' VPS sites and DNS names. A
// relay binds [::] only on a host with IPv6, and a relay that has a global
// IPv6 it can't bind never passes the certificate's name gate, so the
// tier runs the relay on IPv4 on every host. The relaying package's
// TestListenersBindEachFamily owns the family binds.
func ipv4Only(s *scenario.Scenario) {
	for i := range s.Network.Sites {
		if strings.HasPrefix(s.Network.Sites[i].Name, "vps") {
			s.Network.Sites[i].Prefix6, s.Network.Sites[i].Firewall6 = "", ""
		}
	}
	for i := range s.Network.DNS {
		s.Network.DNS[i].AAAA = nil
	}
}

type relayWorld struct {
	s   scenario.Scenario
	run *world.Run
	a   *worldtest.API
	// atlas and fra are the Controller's and relay-fra's Node ids, and ui
	// the UI and portal's Exposure id.
	atlas, fra, ui string
}

func launchRelay(t *testing.T, name string) *relayWorld {
	t.Helper()
	s, err := scenario.Load(name)
	if err != nil {
		t.Fatal(err)
	}
	ipv4Only(&s)
	w := &relayWorld{s: s, run: worldtest.LaunchScenario(t, s)}
	w.a = api(t, w.run)
	w.atlas, w.fra = w.a.Node("atlas").NodeID, w.a.Node("relay-fra").NodeID
	return w
}

func (w *relayWorld) admin(method, path, body string) worldtest.Reply {
	return w.a.Admin("atlas", method, path, body)
}

func (w *relayWorld) expect(t *testing.T, what, method, path, body string, status int) worldtest.Reply {
	t.Helper()
	r := w.admin(method, path, body)
	if r.Status != status {
		t.Fatalf("%s %s = %d %s, want %d", what, body, r.Status, r.Body, status)
	}
	return r
}

func (w *relayWorld) addExposure(t *testing.T, body string) string {
	t.Helper()
	var e idOnly
	decodeRaw(t, []byte(w.expect(t, "addExposure", http.MethodPost, "/api/v1/remote-access/exposures", body, http.StatusCreated).Body), &e)
	return e.ID
}

func (w *relayWorld) relayed(t *testing.T, exposure string) {
	t.Helper()
	w.expect(t, "editExposure", http.MethodPatch, "/api/v1/remote-access/exposures/"+exposure, `{"relayed":true}`, http.StatusOK)
}

type relaySetupView struct {
	Listeners []struct {
		Forward string `json:"forward"`
		Bound   bool   `json:"bound"`
	} `json:"listeners"`
	DNS *struct {
		Verdict string `json:"verdict"`
	} `json:"dns"`
	Plex []struct {
		Exposure string   `json:"exposure"`
		URLs     []string `json:"urls"`
		Listed   bool     `json:"listed"`
		Writes   bool     `json:"writes"`
	} `json:"plex"`
}

func (w *relayWorld) relaySetup(t *testing.T) relaySetupView {
	t.Helper()
	return *decode(t, "getRelaySetup", w.admin(http.MethodGet, "/api/v1/remote-access/relay-setup", ""), &relaySetupView{})
}

type certificateView struct {
	Stage   string     `json:"stage"`
	RetryAt *time.Time `json:"retryAt"`
	Cause   *string    `json:"cause"`
	Terms   *struct {
		Directory string `json:"directory"`
		URL       string `json:"url"`
		Accepted  bool   `json:"accepted"`
	} `json:"terms"`
}

func (w *relayWorld) certificate(t *testing.T) certificateView {
	t.Helper()
	return *decode(t, "getCertificate", w.admin(http.MethodGet, "/api/v1/certificates", ""), &certificateView{})
}

func (w *relayWorld) acceptTerms(t *testing.T) {
	t.Helper()
	c := w.certificate(t)
	if c.Terms == nil {
		t.Fatalf("getCertificate = %+v, want terms to accept", c)
	}
	body, err := json.Marshal(map[string]string{"directory": c.Terms.Directory, "url": c.Terms.URL})
	if err != nil {
		t.Fatal(err)
	}
	w.expect(t, "acceptCertificateTerms", http.MethodPost, "/api/v1/certificates/terms", string(body), http.StatusOK)
}

// portal walks the dialog's UI and portal steps: relay the UI and portal,
// name it, set the Address, wait until relay-fra binds it and its lookup
// names only relay-fra, wait as the dialog does until the order that naming
// it started shows the CA's terms, accept them, and wait until the
// certificate is valid.
func (w *relayWorld) portal(t *testing.T) {
	t.Helper()
	w.ui = w.addExposure(t, `{"kind":"ui-portal"}`)
	w.relayed(t, w.ui)
	w.expect(t, "setCertificateName", http.MethodPut, "/api/v1/certificates/name", `{"name":"`+relayName+`"}`, http.StatusOK)
	w.expect(t, "setAddress", http.MethodPut, "/api/v1/identity/address", `{"address":"https://`+relayName+`"}`, http.StatusOK)
	worldtest.Until(t, "relay-fra listens for the UI and portal and its lookup names only it", func() (bool, error) {
		v := w.relaySetup(t)
		return v.DNS != nil && v.DNS.Verdict == "only" && slices.ContainsFunc(v.Listeners, func(l struct {
			Forward string `json:"forward"`
			Bound   bool   `json:"bound"`
		}) bool {
			return l.Forward == w.ui && l.Bound
		}), nil
	})
	w.awaitStage(t, "pending-terms")
	w.acceptTerms(t)
	w.awaitStage(t, "valid")
}

func (w *relayWorld) awaitStage(t *testing.T, stage string) certificateView {
	t.Helper()
	var c certificateView
	defer func() {
		if t.Failed() {
			t.Logf("getCertificate last read %+v", c)
		}
	}()
	worldtest.Until(t, "the certificate is "+stage, func() (bool, error) {
		c = w.certificate(t)
		return c.Stage == stage, nil
	})
	return c
}

type renewalRun struct {
	ID      int     `json:"id"`
	EndedAt *string `json:"endedAt"`
	Result  string  `json:"result"`
	Units   []struct {
		Cause *string `json:"cause"`
	} `json:"units"`
}

// renew presses Run now on Certificate renewal, which a run already open
// refuses, and returns the run it started once it ends.
func (w *relayWorld) renew(t *testing.T) renewalRun {
	t.Helper()
	var started struct {
		RunID int `json:"runId"`
	}
	worldtest.Until(t, "Run now starts Certificate renewal, once no run of it is open", func() (bool, error) {
		r := w.admin(http.MethodPost, "/api/v1/tasks/certificate-renewal/runs", "")
		switch r.Status {
		case http.StatusConflict:
			return false, nil
		case http.StatusAccepted:
			return true, json.Unmarshal([]byte(r.Body), &started)
		}
		return false, fmt.Errorf("runTask = %d %s, want 202", r.Status, r.Body)
	})
	var run renewalRun
	worldtest.Until(t, "Certificate renewal's run ends", func() (bool, error) {
		var task struct {
			Task struct {
				LastRun *renewalRun `json:"lastRun"`
			} `json:"task"`
		}
		decode(t, "getTask", w.admin(http.MethodGet, "/api/v1/tasks/certificate-renewal", ""), &task)
		if l := task.Task.LastRun; l != nil && l.ID == started.RunID && l.EndedAt != nil {
			run = *l
			return true, nil
		}
		return false, nil
	})
	return run
}

// portalURL is path on the UI and portal through the relay.
func portalURL(path string) string { return "https://" + relayName + path }

// send is one request p makes on a new connection, with its reply, the
// certificate the relay's TLS served and the cookies it set.
func send(t *testing.T, p *worldtest.PlayerClient, method, url, body, session string) (worldtest.Reply, *x509.Certificate, []*http.Cookie) {
	t.Helper()
	p.HTTP.CloseIdleConnections()
	req, err := http.NewRequestWithContext(worldtest.Context(t), method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if session != "" {
		req.Header.Set("Cookie", "slipstream_session="+session)
	}
	res, err := p.HTTP.Do(req)
	if err != nil {
		t.Fatalf("%s %s as %s: %v", method, url, p.Name, err)
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var leaf *x509.Certificate
	if res.TLS != nil {
		leaf = res.TLS.PeerCertificates[0]
	}
	return worldtest.Reply{Status: res.StatusCode, Body: string(data)}, leaf, res.Cookies()
}

// servedLeaf is the certificate p sees on a new connection to the UI and
// portal, which p's Pebble-only trust verified.
func servedLeaf(t *testing.T, p *worldtest.PlayerClient) *x509.Certificate {
	t.Helper()
	_, leaf, _ := send(t, p, http.MethodGet, portalURL("/api/v1/session"), "", "")
	return leaf
}

// player is the named player trusting Pebble, with its scripted address.
func (w *relayWorld) player(t *testing.T, name string) (p *worldtest.PlayerClient, address string) {
	t.Helper()
	i := slices.IndexFunc(w.s.Players, func(p scenario.Player) bool { return p.Name == name })
	p = worldtest.Player(t, w.run.Manifest(), name)
	p.TrustPebble(t)
	return p, w.s.Players[i].Address
}

// TestRelayCarriesThePortalPlexAndATransfer is S52 (Relay Node)'s
// remote-relay walked end to end: players reach the UI and portal over
// HTTPS with fake-acme's certificate and Plex through relay-fra, sign-in
// attempts are counted per player address, a Transfer between two NAT
// Workers takes the relay, and stopping relay-fra raises one Health item
// and Home's relay part. relay-fra never holds the certificate.
func TestRelayCarriesThePortalPlexAndATransfer(t *testing.T) {
	t.Parallel()
	w := launchRelay(t, "remote-relay")
	work := w.addOrchard(t)
	w.portal(t)

	phone, _ := w.player(t, "phone")
	cafe, cafeAt := w.player(t, "cafe")
	leaf := servedLeaf(t, phone)
	if !slices.Contains(leaf.DNSNames, relayName) {
		t.Fatalf("the relay served a certificate for %v, want %s", leaf.DNSNames, relayName)
	}
	w.signInsKeyOnThePlayer(t, phone, cafe, cafeAt)

	plexID := w.relayPlex(t, phone)
	w.relaySection(t, plexID)
	w.transferredThroughTheRelay(t, work)
	w.relayStopped(t)
	w.holdsNoCertificate(t, leaf)
}

// signInsKeyOnThePlayer has phone fail as many sign-ins as one address
// may, each as a stranger so no Account's own count plays, and checks the
// next is refused for the address while cafe signs in, its session row
// holding cafe's scripted address.
func (w *relayWorld) signInsKeyOnThePlayer(t *testing.T, phone, cafe *worldtest.PlayerClient, cafeAt string) {
	t.Helper()
	const failures = 10
	w.expect(t, "updateIdentitySettings", http.MethodPatch, "/api/v1/identity/settings", fmt.Sprintf(`{"addressFailures":%d}`, failures), http.StatusOK)
	for i := range failures + 1 {
		got, _, _ := send(t, phone, http.MethodPost, portalURL("/api/v1/session"), fmt.Sprintf(`{"email":"stranger%d@example.test","pin":"1357"}`, i), "")
		want := http.StatusUnauthorized
		if i == failures {
			want = http.StatusTooManyRequests
		}
		if got.Status != want {
			t.Fatalf("phone's sign-in %d = %d %s, want %d", i+1, got.Status, got.Body, want)
		}
	}
	m := w.run.Manifest()
	got, _, cookies := send(t, cafe, http.MethodPost, portalURL("/api/v1/session"), fmt.Sprintf(`{"email":%q,"pin":%q}`, m.Admin.Email, m.Admin.PIN), "")
	i := slices.IndexFunc(cookies, func(c *http.Cookie) bool { return c.Name == "slipstream_session" })
	if got.Status != http.StatusOK || i < 0 {
		t.Fatalf("cafe's sign-in after phone's refusals = %d %s, want 200 with a session", got.Status, got.Body)
	}
	var sessions struct {
		Sessions []struct {
			Address string `json:"address"`
			Current bool   `json:"current"`
		} `json:"sessions"`
	}
	listed, _, _ := send(t, cafe, http.MethodGet, portalURL("/api/v1/sessions"), "", cookies[i].Value)
	decode(t, "listSessions", listed, &sessions)
	if j := slices.IndexFunc(sessions.Sessions, func(s struct {
		Address string `json:"address"`
		Current bool   `json:"current"`
	}) bool {
		return s.Current
	}); j < 0 || sessions.Sessions[j].Address != cafeAt {
		t.Fatalf("listSessions = %s, want the current session from %s", listed.Body, cafeAt)
	}
}

// relayPlex wants Plex through relay-fra and follows Plex's write gate:
// unmeasured, the relay's URL is the Admin's to add, no PUT reaches Plex
// and the Admin's own edit lists it; measured, SlipStream's PUT lists it.
// Either way phone then reaches fake-plex through relay-fra.
func (w *relayWorld) relayPlex(t *testing.T, phone *worldtest.PlayerClient) string {
	t.Helper()
	var servers struct {
		Servers []idOnly `json:"servers"`
	}
	decode(t, "listMediaServers", w.admin(http.MethodGet, "/api/v1/media-servers", ""), &servers)
	id := w.addExposure(t, fmt.Sprintf(`{"kind":"media-server","serverId":%q,"public":"http://plex.relay.localhost:32400"}`, servers.Servers[0].ID))
	w.relayed(t, id)
	url := "http://" + w.s.Network.Sites[slices.IndexFunc(w.s.Network.Sites, func(s scenario.Site) bool { return s.Name == "vps" })].Address + ":32400"
	plexRow := func() (bool, bool) {
		for _, p := range w.relaySetup(t).Plex {
			if p.Exposure == id && slices.Equal(p.URLs, []string{url}) {
				return p.Listed, p.Writes
			}
		}
		t.Fatalf("getRelaySetup lists no Plex row for %s with %s", id, url)
		return false, false
	}
	measured := mediaserverlink.PlexPrefsWriteMeasured()
	if _, writes := plexRow(); writes != measured {
		t.Fatalf("getRelaySetup's Plex row writes %t, want %t", writes, measured)
	}
	var synced struct {
		Wrote  bool     `json:"wrote"`
		Manual []string `json:"manual"`
	}
	decode(t, "syncPlexURLs", w.admin(http.MethodPost, "/api/v1/remote-access/exposures/"+id+"/plex-urls", ""), &synced)
	puts, err := events.Select(w.run.Manifest().RunDir, events.Query{Kind: plex.Prefs.Kind})
	if err != nil {
		t.Fatal(err)
	}
	if measured {
		if !synced.Wrote || len(synced.Manual) != 0 || len(puts) != 1 || !strings.Contains(string(puts[0].Data), url) {
			t.Fatalf("syncPlexURLs measured = %+v and plex-prefs holds %d PUTs, want one PUT listing %s", synced, len(puts), url)
		}
	} else {
		if synced.Wrote || !slices.Equal(synced.Manual, []string{url}) || len(puts) != 0 {
			t.Fatalf("syncPlexURLs unmeasured = %+v and plex-prefs holds %d PUTs, want %s to add by hand and no PUT", synced, len(puts), url)
		}
		w.cue(t, plex.SetPrefs.Name, `{"customConnections":"`+url+`"}`)
	}
	worldtest.Until(t, "plex.tv lists relay-fra's URL", func() (bool, error) {
		listed, _ := plexRow()
		return listed, nil
	})
	var identity struct {
		MediaContainer struct {
			MachineIdentifier string `json:"machineIdentifier"`
		} `json:"MediaContainer"`
	}
	got, _, _ := send(t, phone, http.MethodGet, url+"/identity", "", "")
	if decode(t, "Plex's identity through relay-fra", got, &identity).MediaContainer.MachineIdentifier == "" {
		t.Fatalf("Plex through relay-fra answered %s, want its identity", got.Body)
	}
	return id
}

func (w *relayWorld) cue(t *testing.T, name, args string) {
	t.Helper()
	if _, err := w.run.Cue(worldtest.Context(t), name, json.RawMessage(args)); err != nil {
		t.Fatalf("cue %s %s: %v", name, args, err)
	}
}

type relaySection struct {
	Forwards []struct {
		Exposure   string `json:"exposure"`
		Transport  string `json:"transport"`
		PublicPort int    `json:"publicPort"`
		Target     string `json:"target"`
	} `json:"forwards"`
	Month struct {
		In  int64 `json:"in"`
		Out int64 `json:"out"`
	} `json:"month"`
	Listeners []struct {
		Transport  string `json:"transport"`
		PublicPort int    `json:"publicPort"`
		Family     string `json:"family"`
		Bound      bool   `json:"bound"`
	} `json:"listeners"`
	Move *struct {
		From      string   `json:"from"`
		To        string   `json:"to"`
		WaitingOn []string `json:"waitingOn"`
	} `json:"move"`
}

func (w *relayWorld) section(t *testing.T, node string) relaySection {
	t.Helper()
	return *decode(t, "getNodeRelay", w.admin(http.MethodGet, "/api/v1/nodes/"+node+"/relay", ""), &relaySection{})
}

// relaySection reads relay-fra's Relay section: both routes forward to
// atlas, each public port listens on IPv4, and the players' bytes count
// toward this month. A Node that doesn't relay and an unknown id are
// refused.
func (w *relayWorld) relaySection(t *testing.T, plexID string) {
	t.Helper()
	want := []string{
		fmt.Sprintf("%s tcp 443 %s", w.ui, w.atlas),
		fmt.Sprintf("%s tcp 32400 %s", plexID, w.atlas),
	}
	var s relaySection
	worldtest.Until(t, "relay-fra's Relay section counts the players' bytes", func() (bool, error) {
		s = w.section(t, w.fra)
		return s.Month.In > 0 && s.Month.Out > 0, nil
	})
	var forwards, listeners, v4 []string
	for _, f := range s.Forwards {
		forwards = append(forwards, fmt.Sprintf("%s %s %d %s", f.Exposure, f.Transport, f.PublicPort, f.Target))
	}
	unbound := false
	for _, l := range s.Listeners {
		listeners = append(listeners, fmt.Sprintf("%s %d %s %t", l.Transport, l.PublicPort, l.Family, l.Bound))
		unbound = unbound || !l.Bound
		if l.Family == "ipv4" {
			v4 = append(v4, fmt.Sprintf("%s %d", l.Transport, l.PublicPort))
		}
	}
	slices.Sort(forwards)
	slices.Sort(want)
	slices.Sort(v4)
	// relay-fra listens in IPv6 too where the host's kernel has it.
	if !slices.Equal(forwards, want) || unbound || !slices.Equal(v4, []string{"tcp 32400", "tcp 443"}) || s.Move != nil {
		t.Fatalf("getNodeRelay relay-fra forwards %q and listens %q with move %+v, want %q, every listener bound with tcp 443 and 32400 on IPv4, and no move", forwards, listeners, s.Move, want)
	}
	worldtest.Expect(t, "getNodeRelay atlas", w.admin(http.MethodGet, "/api/v1/nodes/"+w.atlas+"/relay", ""), problem(http.StatusNotFound, "not_relaying", "This Node isn't a Relay Node"))
	worldtest.Expect(t, "getNodeRelay of no Node", w.admin(http.MethodGet, "/api/v1/nodes/01a23764-0000-7000-8000-000000000000/relay", ""), problem(http.StatusNotFound, "node_not_found", "No Node has this id"))
}

// addOrchard adds the catalog movie monitored and searches it, so seedbox
// grabs it and its import copies the file to nas's root.
func (w *relayWorld) addOrchard(t *testing.T) string {
	t.Helper()
	first := decode(t, "addWork", w.admin(http.MethodPost, "/api/v1/works", `{"contentType":"movie","key":"9000001","preset":"all"}`), &added{})
	var tr tree
	if err := json.Unmarshal(first.Work, &tr); err != nil {
		t.Fatal(err)
	}
	w.expect(t, "searchWork", http.MethodPost, "/api/v1/works/"+tr.ID+"/search", "", http.StatusAccepted)
	return tr.ID
}

// transferredThroughTheRelay waits until the movie's file is in nas's
// root, which only a Transfer from seedbox could place there, and checks
// that the pair's last route was the relay.
func (w *relayWorld) transferredThroughTheRelay(t *testing.T, work string) {
	t.Helper()
	worldtest.Until(t, "the movie's file is imported to nas", func() (bool, error) {
		c := decode(t, "getWorkCells", w.admin(http.MethodGet, "/api/v1/works/"+work+"/cells", ""), &cellList{})
		return len(c.Cells) == 1 && c.Cells[0].File != nil, nil
	})
	seedbox, nas := w.a.Node("seedbox").NodeID, w.a.Node("nas").NodeID
	var speeds struct {
		Speeds []struct {
			Source      string `json:"sourceNodeId"`
			Destination string `json:"destinationNodeId"`
			Route       string `json:"route"`
		} `json:"speeds"`
	}
	decode(t, "listTransferSpeeds", w.admin(http.MethodGet, "/api/v1/transfers/speeds", ""), &speeds)
	if len(speeds.Speeds) != 1 || speeds.Speeds[0].Source != seedbox || speeds.Speeds[0].Destination != nas || speeds.Speeds[0].Route != "relay" {
		t.Fatalf("listTransferSpeeds = %+v, want seedbox to nas through the relay", speeds.Speeds)
	}
}

type homeRelay struct {
	Relay *struct {
		NodeID string   `json:"nodeId"`
		Routes []string `json:"routes"`
	} `json:"relay"`
}

func (w *relayWorld) home(t *testing.T) homeRelay {
	t.Helper()
	return *decode(t, "getHome", w.admin(http.MethodGet, "/api/v1/home?since="+time.Now().Add(-time.Hour).UTC().Format(time.RFC3339), ""), &homeRelay{})
}

// relayStopped stops relay-fra with the offline grace at its floor: past
// it the Nodes category holds one item for relay-fra, which offers to
// replace it, and Home names relay-fra and both routes through it.
func (w *relayWorld) relayStopped(t *testing.T) {
	t.Helper()
	if h := w.home(t); h.Relay != nil {
		t.Fatalf("getHome with relay-fra up has relay %+v, want none", h.Relay)
	}
	w.expect(t, "updateNodeSettings", http.MethodPatch, "/api/v1/nodes/settings", `{"offlineGrace":60}`, http.StatusOK)
	act(t, w.run, "relay-fra", world.StopNode)
	var items []healthItem
	worldtest.Until(t, "the Nodes category holds relay-fra's item", func() (bool, error) {
		items = w.healthItems(t, "nodes")
		return len(items) > 0, nil
	})
	if len(items) != 1 || items[0].Key != w.fra || items[0].Level != "fail" || items[0].Action == nil || items[0].Action.Href != "/nodes/"+w.fra+"/relay" {
		t.Fatalf("the Nodes category holds %+v, want one failing item for relay-fra linking to its Relay section", items)
	}
	h := w.home(t)
	if h.Relay == nil || h.Relay.NodeID != w.fra || !slices.Equal(h.Relay.Routes, []string{uiName, plexName}) {
		t.Fatalf("getHome with relay-fra past the grace has relay %+v, want relay-fra with %s and %s", h.Relay, uiName, plexName)
	}
}

func (w *relayWorld) healthItems(t *testing.T, category string) []healthItem {
	t.Helper()
	r := decode(t, "getSystemHealth", w.admin(http.MethodGet, "/api/v1/system/health", ""), &healthReport{})
	for _, c := range r.Categories {
		if c.ID == category {
			return c.Items
		}
	}
	t.Fatalf("the Health report has no category %s", category)
	return nil
}

// holdsNoCertificate checks that no file in the stopped relay-fra's data
// dir holds the certificate the relay served, in DER or PEM, while
// atlas's does. It skips each run dir, whose lock the running atlas holds,
// which Windows refuses to read.
func (w *relayWorld) holdsNoCertificate(t *testing.T, leaf *x509.Certificate) {
	t.Helper()
	encoded := []byte(base64.StdEncoding.EncodeToString(leaf.Raw[:48]))
	holds := func(node string) []string {
		var in []string
		dir := w.a.Node(node).DataDir
		if err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && path == filepath.Join(dir, "run") {
				return fs.SkipDir
			}
			if err != nil || !d.Type().IsRegular() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return fmt.Errorf("read %s's %s: %w", node, path, err)
			}
			if bytes.Contains(data, leaf.Raw) || bytes.Contains(data, encoded) {
				in = append(in, path)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		return in
	}
	if in := holds("relay-fra"); len(in) != 0 {
		t.Errorf("relay-fra holds the served certificate in %v, want it nowhere", in)
	}
	if len(holds("atlas")) == 0 {
		t.Error("atlas holds the served certificate in no file, want its local.db to")
	}
}

// TestRelayCertificateRenewsRecoversAndChangesSource is the certificate's
// life through relay-fra, each step read through phone's own connection:
// a renewal when fake-acme's ARI window starts, changed terms that wait for
// the Admin, a refused renewal that spends one order and raises the Health
// item, a certificate from the EAB CA as another ACME CA, and the Admin's
// own files, swapped in once replaced on disk and warned about near their
// end.
func TestRelayCertificateRenewsRecoversAndChangesSource(t *testing.T) {
	t.Parallel()
	w := launchRelay(t, "remote-relay")
	w.portal(t)
	phone, _ := w.player(t, "phone")

	first := servedLeaf(t, phone)
	w.renewalWindowStarts(t, first)
	if run := w.renew(t); run.Result != "succeeded" {
		t.Fatalf("Certificate renewal in the ARI window ended %+v, want succeeded", run)
	}
	renewed := w.awaitServed(t, phone, "the ARI renewal", first)

	w.cue(t, acme.ChangeTerms.Name, `{}`)
	w.renewalWindowStarts(t, renewed)
	w.renew(t)
	if c := w.awaitStage(t, "pending-terms"); c.Terms == nil || c.Terms.Accepted || !strings.HasSuffix(c.Terms.URL, "/terms/changed") {
		t.Fatalf("getCertificate after the terms changed = %+v, want the changed terms unaccepted", c)
	}
	w.acceptTerms(t)
	accepted := w.awaitServed(t, phone, "accepting the changed terms", renewed)

	w.refusedOnce(t, accepted)

	eabDirectory := w.front(t, acme.EAB.Name) + "/dir"
	w.expect(t, "setCertificateSource", http.MethodPut, "/api/v1/certificates/source", fmt.Sprintf(`{"source":"other-ca","directory":%q,"eabKeyId":%q,"eabKey":%q}`,
		eabDirectory, acme.EABKeyID, acme.EABHMAC), http.StatusOK)
	worldtest.Until(t, "the certificate waits for the EAB CA's terms", func() (bool, error) {
		c := w.certificate(t)
		return c.Terms != nil && c.Terms.Directory == eabDirectory && !c.Terms.Accepted, nil
	})
	w.acceptTerms(t)
	eab := w.awaitServed(t, phone, "the EAB CA's certificate", accepted)
	if eab.Issuer.CommonName == accepted.Issuer.CommonName {
		t.Fatalf("the EAB CA's certificate is issued by %s, want another CA than fake-acme's %s", eab.Issuer.CommonName, accepted.Issuer.CommonName)
	}

	w.ownFiles(t, phone, eab)
}

// front is the URL atlas reaches the fake named name at.
func (w *relayWorld) front(t *testing.T, name string) string {
	t.Helper()
	for _, f := range w.run.Manifest().Fronts {
		if f.Target == name && f.Node == "atlas" {
			return f.URL
		}
	}
	t.Fatalf("the run has no %s front for atlas", name)
	return ""
}

// renewalWindowStarts has fake-acme's ARI window for leaf start an hour ago.
func (w *relayWorld) renewalWindowStarts(t *testing.T, leaf *x509.Certificate) {
	t.Helper()
	id, err := legoapi.MakeARICertID(leaf)
	if err != nil {
		t.Fatal(err)
	}
	args, err := json.Marshal(acme.RenewalInfo{CertID: id, Start: time.Now().Add(-time.Hour), End: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	w.cue(t, acme.SetRenewalInfo.Name, string(args))
}

// awaitServed waits until phone is served a valid certificate other than
// was, after what.
func (w *relayWorld) awaitServed(t *testing.T, p *worldtest.PlayerClient, what string, was *x509.Certificate) *x509.Certificate {
	t.Helper()
	var (
		leaf *x509.Certificate
		c    certificateView
	)
	defer func() {
		if t.Failed() {
			t.Logf("getCertificate last read %+v", c)
		}
	}()
	worldtest.Until(t, "the relay serves a new certificate after "+what, func() (bool, error) {
		leaf, c = servedLeaf(t, p), w.certificate(t)
		return !leaf.Equal(was) && c.Stage == "valid", nil
	})
	return leaf
}

// refusedOnce has fake-acme's validation fail in a started ARI window: the
// run fails, the certificate's Health item names the failed renewal, a
// second Run now waits for the retry time, fake-acme took one order, and
// the relay still serves leaf.
func (w *relayWorld) refusedOnce(t *testing.T, leaf *x509.Certificate) {
	t.Helper()
	orders := fault.Rule{ID: "orders", Target: fault.Target(acme.Fake.Name), Origin: "atlas", Route: "new-order"}
	setFault(t, w.run, orders, "delay=1ms")
	w.cue(t, acme.FailChallenge.Name, `{}`)
	w.renewalWindowStarts(t, leaf)
	if run := w.renew(t); run.Result != "failed" {
		t.Fatalf("Certificate renewal with validation failing ended %+v, want failed", run)
	}
	if c := w.certificate(t); c.RetryAt == nil || c.Cause == nil {
		t.Fatalf("getCertificate after the refusal = %+v, want its cause and retry time", c)
	}
	worldtest.Until(t, "the certificate's Health item names the failed renewal", func() (bool, error) {
		return w.certificateItem(t) != nil, nil
	})
	if run := w.renew(t); run.Result != "skipped" {
		t.Fatalf("Run now before the retry time ended %+v, want skipped", run)
	}
	if fired := selected(t, w.run, events.Query{Kind: events.FaultFired, Match: map[string]string{"rule": orders.ID}}); len(fired) != 1 {
		t.Fatalf("fake-acme took %d orders over two runs, want 1", len(fired))
	}
	if _, err := w.run.ClearFault(worldtest.Context(t), orders.ID); err != nil {
		t.Fatal(err)
	}
	w.cue(t, acme.FailChallenge.Name, `{"off":true}`)
}

// certificateItem is the certificate's Health item, nil without one.
func (w *relayWorld) certificateItem(t *testing.T) *healthItem {
	t.Helper()
	r := decode(t, "getSystemHealth", w.admin(http.MethodGet, "/api/v1/system/health", ""), &healthReport{})
	for _, c := range r.Categories {
		for _, it := range c.Items {
			if it.Key == "certificate" {
				return &it
			}
		}
	}
	return nil
}

// ownFiles saves the Admin's own certificate files, signed by a CA phone
// trusts, then replaces them on disk with a certificate that ends in 5
// days: Run now swaps it in and the Health item warns of its end.
func (w *relayWorld) ownFiles(t *testing.T, phone *worldtest.PlayerClient, was *x509.Certificate) {
	t.Helper()
	ca := newTestCA(t)
	phone.Roots.AddCert(ca.cert)
	dir := t.TempDir()
	certFile, keyFile := filepath.Join(dir, "slip.pem"), filepath.Join(dir, "slip.key")
	ca.issue(t, certFile, keyFile, 60*24*time.Hour)
	body, err := json.Marshal(map[string]string{"certFile": certFile, "keyFile": keyFile})
	if err != nil {
		t.Fatal(err)
	}
	w.expect(t, "setCertificateFiles", http.MethodPut, "/api/v1/certificates/files", string(body), http.StatusOK)
	own := w.awaitServed(t, phone, "saving the files", was)
	if w.certificateItem(t) != nil {
		t.Fatalf("with 60 days left the certificate has Health item %+v, want none", w.certificateItem(t))
	}
	ca.issue(t, certFile, keyFile, 5*24*time.Hour)
	if run := w.renew(t); run.Result != "succeeded" {
		t.Fatalf("Certificate renewal after the files changed ended %+v, want succeeded", run)
	}
	replaced := w.awaitServed(t, phone, "replacing the files", own)
	if got := replaced.NotAfter.Sub(own.NotAfter); got > -50*24*time.Hour {
		t.Fatalf("the replaced certificate ends %s, want the 5-day one", replaced.NotAfter)
	}
	worldtest.Until(t, "the certificate's Health item warns of its end", func() (bool, error) {
		it := w.certificateItem(t)
		return it != nil && it.Level == "warn", nil
	})
}

type testCA struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

func newTestCA(t *testing.T) testCA {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "The Admin's own CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(365 * 24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return testCA{cert, key}
}

// issue writes a certificate for relayName ending after life, and its key.
func (ca testCA) issue(t *testing.T, certFile, keyFile string, life time.Duration) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: relayName}, DNSNames: []string{relayName},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(life),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, ca.cert, key.Public(), ca.key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestRelayMoveKeepsAHeldPlayerUntilPlexListsTheNewRelay drags Relaying
// from relay-fra onto relay-ams in remote-relay-move while phone holds a
// connection to Plex through relay-fra. Both relays forward and the held
// connection keeps working until plex.tv lists relay-ams's URL; then the
// move ends, relay-fra drains and the held connection closes. Its DNS
// names never move, so the relayed route is Plex's alone.
func TestRelayMoveKeepsAHeldPlayerUntilPlexListsTheNewRelay(t *testing.T) {
	t.Parallel()
	s, err := scenario.Load("remote-relay-move")
	if err != nil {
		t.Fatal(err)
	}
	ipv4Only(&s)
	s.Timings.Relaying.DNSRecheck, s.Timings.Relaying.PlexRecheck, s.Timings.Relaying.Drain = 5*time.Second, 5*time.Second, 5*time.Second
	w := &relayWorld{s: s, run: worldtest.LaunchScenario(t, s)}
	w.a = api(t, w.run)
	w.atlas, w.fra = w.a.Node("atlas").NodeID, w.a.Node("relay-fra").NodeID
	ams := w.a.Node("relay-ams").NodeID
	fraURL, amsURL := "http://"+w.siteAddress("vps")+":32400", "http://"+w.siteAddress("vps-ams")+":32400"
	measured := mediaserverlink.PlexPrefsWriteMeasured()

	var servers struct {
		Servers []idOnly `json:"servers"`
	}
	decode(t, "listMediaServers", w.admin(http.MethodGet, "/api/v1/media-servers", ""), &servers)
	plexID := w.addExposure(t, fmt.Sprintf(`{"kind":"media-server","serverId":%q,"public":%q}`, servers.Servers[0].ID, fraURL))
	w.relayed(t, plexID)
	w.listPlexURLs(t, plexID, measured, fraURL)

	phone, _ := w.player(t, "phone")
	held, err := phone.DialContext(worldtest.Context(t), "tcp", strings.TrimPrefix(fraURL, "http://"))
	if err != nil {
		t.Fatalf("phone's connection to Plex through relay-fra: %v", err)
	}
	t.Cleanup(func() { _ = held.Close() })
	heldReader := bufio.NewReader(held)
	heldIdentity(t, held, heldReader, "before the move")

	var board struct {
		Basis string `json:"basis"`
	}
	decode(t, "getRoleBoard", w.admin(http.MethodGet, "/api/v1/nodes/roles", ""), &board)
	w.expect(t, "setRoles", http.MethodPut, "/api/v1/nodes/roles", fmt.Sprintf(`{"basis":%q,"set":[{"nodeId":%q,"roles":[]},{"nodeId":%q,"roles":["relaying"]}]}`, board.Basis, w.fra, ams), http.StatusOK)

	worldtest.Until(t, "relay-ams's Relay section shows the move waiting on plex.tv", func() (bool, error) {
		m := w.section(t, ams).Move
		return m != nil && m.From == w.fra && m.To == ams && slices.Equal(m.WaitingOn, []string{"plex"}), nil
	})
	heldIdentity(t, held, heldReader, "after the move's commit")
	got, _, _ := send(t, phone, http.MethodGet, amsURL+"/identity", "", "")
	if got.Status != http.StatusOK {
		t.Fatalf("Plex through relay-ams during the move = %d %s, want 200", got.Status, got.Body)
	}

	w.listPlexURLs(t, plexID, measured, fraURL, amsURL)
	worldtest.Until(t, "the move ends and relay-fra no longer relays", func() (bool, error) {
		return w.admin(http.MethodGet, "/api/v1/nodes/"+w.fra+"/relay", "").Status == http.StatusNotFound && w.section(t, ams).Move == nil, nil
	})
	worldtest.Until(t, "relay-fra's drain closes the held connection", func() (bool, error) {
		_ = held.SetReadDeadline(time.Now().Add(time.Second))
		_, err := heldReader.ReadByte()
		return errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) || errors.Is(err, syscall.ECONNRESET), nil
	})
	if measured {
		puts := selected(t, w.run, events.Query{Kind: plex.Prefs.Kind})
		if last := string(puts[len(puts)-1].Data); strings.Contains(last, fraURL) || !strings.Contains(last, amsURL) {
			t.Fatalf("Plex's last prefs write after the move is %s, want %s without %s", last, amsURL, fraURL)
		}
	}
}

func (w *relayWorld) siteAddress(site string) string {
	return w.s.Network.Sites[slices.IndexFunc(w.s.Network.Sites, func(s scenario.Site) bool { return s.Name == site })].Address
}

// listPlexURLs has plex.tv list urls for the Plex Exposure id: SlipStream
// writes them when Plex's write is measured, else the Admin adds them by
// hand. It waits until the Relay setup reads the URLs it wants, the
// holder's, listed among them.
func (w *relayWorld) listPlexURLs(t *testing.T, id string, measured bool, urls ...string) {
	t.Helper()
	if measured {
		decode(t, "syncPlexURLs", w.admin(http.MethodPost, "/api/v1/remote-access/exposures/"+id+"/plex-urls", ""), &struct{}{})
	} else {
		w.cue(t, plex.SetPrefs.Name, `{"customConnections":"`+strings.Join(urls, ",")+`"}`)
	}
	var last relaySetupView
	defer func() {
		if t.Failed() {
			t.Logf("getRelaySetup last listed Plex rows %+v", last.Plex)
		}
	}()
	worldtest.Until(t, fmt.Sprintf("plex.tv lists %v", urls), func() (bool, error) {
		last = w.relaySetup(t)
		for _, p := range last.Plex {
			if p.Exposure == id {
				return p.Listed && len(p.URLs) > 0 && !slices.ContainsFunc(p.URLs, func(u string) bool { return !slices.Contains(urls, u) }), nil
			}
		}
		return false, nil
	})
}

// heldIdentity requests Plex's identity on the held connection c and reads
// the answer.
func heldIdentity(t *testing.T, c net.Conn, r *bufio.Reader, when string) {
	t.Helper()
	if _, err := io.WriteString(c, "GET /identity HTTP/1.1\r\nHost: plex\r\nAccept: application/json\r\n\r\n"); err != nil {
		t.Fatalf("the held connection %s: %v", when, err)
	}
	_ = c.SetReadDeadline(time.Now().Add(30 * time.Second))
	res, err := http.ReadResponse(r, nil)
	if err != nil {
		t.Fatalf("the held connection %s: %v", when, err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("Plex's identity on the held connection %s = %d, want 200", when, res.StatusCode)
	}
}
