package link_test

import (
	"context"
	"net/netip"
	"reflect"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/link/linktest"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

type redirectHeard struct {
	from link.Key
	r    link.Redirect
}

// redirects records each notice a Node's link hands on.
type redirects struct {
	mu    sync.Mutex
	heard []redirectHeard
}

func (h *redirects) redirected(from link.Key, r link.Redirect) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.heard = append(h.heard, redirectHeard{from, r})
}

func (h *redirects) all() []redirectHeard {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]redirectHeard(nil), h.heard...)
}

// A notice reaches a Worker whether it dials its Controller or its
// Controller dials it, only from the key it pins, and the session never
// goes live.
func TestARedirectArrivesEitherWay(t *testing.T) {
	r := link.Redirect{Notice: []byte("the notice"), Signature: []byte("the signature")}
	for _, c := range []struct {
		name string
		// atController is the Worker's admission at the Controller, and
		// atWorker the Controller's at the Worker.
		atController, atWorker link.Admission
		dial                   func(controller, worker *linktest.Node)
		heard                  bool
	}{
		{name: "the Worker dials", atController: r, atWorker: link.Pinned{}, dial: workerDials, heard: true},
		{name: "the Controller dials", atController: link.Pinned{}, atWorker: link.Pinned{}, dial: controllerDials(r), heard: true},
		{name: "the Worker dials a key it doesn't pin", atController: r, atWorker: link.Pairing{}, dial: workerDials},
		{name: "a key the Worker doesn't pin dials", atController: link.Pinned{}, atWorker: link.Pairing{}, dial: controllerDials(r)},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n := fault.NewNetwork()
				heard := &redirects{}
				controller := linktest.Start(t, n, "controller", []netip.Addr{linktest.ControllerAddr}, linktest.Side{})
				worker := linktest.Start(t, n, "worker", []netip.Addr{linktest.WorkerAddr}, linktest.Side{Redirected: heard.redirected})
				controller.Trust.Set(worker.Key, c.atController)
				worker.Trust.Set(controller.Key, c.atWorker)
				c.dial(controller, worker)
				synctest.Wait()

				var want []redirectHeard
				if c.heard {
					want = []redirectHeard{{controller.Key, r}}
				}
				if got := heard.all(); !reflect.DeepEqual(got, want) {
					t.Fatalf("the Worker heard %+v, want %+v", got, want)
				}
				if worker.State(controller.Key) != (link.Down{}) {
					t.Fatalf("the Worker sees the Controller %+v, want Down", worker.State(controller.Key))
				}
				if _, live := controller.State(worker.Key).(link.Live); live {
					t.Fatal("the Controller's session to the Worker went live")
				}
			})
		})
	}
}

func workerDials(controller, worker *linktest.Node) { worker.Keep(controller.Target()) }

// controllerDials keeps the Worker with r riding every Hello.
func controllerDials(r link.Redirect) func(controller, worker *linktest.Node) {
	return func(controller, worker *linktest.Node) {
		target := worker.Target()
		target.Redirect = &r
		controller.Keep(target)
	}
}

// A Controller's Welcome carries the generation its Trust pins the Worker
// with, into the Worker's Live and Paired. The Controller's own Live has
// none.
func TestAWelcomeCarriesTheGeneration(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := linktest.New(t, linktest.Side{}, linktest.Side{})
		p.Controller.Trust.Set(p.Worker.Key, link.Pinned{Generation: 7})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		atController, atWorker := p.Controller.Subscribe(ctx), p.Worker.Subscribe(ctx)
		p.Worker.Keep(p.Controller.Target())
		if got := linktest.AwaitLive(t, atWorker, p.Controller.Key).Generation; got != 7 {
			t.Fatalf("the Worker's Live has generation %d, want 7", got)
		}
		if got := linktest.AwaitLive(t, atController, p.Worker.Key).Generation; got != 0 {
			t.Fatalf("the Controller's Live has generation %d, want 0", got)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		var p *linktest.Pair
		p = linktest.New(t, linktest.Side{Pair: func(_ context.Context, peer link.Key, _ *linkv1.PairRequest) (*linkv1.PairResponse, error) {
			p.Controller.Trust.Set(peer, link.Pinned{Generation: 7})
			return paired(0x01), nil
		}}, linktest.Side{})
		p.Controller.Trust.Set(p.Worker.Key, link.Pairing{})
		got, err := p.Worker.Pair(t.Context(), codeFor(t, p.Controller.Key), "box")
		if err != nil {
			t.Fatal(err)
		}
		if got.Generation != 7 {
			t.Fatalf("Paired has generation %d, want 7", got.Generation)
		}
	})
}
