package relaying

import (
	"cmp"
	"context"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/jatassi/slipstream/internal/link"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/storage"
)

type RelayConfig struct {
	Link    Link
	Net     Net
	Self    link.Key
	Timings Timings
	Section Section
	// Local delivers a forward whose target is this Node.
	Local *Sink
	// DB queues the bytes forwarded per UTC day as Role results.
	DB  *storage.DB[storage.Local]
	Log *slog.Logger
}

// Relay is the Relay Node's side of the Role. Its listeners and open
// connections outlive Run, so a restarted Run keeps them and only Release
// lets them go.
type Relay struct {
	cfg    RelayConfig
	routes atomic.Pointer[routes]
	admit  atomic.Pointer[keySet]
	meter  *meter

	mu        sync.Mutex
	listeners map[bind]*listening
	conns     map[io.Closer]struct{}
	draining  bool
	// idle wakes Release when the last open connection closes.
	idle chan struct{}
	// life bounds every forward. Release ends it.
	life context.Context
	end  context.CancelFunc
}

func NewRelay(cfg RelayConfig) *Relay {
	r := &Relay{cfg: cfg, meter: newMeter(), listeners: map[bind]*listening{}, conns: map[io.Closer]struct{}{}}
	r.routes.Store(&routes{})
	r.admit.Store(&keySet{})
	r.life, r.end = context.WithCancel(context.Background())
	return r
}

// Run binds the intent's listeners per family, opens a Forward stream per
// client, relays splices and reports figures, binding again on each new
// intent. It returns when ctx ends and leaves listeners and connections to
// Release.
func (r *Relay) Run(ctx context.Context, h Holder) error {
	r.cfg.Link.RelaySplices(func(from, to link.Key) bool { return r.Admit(from) && r.Admit(to) })
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.report(ctx, h)
	}()
	for s := range h.Intent(ctx) {
		rt, keys := r.parse(s.Intent)
		r.routes.Store(rt)
		r.admit.Store(keys)
		r.listen(rt.binds())
		h.SetFacts(r.facts())
	}
	<-done
	return nil
}

// lifetime is the context every forward opens in.
func (r *Relay) lifetime() context.Context {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.life
}

// Admit reports whether the cached intent lists key. It never blocks.
func (r *Relay) Admit(key link.Key) bool {
	_, ok := (*r.admit.Load())[key]
	return ok
}

type keySet map[link.Key]struct{}

// routes is the cached intent's forwards by where a client arrives.
type routes struct {
	// tcp443 is by lowercase SNI.
	tcp443 map[string]route
	// tcp is every other TCP port, which has no SNI peek.
	tcp map[uint16]route
	udp map[uint16]route
}

type route struct {
	ID        [16]byte
	Transport link.Transport
	Public    uint16
	SNI       string
	Target    link.Key
}

func (rt *routes) tcpRoute(public uint16, sni string) (route, bool) {
	if public == httpsPort {
		f, ok := rt.tcp443[strings.ToLower(sni)]
		return f, ok
	}
	f, ok := rt.tcp[public]
	return f, ok
}

// all is every forward, each once.
func (rt *routes) all() []route {
	out := make([]route, 0, len(rt.tcp443)+len(rt.tcp)+len(rt.udp))
	for _, f := range rt.tcp443 {
		out = append(out, f)
	}
	for _, f := range rt.tcp {
		out = append(out, f)
	}
	for _, f := range rt.udp {
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b route) int {
		return cmp.Or(cmp.Compare(a.Transport, b.Transport), cmp.Compare(a.Public, b.Public), strings.Compare(a.SNI, b.SNI))
	})
	return out
}

// binds is every listener the forwards need, one per transport, public
// port and family.
func (rt *routes) binds() map[bind]bool {
	out := map[bind]bool{}
	for _, f := range rt.all() {
		for _, fam := range families {
			out[bind{transport: f.Transport, public: f.Public, family: fam}] = true
		}
	}
	return out
}

const httpsPort = 443

var transports = map[linkv1.Transport]link.Transport{
	linkv1.Transport_TRANSPORT_TCP: link.TCP,
	linkv1.Transport_TRANSPORT_UDP: link.UDP,
}

// parse reads the intent the Controller sent, which may come from another
// version: a forward with a malformed id, transport, port or target, or a
// second forward on one port and name, is left out and logged.
func (r *Relay) parse(in *relayingv1.Intent) (*routes, *keySet) {
	rt := &routes{tcp443: map[string]route{}, tcp: map[uint16]route{}, udp: map[uint16]route{}}
	for _, w := range in.GetForwards() {
		f, ok := r.forwardOf(w)
		if !ok {
			continue
		}
		var taken bool
		switch {
		case f.Transport == link.UDP:
			_, taken = rt.udp[f.Public]
			if !taken {
				rt.udp[f.Public] = f
			}
		case f.Public == httpsPort:
			_, taken = rt.tcp443[f.SNI]
			if !taken {
				rt.tcp443[f.SNI] = f
			}
		default:
			_, taken = rt.tcp[f.Public]
			if !taken {
				rt.tcp[f.Public] = f
			}
		}
		if taken {
			r.cfg.Log.Warn("the relay intent lists two forwards on one port, so the relay keeps the first", "port", f.Public, "name", f.SNI)
		}
	}
	keys := keySet{}
	for _, b := range in.GetAdmit() {
		k, err := link.KeyFromBytes(b)
		if err != nil {
			r.cfg.Log.Warn("the relay intent lists a key it can't read", "err", err.Error())
			continue
		}
		keys[k] = struct{}{}
	}
	return rt, &keys
}

func (r *Relay) forwardOf(w *relayingv1.Forward) (route, bool) {
	var f route
	target, err := link.KeyFromBytes(w.GetTarget())
	switch {
	case len(w.GetForwardId()) != len(f.ID):
		r.cfg.Log.Warn("the relay intent lists a forward with an id it can't read", "bytes", len(w.GetForwardId()))
		return f, false
	case err != nil:
		r.cfg.Log.Warn("the relay intent lists a forward with a target it can't read", "err", err.Error())
		return f, false
	case w.GetPublic() == 0 || w.GetPublic() > 0xffff:
		r.cfg.Log.Warn("the relay intent lists a forward on a port that doesn't exist", "port", w.GetPublic())
		return f, false
	}
	transport, ok := transports[w.GetTransport()]
	if !ok {
		r.cfg.Log.Warn("the relay intent lists a forward with a transport it can't read", "transport", w.GetTransport().String())
		return f, false
	}
	copy(f.ID[:], w.GetForwardId())
	f.Target, f.Transport, f.SNI = target, transport, strings.ToLower(w.GetSni())
	f.Public = uint16(w.GetPublic()) //nolint:gosec // checked to fit above
	return f, true
}
