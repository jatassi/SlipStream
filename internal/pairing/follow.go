package pairing

import (
	"errors"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
)

var ErrNotFollowed = errors.New("pairing: the notice isn't from the pinned Controller with a newer generation")

// Accept is the one rule a Worker follows a notice by. session must be
// the pinned key, r must verify under it, its generation must be above
// rec's, its new key must be neither self nor the pinned key, and rec must
// not be removed. The record it returns pins the new Controller, and
// keeps Superseded, PairedAt and NodeID. It drops Redirecting: a change
// starts only once every Node an earlier one redirects has followed or
// was continued without.
func Accept(rec Record, self, session link.Key, r link.Redirect) (Record, error) {
	if rec.Removed != nil || session != rec.Controller.Key {
		return Record{}, ErrNotFollowed
	}
	n, err := link.ReadNotice(session, r)
	if err != nil || n.Generation <= rec.Generation || n.NewKey == self || n.NewKey == session {
		return Record{}, ErrNotFollowed
	}
	rec.Controller = link.Target{Key: n.NewKey, Addresses: n.Addresses, Spliceable: true}
	rec.ControllerName = n.Name
	rec.Generation = n.Generation
	rec.RefusedUnknownAt = time.Time{}
	rec.Redirecting = nil
	return rec, nil
}

type notice struct {
	from link.Key
	r    link.Redirect
}

// Redirected is link.Config.Redirected on a Worker: a pinned peer sent the
// notice of this Node's new Controller. Run accepts it. A notice that
// arrives while Run is behind is dropped, since the old Controller sends
// it again at its next Hello. It never blocks.
func (p *Pairing) Redirected(from link.Key, r link.Redirect) {
	select {
	case p.notices <- notice{from, r}:
	default:
	}
}

// accept pins the Controller n names when Accept allows it, and logs why
// when it doesn't.
func (p *Pairing) accept(n notice) {
	if err := p.pin(n); errors.Is(err, ErrNotFollowed) {
		p.cfg.Log.Warn("refuse the notice of a new Controller", "from", n.from.Fingerprint(), "err", err.Error())
	} else if err != nil {
		p.cfg.Log.Error("follow the new Controller", "err", err.Error())
	}
}

// pin pins the Controller n names, then calls Config.Followed so the
// Node restarts toward it.
func (p *Pairing) pin(n notice) error {
	p.mu.Lock()
	rec := p.paired()
	if rec == nil {
		p.mu.Unlock()
		return nil
	}
	next, err := Accept(*rec, p.cfg.Key, n.from, n.r)
	if err != nil {
		p.mu.Unlock()
		return err
	}
	if err := writeRecord(p.path, next); err != nil {
		p.mu.Unlock()
		return err
	}
	p.rec.Store(&next)
	p.mu.Unlock()
	p.cfg.Log.Info(next.ControllerName + " is now this Node's Controller. SlipStream restarts to connect to it.")
	return p.cfg.Followed()
}

// Redirects is the notice this Node answers the Nodes in its entries
// with, false when none still need it.
func (p *Pairing) Redirects() (Redirecting, bool) {
	rec := p.paired()
	if rec == nil || rec.Redirecting == nil {
		return Redirecting{}, false
	}
	return *rec.Redirecting, true
}

// SetRedirecting keeps the entries remaining names and stops dialing the
// rest. With none remaining the record drops Redirecting.
func (p *Pairing) SetRedirecting(remaining []role.NodeID) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	rec := p.paired()
	if rec == nil || rec.Redirecting == nil {
		return nil
	}
	var kept, left []Entry
	for _, e := range rec.Redirecting.Entries {
		if slices.Contains(remaining, e.NodeID) {
			kept = append(kept, e)
		} else {
			left = append(left, e)
		}
	}
	if len(left) == 0 && len(kept) > 0 {
		return nil
	}
	next := *rec
	if len(kept) == 0 {
		next.Redirecting = nil
	} else {
		r := *rec.Redirecting
		r.Entries = kept
		next.Redirecting = &r
	}
	if err := writeRecord(p.path, next); err != nil {
		return err
	}
	p.rec.Store(&next)
	for _, e := range left {
		p.cfg.Link.Drop(e.Key)
	}
	return nil
}
