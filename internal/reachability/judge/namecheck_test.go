package judge_test

import (
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/reachability/judge"
	jt "github.com/jatassi/slipstream/internal/reachability/judge/judgetest"
)

func TestNameCheckOf(t *testing.T) {
	at := time.Date(2026, 5, 1, 15, 0, 0, 0, time.UTC)
	home, home6 := jt.HomeWAN, netip.MustParseAddr("2001:db8:1::20")
	proxied := netip.MustParseAddr("104.16.1.1")
	both := judge.RelayAddrs{Public4: jt.RelayIP, Global6: jt.RelayV6}
	v4only := judge.RelayAddrs{Public4: jt.RelayIP}
	le := []judge.CAA{{Tag: "issue", Value: "letsencrypt.org"}}
	other := []judge.CAA{{Tag: "iodef", Value: "mailto:a@example.com"}, {Tag: "issue", Value: "digicert.com; cansignhttpexchanges=yes"}}
	for _, c := range []struct {
		name    string
		answer  judge.DNSAnswer
		want    judge.RelayAddrs
		ca      string
		verdict judge.NameVerdict
		stale   []netip.Addr
		until   time.Time
		record  string
	}{
		{name: "only the relay's addresses", answer: judge.DNSAnswer{A: addrs(jt.RelayIP), AAAA: addrs(jt.RelayV6)}, want: both, ca: "letsencrypt.org", verdict: judge.NamesOnlyRelay},
		{name: "an IPv4 relay with no AAAA", answer: judge.DNSAnswer{A: addrs(jt.RelayIP)}, want: v4only, verdict: judge.NamesOnlyRelay},
		{name: "no A record", answer: judge.DNSAnswer{AAAA: addrs(jt.RelayV6), ErrA: judge.NXDomain}, want: both, verdict: judge.NoRecord},
		{
			name: "an old A beside the relay's", answer: judge.DNSAnswer{A: addrs(jt.RelayIP, home), TTLA: []uint32{60, 2400}, At: at}, want: both,
			verdict: judge.MixedA, stale: addrs(home), until: at.Add(40 * time.Minute),
		},
		{name: "an A from the OS resolver carries no TTL", answer: judge.DNSAnswer{A: addrs(home)}, want: both, verdict: judge.MixedA, stale: addrs(home)},
		{
			name: "a home AAAA", answer: judge.DNSAnswer{A: addrs(jt.RelayIP), AAAA: addrs(home6), TTLAAAA: []uint32{300}, At: at}, want: both,
			verdict: judge.AAAAElsewhere, stale: addrs(home6), until: at.Add(5 * time.Minute),
		},
		{name: "any AAAA while the relay has no IPv6", answer: judge.DNSAnswer{A: addrs(jt.RelayIP), AAAA: addrs(jt.RelayV6)}, want: v4only, verdict: judge.AAAAElsewhere, stale: addrs(jt.RelayV6)},
		{name: "Cloudflare's proxy", answer: judge.DNSAnswer{A: addrs(proxied)}, want: both, verdict: judge.BehindCloudflare},
		{name: "a CAA set naming another CA", answer: judge.DNSAnswer{A: addrs(jt.RelayIP), CAA: other}, want: v4only, ca: "letsencrypt.org", verdict: judge.CAALeavesOut, record: `issue "digicert.com; cansignhttpexchanges=yes"`},
		{name: "a CAA set naming the CA", answer: judge.DNSAnswer{A: addrs(jt.RelayIP), CAA: append(other, le...)}, want: v4only, ca: "letsencrypt.org", verdict: judge.NamesOnlyRelay},
		{name: "a CAA set and own files", answer: judge.DNSAnswer{A: addrs(jt.RelayIP), CAA: other}, want: v4only, verdict: judge.NamesOnlyRelay},
	} {
		got := judge.NameCheckOf(c.answer, c.want, c.ca)
		if got.Verdict != c.verdict || !slices.Equal(got.Stale, c.stale) || !got.Until.Equal(c.until) || got.Record != c.record || got.Want != c.want {
			t.Errorf("%s: got %+v, want verdict %v, stale %v until %v, record %q", c.name, got, c.verdict, c.stale, c.until, c.record)
		}
	}
}

func addrs(as ...netip.Addr) []netip.Addr { return as }
