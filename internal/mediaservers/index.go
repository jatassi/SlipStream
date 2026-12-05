package mediaservers

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers/internal/db"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
)

// indexJob is the one Job a pass with no change to send spends on the
// path index: a Lookup of the entries a push marked stale, else of the
// paths asked for, else the next page of a listing due. A library is listed once it is mapped, and again
// Timings.IndexAge after its last listing ended. next is when a listing
// or a missed path's retry is next due, zero for none.
func (m *MediaServers) indexJob(ctx context.Context, q *db.Queries, d link.Due) (job *link.Job, next time.Time, err error) {
	stale, err := q.ListStaleItems(ctx, db.ListStaleItemsParams{ServerID: d.Server.ID, N: int64(m.cfg.Timings.IndexPage)})
	if err != nil {
		return nil, time.Time{}, err
	}
	if len(stale) > 0 {
		ps := make([]link.ServerPath, len(stale))
		for i, s := range stale {
			if ps[i], err = link.ParsePath(s); err != nil {
				return nil, time.Time{}, err
			}
		}
		return &link.Job{Server: d.Server, Work: link.Lookup{Paths: ps}, Step: link.StepNone}, time.Time{}, nil
	}
	if ps := m.lookups.take(d.Server.ID, m.cfg.Timings.IndexPage, d.Now); len(ps) > 0 {
		return &link.Job{Server: d.Server, Work: link.Lookup{Paths: ps}, Step: link.StepNone}, time.Time{}, nil
	}
	rows, err := q.ListListings(ctx, d.Server.ID)
	if err != nil {
		return nil, time.Time{}, err
	}
	listings := map[string]db.MediaserversListing{}
	for _, l := range rows {
		listings[l.LibraryKey] = l
	}
	for _, lib := range mapped(d.Mappings) {
		l := listings[lib]
		if !l.StartedAt.IsZero() {
			return &link.Job{Server: d.Server, Work: link.Index{Library: lib, Cursor: l.Cursor}, Step: link.StepNone}, time.Time{}, nil
		}
		due := l.ListedAt.Time().Add(m.cfg.Timings.IndexAge)
		if l.ListedAt.IsZero() || !due.After(d.Now) {
			err := q.StartListing(ctx, db.StartListingParams{ServerID: d.Server.ID, LibraryKey: lib, StartedAt: storage.FromTime(d.Now)})
			return &link.Job{Server: d.Server, Work: link.Index{Library: lib}, Step: link.StepNone}, time.Time{}, err
		}
		next = earliest(next, due)
	}
	return nil, earliest(next, m.lookups.retryAt(d.Server.ID)), nil
}

// takeIndex adds the path index's Job to s when a listing or a lookup is
// due, not before indexAfter, and moves s.next to the next listing due.
func (m *MediaServers) takeIndex(ctx context.Context, q *db.Queries, d link.Due, indexAfter time.Time, s *sending) error {
	if indexAfter.After(d.Now) {
		s.next = earliest(s.next, indexAfter)
		return nil
	}
	j, next, err := m.indexJob(ctx, q, d)
	if err != nil {
		return err
	}
	s.next = earliest(s.next, next)
	if j != nil {
		s.jobs = append(s.jobs, *j)
	}
	return nil
}

// mapped are the libraries of the server's shown, confirmed mappings.
func mapped(ms []link.PlanMapping) []string {
	var out []string
	for _, mp := range ms {
		if mp.Shown && mp.Confirmed && !slices.Contains(out, mp.Library) {
			out = append(out, mp.Library)
		}
	}
	slices.Sort(out)
	return out
}

func earliest(a, b time.Time) time.Time {
	if a.IsZero() || (!b.IsZero() && b.Before(a)) {
		return b
	}
	return a
}

// indexed writes an index Job's answer: what it learned, and the
// listing's next page, or its end, which forgets every entry of the
// library the listing didn't see. It names the Works whose Open in links
// the answer found, and the server when it filed a play.
func (m *MediaServers) indexed(ctx context.Context, s sending, out link.Advanced) error {
	now := time.Now()
	err := m.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := m.learn(ctx, tx, s, out.Learned, now); err != nil {
			return err
		}
		w, ok := out.Job.Work.(link.Index)
		if !ok {
			return nil
		}
		q := db.New(tx)
		if !out.Done {
			return q.SetListingCursor(ctx, db.SetListingCursorParams{ServerID: s.id, LibraryKey: w.Library, Cursor: w.Cursor})
		}
		if err := q.PruneLibrary(ctx, db.PruneLibraryParams{ServerID: s.id, LibraryKey: w.Library}); err != nil {
			return err
		}
		return q.EndListing(ctx, db.EndListingParams{ServerID: s.id, LibraryKey: w.Library, ListedAt: storage.FromTime(now)})
	})
	m.playsCommitted(ctx, bySender(s.id), err)
	if err != nil {
		return err
	}
	if found := m.lookups.answered(s.id, out.Learned, now); len(found) > 0 {
		m.cfg.Events.ItemsFound.Publish(ctx, Found{WorkIDs: found})
		m.lateLink(ctx, s.id)
	}
	return nil
}

// lateLink tells each Member whose access to server is active that a
// lookup found an item, so a Work page they hold open rereads its Open in.
func (m *MediaServers) lateLink(ctx context.Context, server link.ServerID) {
	var accounts []identity.AccountID
	err := m.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		accounts, err = db.New(r).ListActiveAccessOn(ctx, server)
		return err
	})
	if err != nil {
		m.cfg.Log.Warn("read the Members who watch on a server", "server", server.String(), "err", err.Error())
		return
	}
	for _, a := range accounts {
		m.cfg.Events.MyAccessChanged.Publish(ctx, a.UUID, MyAccessChanged{})
	}
}

func isIndex(j link.Job) bool {
	switch j.Work.(type) {
	case link.Index, link.Lookup:
		return true
	}
	return false
}

// filesAt is the library file whose bytes sit at each of es's paths
// under the server's shown mappings, zero for none.
func (m *MediaServers) filesAt(ctx context.Context, tx *storage.Tx[storage.Library], ms []link.PlanMapping, es []link.IndexEntry) ([]files.ID, error) {
	type place struct {
		root roots.ID
		rel  storing.Rel
	}
	places := make([]*place, len(es))
	rels := map[roots.ID][]storing.Rel{}
	for i, e := range es {
		for _, mp := range ms {
			if rel, ok := e.Path.Rel(mp.Folder); mp.Shown && !e.Gone && ok {
				places[i] = &place{mp.Root, rel}
				rels[mp.Root] = append(rels[mp.Root], rel)
				break
			}
		}
	}
	ids := map[roots.ID]map[storing.Rel]files.ID{}
	for root, rs := range rels {
		var err error
		if ids[root], err = m.cfg.FileIDs(ctx, tx, root, rs); err != nil {
			return nil, err
		}
	}
	out := make([]files.ID, len(es))
	for i, p := range places {
		if p != nil {
			out[i] = ids[p.root][p.rel]
		}
	}
	return out, nil
}

// learn writes es in the server's path index, each entry naming the
// library file whose bytes sit at its path, then refiles the open plays
// with no file at the paths that lead to one. A gone entry is forgotten.
func (m *MediaServers) learn(ctx context.Context, tx *storage.Tx[storage.Library], s sending, es []link.IndexEntry, now time.Time) error {
	fs, err := m.filesAt(ctx, tx, s.mappings, es)
	if err != nil {
		return err
	}
	q := db.New(tx)
	var filed []string
	for i, e := range es {
		if e.Gone {
			if err := q.DeleteItem(ctx, db.DeleteItemParams{ServerID: s.id, PathKey: e.Path.Key()}); err != nil {
				return err
			}
			continue
		}
		err := q.UpsertItem(ctx, db.UpsertItemParams{
			ServerID: s.id, PathKey: e.Path.Key(), ServerPath: e.Path.String(), LibraryKey: e.Library, FileID: fs[i],
			ItemKey: e.Item.Item, TopKey: e.Item.Top, SeenAt: storage.FromTime(now),
		})
		if err != nil {
			return err
		}
		if !fs[i].IsZero() {
			filed = append(filed, e.Path.Key())
		}
	}
	if len(filed) == 0 {
		return nil
	}
	keys, _ := json.Marshal(filed) //nolint:errchkjson // a string slice always marshals
	open, err := q.ListUnfiledAt(ctx, db.ListUnfiledAtParams{ServerID: s.id, PathKeys: string(keys)})
	if err != nil {
		return err
	}
	for _, id := range open {
		ok, err := m.refile(ctx, tx, s.id, id)
		if err != nil {
			return err
		}
		if ok {
			m.played.add(bySender(s.id), s.id)
		}
	}
	return nil
}
