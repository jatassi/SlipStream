package certificates_test

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/netip"
	"testing"
	"time"

	"github.com/go-acme/lego/v5/acme/api"
	"github.com/miekg/dns"

	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/certificates/certificatestest"
	"github.com/jatassi/slipstream/internal/identity"
)

const relayed = "slipstream.relay.test"

// acmeWorld is a world whose directory is an in-process Pebble.
func acmeWorld(t *testing.T, cfg certificatestest.PebbleConfig) (*world, *certificatestest.Pebble) {
	t.Helper()
	cfg.Profiles = map[string]time.Duration{"tlsserver": 45 * 24 * time.Hour}
	pebble := certificatestest.Start(t, cfg)
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pebble.Roots(), MinVersion: tls.VersionTLS12}}}
	return newWorld(t, client, pebble.Directory()), pebble
}

// getCertificate walks the dialog's certificate step: the name, a run that
// reads the CA's terms, their acceptance and the run that orders.
func (w *world) getCertificate() {
	w.t.Helper()
	w.setName(relayed)
	if err := w.run(); err == nil {
		w.t.Fatal("a run before the terms were accepted succeeded")
	}
	v := w.view()
	if v.Stage != certificates.PendingTerms || v.Terms == nil || v.TermsAccepted {
		w.t.Fatalf("before accepting: stage %v, terms %+v accepted %v, want pending terms", v.Stage, v.Terms, v.TermsAccepted)
	}
	if err := w.certs.AcceptTerms(w.t.Context(), identity.Admin{}, *v.Terms); err != nil {
		w.t.Fatal(err)
	}
	if err := w.run(); err != nil {
		w.t.Fatal(err)
	}
	if v := w.view(); v.Stage != certificates.Valid {
		w.t.Fatalf("after ordering: stage %v, failed %q, want valid", v.Stage, v.Failed)
	}
}

// TestTLSALPN01: Pebble validates the name through the TLS end, which
// answers a validator offering only acme-tls/1 with the challenge, and a
// client offering h2 with the issued certificate.
func TestTLSALPN01(t *testing.T) {
	ln := listen(t)
	port := netip.MustParseAddrPort(ln.Addr().String()).Port()
	w, pebble := acmeWorld(t, certificatestest.PebbleConfig{TLSPort: int(port), Resolver: loopbackDNS(t)})
	go serveTLS(t.Context(), ln, w.certs)

	w.getCertificate()

	leaf := handshake(t, ln.Addr().String(), relayed, pebble.Roots(), "h2", "http/1.1")
	if v := w.view(); leaf.VerifyHostname(relayed) != nil || !leaf.NotAfter.Equal(v.NotAfter) {
		t.Fatalf("an h2 client got %v until %s, want the issued certificate until %s", leaf.DNSNames, leaf.NotAfter, v.NotAfter)
	}
}

// TestRenewalByARIWindow: a certificate whose ARI window has started is
// replaced at the next run, with the order naming it as replaced.
func TestRenewalByARIWindow(t *testing.T) {
	w, pebble := acmeWorld(t, certificatestest.PebbleConfig{AlwaysValid: true})
	ln := listen(t)
	go serveTLS(t.Context(), ln, w.certs)
	w.getCertificate()
	first := w.view().NotAfter
	certID := func() string {
		id, err := api.MakeARICertID(handshake(t, ln.Addr().String(), relayed, pebble.Roots(), "h2"))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}

	w.mustRun()
	if got := w.view().NotAfter; !got.Equal(first) {
		t.Fatalf("a run before the window renewed: until %s, want %s", got, first)
	}

	id := certID()
	if err := pebble.SetRenewalInfo(id, time.Now().Add(-time.Hour), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	w.mustRun()
	if got := certID(); got == id {
		t.Fatal("the run after the window started kept the certificate")
	}
}

// TestANameThatPassesTheGateStartsTheOrder: a run skipped while the name
// didn't reach the Relay Node is the last until the cadence, so a read that
// finds the name ready starts the order.
func TestANameThatPassesTheGateStartsTheOrder(t *testing.T) {
	w, _ := acmeWorld(t, certificatestest.PebbleConfig{AlwaysValid: true})
	w.name.Ready = false
	w.setName(relayed)
	if err := w.run(); err == nil {
		w.t.Fatal("a run before the terms were accepted succeeded")
	}
	if err := w.certs.AcceptTerms(t.Context(), identity.Admin{}, *w.view().Terms); err != nil {
		t.Fatal(err)
	}
	if err := w.run(); err == nil {
		t.Fatal("a run while the name didn't reach the relay succeeded")
	}
	w.tasks.started = 0
	if v := w.view(); v.Stage != certificates.WaitingForName || w.tasks.started != 0 {
		t.Fatalf("while the name doesn't reach the relay: stage %v, %d runs started, want waiting for the name and none", v.Stage, w.tasks.started)
	}
	w.name.Ready = true
	if v := w.view(); v.Stage != certificates.Ordering || w.tasks.started != 1 {
		t.Fatalf("once the name reaches the relay: stage %v, %d runs started, want ordering and one", v.Stage, w.tasks.started)
	}
}

// TestANameThatPassesTheGateWhileNobodyLooksStartsTheOrder: once the
// route to the Relay Node moves, Run starts the order a skipped run left
// waiting for the name, with no read of the page.
func TestANameThatPassesTheGateWhileNobodyLooksStartsTheOrder(t *testing.T) {
	w, _ := acmeWorld(t, certificatestest.PebbleConfig{AlwaysValid: true})
	w.name.Ready = false
	w.setName(relayed)
	if err := w.run(); err == nil {
		t.Fatal("a run before the terms were accepted succeeded")
	}
	if err := w.certs.AcceptTerms(t.Context(), identity.Admin{}, *w.view().Terms); err != nil {
		t.Fatal(err)
	}
	if err := w.run(); err == nil {
		t.Fatal("a run while the name didn't reach the relay succeeded")
	}
	for len(w.tasks.began) > 0 {
		<-w.tasks.began
	}
	w.name.Ready = true
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error)
	go func() { done <- w.certs.Run(ctx) }()
	w.moved <- struct{}{}
	if st := <-w.tasks.began; st.Task != certificates.TaskID {
		t.Fatalf("the move started %s, want %s", st.Task, certificates.TaskID)
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

// loopbackDNS is a DNS server over TCP that answers every A question with
// 127.0.0.1 and every other with nothing, for Pebble's VA.
func loopbackDNS(t *testing.T) string {
	t.Helper()
	ln := listen(t)
	server := &dns.Server{Listener: ln, Handler: dns.HandlerFunc(func(rw dns.ResponseWriter, q *dns.Msg) {
		m := new(dns.Msg)
		m.SetReply(q)
		if q.Question[0].Qtype == dns.TypeA {
			m.Answer = append(m.Answer, &dns.A{Hdr: dns.RR_Header{Name: q.Question[0].Name, Rrtype: dns.TypeA, Class: dns.ClassINET, Ttl: 60}, A: net.IPv4(127, 0, 0, 1)})
		}
		_ = rw.WriteMsg(m)
	})}
	go func() { _ = server.ActivateAndServe() }()
	t.Cleanup(func() { _ = server.Shutdown() })
	return ln.Addr().String()
}
