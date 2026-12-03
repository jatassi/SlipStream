package pairing_test

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/netip"
	"reflect"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/link/linktest"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/system"
)

// TestAccept follows a notice only when the pinned Controller signed it
// for a newer generation that names a third key, on a record no
// Controller removed.
func TestAccept(t *testing.T) {
	home, stranger := link.NewPrivateKey([32]byte{1}), link.NewPrivateKey([32]byte{5})
	self, nas := link.NewPrivateKey([32]byte{6}).Public(), link.NewPrivateKey([32]byte{7}).Public()
	nasAt := addresses(t, "192.0.2.4:8485")
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	rec := pairing.Record{
		NodeID:         nodeID(t, "0193a6e2-7b1c-7d2e-8f3a-4b5c6d7e8f90"),
		Controller:     link.Target{Key: home.Public(), Addresses: addresses(t, "127.0.0.2:8485"), Spliceable: true},
		ControllerName: "home",
		Superseded:     []pairing.Superseded{{Key: oldKey, By: home.Public(), At: at}},
		PairedAt:       at,
		Generation:     2,
	}
	sign := func(k link.PrivateKey, newKey link.Key, generation uint64) link.Redirect {
		return link.SignNotice(k, link.Notice{NewKey: newKey, Name: "nas", Addresses: nasAt, Generation: generation, IssuedAt: at})
	}
	tampered := sign(home, nas, 3)
	tampered.Notice = append([]byte{}, tampered.Notice...)
	tampered.Notice[len(tampered.Notice)-1] ^= 1
	removed := rec
	removed.Removed = &pairing.Removal{At: at, ControllerName: "home"}

	followed := rec
	followed.Controller = link.Target{Key: nas, Addresses: nasAt, Spliceable: true}
	followed.ControllerName = "nas"
	followed.Generation = 3

	for _, c := range []struct {
		name    string
		rec     pairing.Record
		session link.Key
		r       link.Redirect
		ok      bool
	}{
		{"the pinned Controller's newer notice", rec, home.Public(), sign(home, nas, 3), true},
		{"a notice another key signed", rec, home.Public(), sign(stranger, nas, 3), false},
		{"a session that isn't the pinned key", rec, stranger.Public(), sign(stranger, nas, 3), false},
		{"a tampered notice", rec, home.Public(), tampered, false},
		{"an older generation", rec, home.Public(), sign(home, nas, 1), false},
		{"the same generation", rec, home.Public(), sign(home, nas, 2), false},
		{"a notice naming this Node", rec, home.Public(), sign(home, self, 3), false},
		{"a notice naming the pinned key", rec, home.Public(), sign(home, home.Public(), 3), false},
		{"a removed record", removed, home.Public(), sign(home, nas, 3), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := pairing.Accept(c.rec, self, c.session, c.r)
			if !c.ok {
				if !errors.Is(err, pairing.ErrNotFollowed) {
					t.Fatalf("Accept = %+v, %v; want ErrNotFollowed", got, err)
				}
				return
			}
			if err != nil || !reflect.DeepEqual(got, followed) {
				t.Fatalf("Accept = %+v, %v; want %+v", got, err, followed)
			}
		})
	}
}

// redirecting answers box's Hello with the notice once set, and otherwise
// as the Controller's roster does, pinning box at generation 1.
type redirecting struct {
	link.Trust
	box    link.Key
	notice atomic.Pointer[link.Redirect]
}

func (r *redirecting) Admit(key link.Key) link.Admission {
	if key == r.box {
		if n := r.notice.Load(); n != nil {
			return *n
		}
	}
	if _, pinned := r.Trust.Admit(key).(link.Pinned); pinned {
		return link.Pinned{Generation: 1}
	}
	return r.Trust.Admit(key)
}

// TestAFollowRestartsWithoutResettingIntents pairs box with home at
// generation 1, then home answers box's next Hello with the notice of nas:
// box pins nas at generation 2 in pairing.json and calls Followed once, and
// never Removed, however often home sends the notice again.
func TestAFollowRestartsWithoutResettingIntents(t *testing.T) {
	dir := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		net := fault.NewNetwork()
		home := startController(t, net, "home", "127.0.0.2", nil)
		trust := &redirecting{Trust: home.svc}
		home.side.trust = trust
		l := &redirectable{}
		box := linktest.Start(t, net, "box", []netip.Addr{linktest.WorkerAddr}, linktest.Side{Trust: l, Pair: l.Pair, Redirected: l.Redirected})
		trust.box = box.Key
		var followed, removals atomic.Int32
		p, err := pairing.Open(pairing.Config{
			DataDir: dir, Key: box.Key, Link: box.Link, Name: "box", Claims: claims(system.Unclaimed), AwaitDial: time.Minute,
			Removed:          func(context.Context) { removals.Add(1) },
			Followed:         func() error { followed.Add(1); return nil },
			UnreachableAfter: 15 * time.Minute, Local: &localPage{}, Log: discard,
		})
		if err != nil {
			t.Fatal(err)
		}
		l.trust, l.pair, l.p = p, p.Pair, p
		go func() { _ = p.Run(t.Context()) }()
		joined, err := p.Claim(t.Context(), home.mint(t), ignore)
		if err != nil {
			t.Fatal(err)
		}
		if rec, _ := p.Record(); rec.Generation != 1 {
			t.Fatalf("after the Pair the record holds generation %d, want home's 1", rec.Generation)
		}

		nas := link.NewPrivateKey([32]byte{7}).Public()
		nasAt := addresses(t, "192.0.2.4:8485")
		r := link.SignNotice(link.NewPrivateKey(sha256.Sum256([]byte("linktest home"))), link.Notice{NewKey: nas, Name: "nas", Addresses: nasAt, Generation: 2})
		trust.notice.Store(&r)
		home.node.Reset(box.Key)
		synctest.Wait()
		time.Sleep(time.Hour)
		synctest.Wait()

		if followed.Load() != 1 || removals.Load() != 0 {
			t.Fatalf("Followed was called %d times and Removed %d, want Followed once", followed.Load(), removals.Load())
		}
		rec, _ := p.Record()
		if rec.Controller.Key != nas || rec.Controller.Addresses != nasAt || rec.ControllerName != "nas" || rec.Generation != 2 || rec.NodeID != joined.NodeID {
			t.Fatalf("after the notice the record is %+v, want box pinning nas at generation 2", rec)
		}
		if got := record(t, dir); got["schema"] != float64(4) || got["generation"] != float64(2) {
			t.Fatalf("pairing.json is %v, want schema 4 at generation 2", got)
		}
	})
}

// redirectable is lazy that also hands a pinned peer's notice to p.
type redirectable struct {
	lazy
	p *pairing.Pairing
}

func (r *redirectable) Redirected(from link.Key, n link.Redirect) { r.p.Redirected(from, n) }
