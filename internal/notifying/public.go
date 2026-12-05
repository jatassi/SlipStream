package notifying

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"slices"
)

// allows is whether Public may reach a.
func (r Reach) allows(a netip.Addr) bool {
	return r.Rules.Global(a) || slices.ContainsFunc(r.Public, func(p netip.Prefix) bool { return p.Contains(a) })
}

// refusedError is Public refusing host, the name or address the request
// named. Nothing was written to it.
type refusedError struct{ Host string }

func (e *refusedError) Error() string { return e.Host + " isn't a public address" }

// publicDial refuses an IP literal Public doesn't allow before dialing,
// and closes a connection whose remote address it doesn't allow before a
// byte is written, since a name can resolve to anything.
func publicDial(dial Dial, reach Reach) Dial {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(address)
		if err != nil {
			return nil, fmt.Errorf("public dial: %w", err)
		}
		if a, err := netip.ParseAddr(host); err == nil && !reach.allows(a) {
			return nil, &refusedError{Host: host}
		}
		c, err := dial(ctx, network, address)
		if err != nil {
			return nil, err
		}
		if remote, err := netip.ParseAddrPort(c.RemoteAddr().String()); err != nil || !reach.allows(remote.Addr()) {
			_ = c.Close()
			return nil, &refusedError{Host: host}
		}
		return c, nil
	}
}
