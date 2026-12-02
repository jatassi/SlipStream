package sim_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/nodeapi"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/relaying"
)

// forwarded is the named TCP port the relay worlds forward to atlas,
// which delivers it to an echo server at 127.0.0.1 on the same port.
const forwarded = 2222

// relayWorld launches remote-relay-move, where relay-fra holds Relaying
// and relay-ams holds nothing, and relays the UI and portal under
// slipstream.relay.localhost and a named TCP port to atlas, which echoes
// what reaches it. The sim has no resolver, so no lookup names the new
// relay and a move waits until the Admin stops the old one.
func relayWorld(t *testing.T) *sim.World {
	t.Helper()
	s, err := scenario.Load("remote-relay-move")
	if err != nil {
		t.Fatal(err)
	}
	w := sim.Launch(t, s, sim.Edit(func(_ string, e *node.Env) {
		e.Network.Lookup = func(context.Context, string) ([]netip.Addr, error) { return nil, errors.New("no resolver") }
	}))
	l, err := w.Listen(netip.AddrPortFrom(netip.MustParseAddr("127.0.0.1"), forwarded))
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
			go func() {
				_, _ = io.Copy(c, c)
				_ = c.Close()
			}()
		}
	}()
	a := w.API()
	body := `{"kind":"named-port","transport":"tcp","publicPort":` + strconv.Itoa(forwarded) + `,"target":"` + rowOf(t, a, "atlas").ID + `"}`
	if r := a.Admin("atlas", http.MethodPost, "/api/v1/remote-access/exposures", body); r.Status != http.StatusCreated {
		t.Fatalf("addExposure of TCP port %d = %d %s, want 201", forwarded, r.Status, r.Body)
	}
	r := a.Admin("atlas", http.MethodPost, "/api/v1/remote-access/exposures", `{"kind":"ui-portal"}`)
	var ui struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(r.Body), &ui); r.Status != http.StatusCreated || err != nil {
		t.Fatalf("addExposure of the UI and portal = %d %s, want 201", r.Status, r.Body)
	}
	if r := a.Admin("atlas", http.MethodPatch, "/api/v1/remote-access/exposures/"+ui.ID, `{"relayed":true}`); r.Status != http.StatusOK {
		t.Fatalf("editExposure relaying the UI and portal = %d %s, want 200", r.Status, r.Body)
	}
	if r := a.Admin("atlas", http.MethodPut, "/api/v1/certificates/name", `{"name":"slipstream.relay.localhost"}`); r.Status != http.StatusOK {
		t.Fatalf("setCertificateName = %d %s, want 200", r.Status, r.Body)
	}
	return w
}

func rowOf(t *testing.T, a *worldtest.API, name string) worldtest.Row {
	t.Helper()
	for _, r := range a.Nodes("atlas") {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("listNodes on atlas has no row %s", name)
	return worldtest.Row{}
}

// through opens a connection to the named port on the relay named relay,
// as a player outside does, once the relay forwards it.
func through(t *testing.T, w *sim.World, relay string) net.Conn {
	t.Helper()
	var c net.Conn
	simtest.Eventually(t, relay+" forwards the named port to atlas", func() bool {
		var err error
		c, err = dialRelay(t, w, relay)
		if err == nil && echoes(c) == nil {
			return true
		}
		if c != nil {
			_ = c.Close()
		}
		return false
	})
	return c
}

// dialRelay connects to the named port on the relay named relay from
// 127.0.0.1, the world's own host, through its client's dialer.
func dialRelay(t *testing.T, w *sim.World, relay string) (net.Conn, error) {
	t.Helper()
	tr, ok := w.Client().Transport.(*http.Transport)
	if !ok {
		t.Fatalf("the world's client dials through %T, want *http.Transport", w.Client().Transport)
	}
	at := netip.AddrPortFrom(w.Node(relay).Ready().Listeners.Link.Addr(), forwarded)
	c, err := tr.DialContext(t.Context(), "tcp", at.String())
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", relay, err)
	}
	return c, nil
}

// echoes writes a line on c and reads it back from atlas's echo server.
func echoes(c net.Conn) error {
	const line = "ping\n"
	if _, err := io.WriteString(c, line); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	got := make([]byte, len(line))
	if _, err := io.ReadFull(c, got); err != nil {
		return fmt.Errorf("read: %w", err)
	}
	if string(got) != line {
		return errors.New("the echo came back as " + string(got))
	}
	return nil
}

// TestRelayMoveDrainsTheOldRelay drags Relaying from relay-fra onto
// relay-ams with a player's connection held open through relay-fra. From
// the commit on, both relays forward and relay-fra stands Draining; a
// restart of relay-fra mid-move rebinds its listeners. "Stop the old
// relay" ends the move: relay-fra refuses new connections at once, keeps
// the held one through the drain, and closes it when the drain ends.
func TestRelayMoveDrainsTheOldRelay(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := relayWorld(t)
		a := w.API()
		fra, ams := rowOf(t, a, "relay-fra").ID, rowOf(t, a, "relay-ams").ID
		_ = through(t, w, "relay-fra").Close()

		reply := a.Assign("atlas", nodeapi.Assignment{NodeID: fra, Roles: []string{}}, nodeapi.Assignment{NodeID: ams, Roles: []string{"relaying"}})
		if reply.Status != http.StatusOK {
			t.Fatalf("setRoles moving Relaying onto relay-ams = %d %s, want 200", reply.Status, reply.Body)
		}
		synctest.Wait()
		if st := stateOf(rowOf(t, a, "relay-fra"), "relaying"); st != "draining" {
			t.Fatalf("after the move's commit relay-fra stands %s in Relaying, want draining", st)
		}
		_ = through(t, w, "relay-ams").Close()

		w.Node("relay-fra").Stop()
		w.Node("relay-fra").Start()
		held := through(t, w, "relay-fra")
		defer func() { _ = held.Close() }()

		r := a.Admin("atlas", http.MethodPost, "/api/v1/nodes/"+fra+"/write-offs", `{"roles":["relaying"]}`)
		if r.Status != http.StatusOK {
			t.Fatalf("writeOff of relay-fra's Relaying = %d %s, want 200", r.Status, r.Body)
		}
		synctest.Wait()
		if st := stateOf(rowOf(t, a, "relay-fra"), "relaying"); st != "none" {
			t.Fatalf("after Stop the old relay relay-fra stands %s in Relaying, want none", st)
		}
		if c, err := dialRelay(t, w, "relay-fra"); err == nil {
			_ = c.Close()
			t.Fatal("relay-fra accepted a new connection while it drains")
		}
		if err := echoes(held); err != nil {
			t.Fatalf("the connection held through relay-fra ended as its drain began: %v", err)
		}

		time.Sleep(relaying.DefaultTimings().Drain)
		synctest.Wait()
		_ = held.SetReadDeadline(time.Now().Add(time.Second))
		if _, err := held.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
			t.Fatalf("after the drain a read of the held connection = %v, want EOF", err)
		}
		_ = through(t, w, "relay-ams").Close()
	})
}
