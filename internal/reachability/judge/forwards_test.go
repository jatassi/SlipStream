package judge_test

import (
	"net/url"
	"reflect"
	"testing"

	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	jt "github.com/jatassi/slipstream/internal/reachability/judge/judgetest"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

func exposureID(b byte) judge.ExposureID {
	u, err := storage.UUIDFromBytes([]byte{0x01, 0x9a, 0, 0, 0, 0, 0x70, 0, 0x80, 0, 0, 0, 0, 0, 0xee, b})
	if err != nil {
		panic(err)
	}
	return judge.ExposureID{UUID: u}
}

var (
	uiID, plexID, gameID, voiceID = exposureID(1), exposureID(2), exposureID(3), exposureID(4)
	plexServer                    = link.ServerID{UUID: exposureID(9).UUID}
	relay                         = jt.Den
)

func ui(relayed bool) judge.Exposure {
	return judge.Exposure{ID: uiID, Kind: judge.UIPortal, Public: mustURL("https://slipstream.example.com"), Relayed: relayed}
}

func plex(relayed bool) judge.Exposure {
	return judge.Exposure{ID: plexID, Kind: judge.MediaServer, Server: plexServer, Public: mustURL("http://198.51.100.8:32400"), Relayed: relayed}
}

func named(id judge.ExposureID, tr judge.Transport, public uint16) judge.Exposure {
	return judge.Exposure{ID: id, Kind: judge.NamedPort, Relayed: true,
		Port: &judge.PortSpec{Transport: tr, Public: public, Target: jt.Seedbox, Local: "127.0.0.1:2456"}}
}

func mustURL(s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}

func TestForwards(t *testing.T) {
	servers := map[link.ServerID]judge.ServerAddr{plexServer: {Reaching: jt.Atlas, Local: "192.168.1.30:32400"}}
	uiFwd := judge.Forward{Exposure: uiID, Transport: judge.TCP, Public: 443, SNI: "slipstream.example.com", Target: jt.Atlas}
	plexFwd := judge.Forward{Exposure: plexID, Transport: judge.TCP, Public: 32400, Target: jt.Atlas, Local: "192.168.1.30:32400"}
	gameFwd := judge.Forward{Exposure: gameID, Transport: judge.UDP, Public: 2456, Target: jt.Seedbox, Local: "127.0.0.1:2456"}
	for _, c := range []struct {
		name      string
		exposures []judge.Exposure
		cert      string
		holder    role.NodeID
		want      []judge.Forward
	}{
		{"no Node has Relaying", []judge.Exposure{ui(true), plex(true)}, "slipstream.example.com", role.NodeID{}, nil},
		{"the UI and portal on 443 by its certificate's name", []judge.Exposure{ui(true)}, "slipstream.example.com", relay, []judge.Forward{uiFwd}},
		{"the UI and portal waits for a certificate name", []judge.Exposure{ui(true)}, "", relay, nil},
		{"a Media Server on its public port to its reaching Node", []judge.Exposure{plex(true)}, "", relay, []judge.Forward{plexFwd}},
		{"an Exposure with the flag off", []judge.Exposure{ui(false), plex(false)}, "slipstream.example.com", relay, nil},
		{"a named port as the Admin set it", []judge.Exposure{named(gameID, judge.UDP, 2456)}, "", relay, []judge.Forward{gameFwd}},
		{"sorted by transport, then port", []judge.Exposure{named(gameID, judge.UDP, 2456), plex(true), ui(true)}, "slipstream.example.com", relay,
			[]judge.Forward{uiFwd, plexFwd, gameFwd}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := judge.Forwards(judge.ForwardInputs{Exposures: c.exposures, CertName: c.cert, Servers: servers, Holder: c.holder, Controller: jt.Atlas})
			if !reflect.DeepEqual(got.Forwards, c.want) || got.Holder != c.holder {
				t.Errorf("Forwards = %+v; want %+v held by %v", got, c.want, c.holder)
			}
			for _, f := range c.want {
				if found, ok := got.Find(f.Exposure); !ok || found != f {
					t.Errorf("Find(%v) = %+v, %v", f.Exposure, found, ok)
				}
			}
		})
	}
}

func TestCollides(t *testing.T) {
	ports := judge.RelayPorts{Link: 8485, Web: 8484}
	table := judge.Forwards(judge.ForwardInputs{
		Exposures: []judge.Exposure{ui(true), named(gameID, judge.UDP, 2456)},
		CertName:  "slipstream.example.com", Holder: relay, Controller: jt.Atlas,
	})
	fwd := func(id judge.ExposureID, tr judge.Transport, public uint16) judge.Forward {
		return judge.Forward{Exposure: id, Transport: tr, Public: public}
	}
	for _, c := range []struct {
		name string
		f    judge.Forward
		want *judge.Collision
	}{
		{"a free port", fwd(voiceID, judge.TCP, 2456), nil},
		{"another Exposure's port and transport", fwd(voiceID, judge.UDP, 2456), &judge.Collision{With: gameID, Kind: judge.CollidesForward, Port: 2456}},
		{"its own forward, edited", fwd(gameID, judge.UDP, 2456), nil},
		{"443 over TCP", fwd(voiceID, judge.TCP, 443), &judge.Collision{Kind: judge.CollidesHTTPS, Port: 443}},
		{"443 over UDP", fwd(voiceID, judge.UDP, 443), nil},
		{"the UI and portal's own 443", table.Forwards[0], nil},
		{"the relay's link port", fwd(voiceID, judge.TCP, 8485), &judge.Collision{Kind: judge.CollidesLinkPort, Port: 8485}},
		{"the relay's web port", fwd(voiceID, judge.TCP, 8484), &judge.Collision{Kind: judge.CollidesWebPort, Port: 8484}},
		{"the link port over UDP", fwd(voiceID, judge.UDP, 8485), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, ok := judge.Collides(table, c.f, ports)
			if ok != (c.want != nil) || ok && got != *c.want {
				t.Errorf("Collides = %+v, %v; want %+v", got, ok, c.want)
			}
		})
	}
}
