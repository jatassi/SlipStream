package api

import (
	"net/http"
	"net/netip"
	"strconv"
	"strings"
)

// Proxy is a peer whose X-Forwarded-For and X-Forwarded-Proto SlipStream
// believes: an address, or a prefix of them.
type Proxy struct{ prefix netip.Prefix }

func (p *Proxy) UnmarshalText(text []byte) error {
	s := string(text)
	if a, err := netip.ParseAddr(s); err == nil {
		a = a.Unmap()
		p.prefix = netip.PrefixFrom(a, a.BitLen())
		return nil
	}
	prefix, err := netip.ParsePrefix(s)
	if err != nil {
		return err //nolint:wrapcheck // the config loader names the key
	}
	p.prefix = prefix.Masked()
	return nil
}

func (p Proxy) MarshalText() ([]byte, error) {
	if p.prefix.IsSingleIP() {
		return []byte(p.prefix.Addr().String()), nil
	}
	return []byte(p.prefix.String()), nil
}

type proxies []Proxy

func (ps proxies) trust(a netip.Addr) bool {
	for _, p := range ps {
		if p.prefix.Contains(a) {
			return true
		}
	}
	return false
}

// Forwarded is the Forwarded header a Serving Worker sends for client,
// which reached it over HTTPS or plain HTTP.
func Forwarded(client netip.Addr, https bool) string {
	header := "for=" + client.String()
	if client.Is6() {
		header = `for="[` + client.String() + `]"`
	}
	if https {
		return header + ";proto=https"
	}
	return header + ";proto=http"
}

// forwardedOf is the for= address of the last element of a Forwarded
// header, or the zero address, and whether its proto= is https.
func forwardedOf(header string) (netip.Addr, bool) {
	elements := strings.Split(header, ",")
	var client netip.Addr
	var https bool
	for pair := range strings.SplitSeq(elements[len(elements)-1], ";") {
		name, value, _ := strings.Cut(strings.TrimSpace(pair), "=")
		if unquoted, err := strconv.Unquote(value); err == nil {
			value = unquoted
		}
		switch strings.ToLower(name) {
		case "for":
			if a, ok := parseHop(value); ok {
				client = a
			} else {
				client, _ = parseHop(strings.TrimSuffix(strings.TrimPrefix(value, "["), "]"))
			}
		case "proto":
			https = strings.EqualFold(value, "https")
		}
	}
	return client, https
}

// clientOf is req's client address and whether it used HTTPS. Through
// the Relay Node they are the forwarded connection's, whatever its headers
// say. Over the link they are the Serving Worker's Forwarded address and
// proto. On the Node's own listener they are ClientOf's.
func (ps proxies) clientOf(req *http.Request) (netip.Addr, bool) {
	if req.Context().Value(relayedKey{}) != nil {
		return ClientOf(req, nil)
	}
	if req.Context().Value(servedKey{}) != nil {
		return forwardedOf(req.Header.Get("Forwarded"))
	}
	return ClientOf(req, ps)
}

// ClientOf is the client address and whether it used HTTPS of req, which
// came in on a Node's own listener. They are the TCP peer's and this
// connection's, unless the peer is one of trusted: then the address is the
// rightmost X-Forwarded-For entry that isn't one, and HTTPS is the last
// X-Forwarded-Proto value. A malformed entry ends the walk at the last
// proxy seen, never a guess past it.
func ClientOf(req *http.Request, trusted []Proxy) (netip.Addr, bool) {
	ps := proxies(trusted)
	peer, _ := netip.ParseAddrPort(req.RemoteAddr)
	addr, https := peer.Addr().Unmap(), req.TLS != nil
	if !ps.trust(addr) {
		return addr, https
	}
	hops := listValues(req.Header.Values("X-Forwarded-For"))
	for i := len(hops) - 1; i >= 0; i-- {
		hop, ok := parseHop(hops[i])
		if !ok {
			break
		}
		addr = hop
		if !ps.trust(hop) {
			break
		}
	}
	if protos := listValues(req.Header.Values("X-Forwarded-Proto")); len(protos) > 0 {
		switch strings.ToLower(protos[len(protos)-1]) {
		case "https":
			https = true
		case "http":
			https = false
		}
	}
	return addr, https
}

func listValues(headers []string) []string {
	var out []string
	for _, h := range headers {
		for v := range strings.SplitSeq(h, ",") {
			out = append(out, strings.TrimSpace(v))
		}
	}
	return out
}

func parseHop(s string) (netip.Addr, bool) {
	if a, err := netip.ParseAddr(s); err == nil {
		return a.Unmap(), true
	}
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap(), true
	}
	return netip.Addr{}, false
}
