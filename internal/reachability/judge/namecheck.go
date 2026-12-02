package judge

import (
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
)

// NameVerdict is what one lookup of the certificate's name from the Relay
// Node says about its records.
type NameVerdict uint8

const (
	NamesOnlyRelay NameVerdict = iota + 1
	// NoRecord: no A record names the Relay Node.
	NoRecord
	// MixedA: an A record names another address.
	MixedA
	// AAAAElsewhere: an AAAA record names an address that isn't the Relay
	// Node's IPv6, or any AAAA while it has none.
	AAAAElsewhere
	// BehindCloudflare: an answer is in Cloudflare's proxy ranges.
	BehindCloudflare
	// CAALeavesOut: the name's CAA set leaves out the CA.
	CAALeavesOut
)

// RelayAddrs are the addresses the name's records must hold: the Relay
// Node's Public4 and its Global6, zero when it has none.
type RelayAddrs struct{ Public4, Global6 netip.Addr }

type NameCheck struct {
	Verdict NameVerdict
	Want    RelayAddrs
	// Stale is the answers that aren't the Relay Node's.
	Stale []netip.Addr
	// Until is when the last resolver may drop the last of Stale, zero
	// when no answer carried a TTL.
	Until time.Time
	// Record is the CAA record that leaves out the CA.
	Record string
}

// NameCheckOf judges a, the Relay Node's lookup of the certificate's name,
// against want. ca is the CA's CAA identity, such as letsencrypt.org, and
// empty skips the CAA check.
func NameCheckOf(a DNSAnswer, want RelayAddrs, ca string) NameCheck {
	c := NameCheck{Want: want}
	stale := func(v NameVerdict, as []netip.Addr, mine netip.Addr) NameCheck {
		c.Verdict = v
		for _, x := range as {
			if x != mine {
				c.Stale = append(c.Stale, x)
			}
		}
		c.Until = a.expiry(c.Stale)
		return c
	}
	switch {
	case slices.ContainsFunc(a.A, cloudflare) || slices.ContainsFunc(a.AAAA, cloudflare):
		c.Verdict = BehindCloudflare
	case len(a.A) == 0:
		c.Verdict = NoRecord
	case slices.ContainsFunc(a.A, func(x netip.Addr) bool { return x != want.Public4 }):
		return stale(MixedA, a.A, want.Public4)
	case slices.ContainsFunc(a.AAAA, func(x netip.Addr) bool { return x != want.Global6 }):
		return stale(AAAAElsewhere, a.AAAA, want.Global6)
	default:
		if r, ok := leavesOut(a.CAA, ca); ok {
			c.Verdict, c.Record = CAALeavesOut, r
			return c
		}
		c.Verdict = NamesOnlyRelay
	}
	return c
}

// expiry is the latest moment a resolver that answered one of as may
// still hand it out.
func (a DNSAnswer) expiry(as []netip.Addr) time.Time {
	var until time.Time
	for _, x := range as {
		all, ttls := a.A, a.TTLA
		if x.Is6() {
			all, ttls = a.AAAA, a.TTLAAAA
		}
		if i := slices.Index(all, x); i >= 0 && i < len(ttls) {
			if t := a.At.Add(time.Duration(ttls[i]) * time.Second); t.After(until) {
				until = t
			}
		}
	}
	return until
}

// leavesOut is the first issue record of a CAA set that names CAs and not
// ca. A set with no issue record lets any CA issue.
func leavesOut(set []CAA, ca string) (string, bool) {
	if ca == "" {
		return "", false
	}
	var first string
	for _, r := range set {
		if !strings.EqualFold(r.Tag, "issue") {
			continue
		}
		domain, _, _ := strings.Cut(r.Value, ";")
		if strings.EqualFold(strings.TrimSpace(domain), ca) {
			return "", false
		}
		if first == "" {
			first = r.Tag + " " + strconv.Quote(r.Value)
		}
	}
	return first, first != ""
}

// RouteCheck is whether the certificate's name reaches the Relay Node's
// 443 forward, which a CA's validation takes.
type RouteCheck struct {
	// Assigned is a Node holding Relaying.
	Assigned bool
	Standing RelayStanding
	// Listening is the 443 listener bound for every family the Relay Node
	// has.
	Listening bool
	// Forward is the table's 443 forward for the name, and Exposure its
	// id, which the Controller's own intent must list as a target before
	// the relay's connections for it are let in.
	Forward  bool
	Exposure ExposureID
	Name     NameCheck
}
