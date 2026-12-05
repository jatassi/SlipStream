package gateway

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

// A multicast search keeps the router's IGD answer: an answer from another
// device, such as a Hue bridge naming an IGD type, and the router's answer
// for another type are passed over.
func TestSearchKeepsOnlyTheRoutersIGDAnswer(t *testing.T) {
	router, hue := netip.MustParseAddr("192.168.1.1"), netip.MustParseAddr("192.168.1.30")
	hueAnswer := datagram{hue, answer(igdDevice, "http://192.168.1.30/description.xml")}
	basic := datagram{router, answer("urn:schemas-upnp-org:device:Basic:1", "http://192.168.1.1/basic.xml")}
	igd := datagram{router, answer(igdDevice, "http://192.168.1.1:5000/rootDesc.xml")}
	for _, c := range []struct {
		name    string
		answers []datagram
		want    string
	}{
		{"a Hue bridge and the router's other device answer first", []datagram{hueAnswer, basic, igd}, "http://192.168.1.1:5000/rootDesc.xml"},
		{"only a Hue bridge answers", []datagram{hueAnswer}, ""},
		{"the router answers for another type only", []datagram{basic}, ""},
	} {
		cl := &Client{Net: answering(c.answers), Timings: Timings{Exchange: time.Second, SSDPWait: time.Second}}
		got, err := cl.search(t.Context(), Discovered(router, netip.MustParseAddr("192.168.1.20")), netip.Addr{}, []string{igdDevice}, igdTypes)
		if err != nil {
			t.Fatal(err)
		}
		var s string
		if got != nil {
			s = got.String()
		}
		if s != c.want {
			t.Errorf("%s: the search keeps %q, want %q", c.name, s, c.want)
		}
	}
}

func answer(st, location string) []byte {
	return []byte("HTTP/1.1 200 OK\r\nCACHE-CONTROL: max-age=100\r\nST: " + st + "\r\nUSN: uuid:test::" + st + "\r\nLOCATION: " + location + "\r\n\r\n")
}

type datagram struct {
	from netip.Addr
	p    []byte
}

// answering is a LAN whose multicast search gets answers, in order, and
// then nothing.
type answering []datagram

func (answering) DialUDP(context.Context, netip.AddrPort) (net.Conn, error) {
	return nil, errors.ErrUnsupported
}

func (answering) DialUDPFrom(context.Context, netip.Addr, netip.AddrPort) (net.Conn, error) {
	return nil, errors.ErrUnsupported
}

func (a answering) ListenUDP(context.Context, netip.AddrPort) (net.PacketConn, error) {
	return &answers{left: a}, nil
}

func (answering) DialTCPFrom(context.Context, netip.Addr, netip.AddrPort) (net.Conn, error) {
	return nil, errors.ErrUnsupported
}

type answers struct {
	net.PacketConn
	left []datagram
}

func (a *answers) ReadFrom(p []byte) (int, net.Addr, error) {
	if len(a.left) == 0 {
		return 0, nil, os.ErrDeadlineExceeded
	}
	d := a.left[0]
	a.left = a.left[1:]
	return copy(p, d.p), net.UDPAddrFromAddrPort(netip.AddrPortFrom(d.from, 1900)), nil
}

func (*answers) WriteTo(p []byte, _ net.Addr) (int, error) { return len(p), nil }

func (*answers) SetReadDeadline(time.Time) error { return nil }

func (*answers) Close() error { return nil }
