package requests

import (
	"context"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
)

// heard is what a kind's readers are read from, in the Write that records
// it, before the Write changes the Request.
type heard struct {
	st stored
	f  Facts
	by actor
}

// hears is the spec's "Who hears which kind". A kind it leaves out has no
// readers.
var hears = map[entry.Kind]func(h heard) []identity.AccountID{
	requestApproved.Kind: func(h heard) []identity.AccountID {
		if h.st.Approval != ByAdmin {
			return nil
		}
		return h.everyone()
	},
	requestDenied.Kind:  heard.everyone,
	readyToWatch.Kind:   heard.everyone,
	levelReady.Kind:     heard.everyone,
	requestDelayed.Kind: heard.everyone,
	requestDeleted.Kind: func(h heard) []identity.AccountID {
		if !h.by.admin || !h.st.AvailableAt.IsZero() || h.st.Decision == Denied {
			return nil
		}
		return h.everyone()
	},
	// A pass-on gives the Request to its earliest Watcher.
	passedOn.Kind: func(h heard) []identity.AccountID {
		return h.without([]identity.AccountID{h.st.Watchers[0].Account})
	},
}

// everyone is the requester (none for a Former Member), then the
// Watchers, earliest first, less the Account that acted.
func (h heard) everyone() []identity.AccountID {
	var all []identity.AccountID
	if h.st.Requester != nil {
		all = append(all, *h.st.Requester)
	}
	for _, w := range h.st.Watchers {
		all = append(all, w.Account)
	}
	return h.without(all)
}

// without is ids less the Account that acted.
func (h heard) without(ids []identity.AccountID) []identity.AccountID {
	if h.by.account == nil {
		return ids
	}
	return slices.DeleteFunc(ids, func(id identity.AccountID) bool { return id == *h.by.account })
}

// window is when a notice is due and which waiting notice it replaces.
type window struct {
	due time.Time //nolint:unused // RL reads it in wave 2.
	// wait is due less now, 0 for a delete.
	wait time.Duration
	// fold is "" to replace nothing.
	fold entry.Fold
}

// notice is one entry with its facts and readers, read once from the
// Request in the Write that records it.
type notice struct {
	row     entry.Row[Facts]
	facts   Facts
	address entry.Address
}

// noticeIn reads Request id once for row's facts and readers, as by's
// notice due in w.
func (s *Requests) noticeIn(ctx context.Context, tx *storage.Tx[storage.Library], row entry.Row[Facts], id ID, by actor, w window) (notice, error) { //nolint:unparam // RL passes a window in wave 2.
	st, names, err := readIn(ctx, tx, id)
	if err != nil {
		return notice{}, err
	}
	f := Facts{
		Request: st.ID, Type: st.Type, Work: st.Work, Label: st.Label, Picks: st.Picks.all(), Reason: st.Reason.String(),
		Approval: st.Approval, By: by.entry, RequesterID: st.Requester, WorkKey: st.Key, Nouns: entry.NounsOf(s.cfg.Works, st.Type),
	}
	if st.Requester != nil {
		name := names[*st.Requester].Name
		f.Requester = &name
	}
	a := entry.Address{Wait: w.wait, Fold: w.fold}
	if readers, ok := hears[row.Kind]; ok {
		a.Readers = readers(heard{st: st, f: f, by: by})
	}
	return notice{row: row, facts: f, address: a}, nil
}

// removing is n naming p as what approval left out.
func (n notice) removing(p []Pick) notice {
	n.facts.Removed = p
	return n
}

func (n notice) recordIn(ctx context.Context, tx *storage.Tx[storage.Library], rec entry.Recorder) error {
	return n.row.RecordTo(ctx, tx, rec, n.facts, n.address)
}
