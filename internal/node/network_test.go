package node

import (
	"context"
	"net"
	"net/netip"
	"testing"
)

// A socket dialed from an address leaves from it, and one the host
// doesn't hold can't be dialed from.
func TestDialingFromAnAddressLeavesFromIt(t *testing.T) {
	loopback := netip.MustParseAddr("127.0.0.1")
	for _, c := range []struct {
		name  string
		from  netip.Addr
		dial  func(ctx context.Context, from netip.Addr, to netip.AddrPort) (net.Conn, error)
		serve func(t *testing.T) (netip.AddrPort, <-chan netip.Addr)
	}{
		{"UDP", loopback, osPackets{}.DialUDPFrom, udpSource},
		{"TCP", loopback, osPackets{}.DialTCPFrom, tcpSource},
		{"UDP from an address the host lacks", netip.MustParseAddr("192.0.2.1"), osPackets{}.DialUDPFrom, udpSource},
		{"TCP from an address the host lacks", netip.MustParseAddr("192.0.2.1"), osPackets{}.DialTCPFrom, tcpSource},
	} {
		t.Run(c.name, func(t *testing.T) {
			at, source := c.serve(t)
			conn, err := c.dial(t.Context(), c.from, at)
			if c.from != loopback {
				if err == nil {
					_ = conn.Close()
					t.Fatalf("dialed from %s, which the host doesn't hold", c.from)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()
			if _, err := conn.Write([]byte("hi")); err != nil {
				t.Fatal(err)
			}
			if got := <-source; got != c.from {
				t.Errorf("the listener saw %s, want %s", got, c.from)
			}
		})
	}
}

// udpSource is a UDP socket on loopback and the source of the first
// datagram it reads.
func udpSource(t *testing.T) (at netip.AddrPort, source <-chan netip.Addr) {
	t.Helper()
	ln, err := net.ListenUDP("udp", net.UDPAddrFromAddrPort(netip.MustParseAddrPort("127.0.0.1:0")))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	seen := make(chan netip.Addr, 1)
	go func() {
		_, from, err := ln.ReadFromUDPAddrPort(make([]byte, 16))
		if err == nil {
			seen <- from.Addr().Unmap()
		}
	}()
	return netip.MustParseAddrPort(ln.LocalAddr().String()), seen
}

// tcpSource is a TCP listener on loopback and the source of the first
// connection it accepts.
func tcpSource(t *testing.T) (at netip.AddrPort, source <-chan netip.Addr) {
	t.Helper()
	ln, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	seen := make(chan netip.Addr, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		seen <- netip.MustParseAddrPort(conn.RemoteAddr().String()).Addr().Unmap()
	}()
	return netip.MustParseAddrPort(ln.Addr().String()), seen
}
