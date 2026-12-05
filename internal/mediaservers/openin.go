package mediaservers

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers/internal/db"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/works"
)

// OpenIn is a link to a Work in one Media Server's web app.
type OpenIn struct {
	Server link.ServerID
	Kind   link.KindName
	// Label is the kind's, such as Plex.
	Label string
	Name  string
	URL   string
}

// OpenInFor is Open in as who sees it: the Admin's for an Admin, else the
// Member variant. node maps its links to requests.OpenIn for
// requests.Config.OpenIn. service.OpenIn stays the Admin's op.
func (m *MediaServers) OpenInFor(ctx context.Context, who identity.AccountID, work works.WorkID) ([]OpenIn, error) {
	return m.openIn(ctx, work, func(ctx context.Context, r storage.Reader[storage.Library]) (openScope, error) {
		c, err := identity.Contact(ctx, r, who)
		if err != nil {
			return openScope{}, err
		}
		if c.Admin {
			return adminScope(ctx, r)
		}
		return memberScope(ctx, r, who)
	})
}

// missedWait is how long a path a lookup found no item at goes unasked
// by Open in, so reloading a Work page never pages through a Plex section
// each time.
const missedWait = 10 * time.Minute

// missedRetry is how long a missed path waits to be asked again on its
// own, since a server may scan a file well after it was told of it and
// Jellyfin pushes no change of its items.
const missedRetry = 30 * time.Second

// OpenIn links to work on each server whose shown mappings lead to one of
// its files, at the top item of the first file by path the path index
// holds. Jellyfin and Emby need a browser address. A server whose index
// holds none of the files is asked to look them up, and
// media-servers.items-found names the Work once one is found.
func (s service) OpenIn(ctx context.Context, work works.WorkID) ([]OpenIn, error) {
	return s.m.openIn(ctx, work, adminScope)
}

// openScope is whose Open in a call builds: the servers it links to, the
// address Jellyfin and Emby links build on, and the shown mappings it
// follows.
type openScope struct {
	servers []db.MediaserversServer
	address func(db.MediaserversServer) *string
	keeps   func(db.MediaserversMapping) bool
}

func adminScope(ctx context.Context, r storage.Reader[storage.Library]) (openScope, error) {
	rows, err := db.New(r).ListServers(ctx)
	return openScope{
		servers: rows,
		address: func(row db.MediaserversServer) *string { return row.BrowserAddress },
		keeps:   func(db.MediaserversMapping) bool { return true },
	}, err
}

// memberScope is a Member's Open in: only servers shown to Members where
// who's access is active, Jellyfin and Emby on the Address for Members,
// and only mappings into the server's Libraries for Members.
func memberScope(ctx context.Context, r storage.Reader[storage.Library], who identity.AccountID) (openScope, error) {
	q := db.New(r)
	active, err := q.ListActiveServersOf(ctx, who)
	if err != nil {
		return openScope{}, err
	}
	rows, err := q.ListServers(ctx)
	if err != nil {
		return openScope{}, err
	}
	rows = slices.DeleteFunc(rows, func(row db.MediaserversServer) bool {
		return !row.MembersSee || !slices.Contains(active, row.ID)
	})
	ls, err := q.ListAllMemberLibraries(ctx)
	if err != nil {
		return openScope{}, err
	}
	libs := map[link.ServerID][]string{}
	for _, l := range ls {
		libs[l.ServerID] = append(libs[l.ServerID], l.LibraryKey)
	}
	return openScope{
		servers: rows,
		address: func(row db.MediaserversServer) *string { return row.MemberAddress },
		keeps: func(mp db.MediaserversMapping) bool {
			return mp.LibraryKey != nil && slices.Contains(libs[mp.ServerID], *mp.LibraryKey)
		},
	}, nil
}

// openIn is Open in over the scope scopeOf reads.
func (m *MediaServers) openIn(ctx context.Context, work works.WorkID, scopeOf func(context.Context, storage.Reader[storage.Library]) (openScope, error)) ([]OpenIn, error) {
	var out []OpenIn
	asked := map[link.ServerID][]link.ServerPath{}
	err := m.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		fs, err := m.cfg.WorkFiles(ctx, r, work)
		if err != nil || len(fs) == 0 {
			return err
		}
		slices.SortFunc(fs, func(a, b files.File) int { return strings.Compare(a.Path, b.Path) })
		scope, err := scopeOf(ctx, r)
		if err != nil {
			return err
		}
		q := db.New(r)
		folders, err := shownFolders(ctx, q, scope.keeps)
		if err != nil {
			return err
		}
		for _, row := range scope.servers {
			l, ps, err := m.linkOf(ctx, q, row, scope.address(row), fs, folders[row.ID])
			switch {
			case err != nil:
				return err
			case l.URL != "":
				out = append(out, l)
			case len(ps) > 0:
				asked[row.ID] = ps
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for id, ps := range asked {
		if m.lookups.ask(id, ps, time.Now(), work) {
			m.senders.wake(id)
		}
	}
	return out, nil
}

// linkOf is row's link to the Work of fs, Jellyfin's and Emby's built on
// address, or the paths to look up when its index holds none of them, or
// neither when it shows no button or lists none of fs.
func (m *MediaServers) linkOf(ctx context.Context, q *db.Queries, row db.MediaserversServer, address *string, fs []files.File, folders map[roots.ID]link.ServerPath) (OpenIn, []link.ServerPath, error) {
	k, _ := m.cfg.Kinds.Of(row.Kind)
	app := m.cfg.PlexTV.Desktop.String()
	if k.About().Browser {
		if address == nil {
			return OpenIn{}, nil, nil
		}
		app = *address
	}
	paths, err := pathsOf(fs, folders)
	if err != nil || len(paths) == 0 {
		return OpenIn{}, nil, err
	}
	top, err := topOf(ctx, q, row.ID, paths)
	if err != nil || top == "" {
		return OpenIn{}, paths, err
	}
	return OpenIn{Server: row.ID, Kind: row.Kind, Label: k.About().Label, Name: row.Name, URL: k.OpenIn(app, row.Identity, top)}, nil, nil
}

// shownFolders is each server's folder for each root it shows through a
// mapping keeps takes.
func shownFolders(ctx context.Context, q *db.Queries, keeps func(db.MediaserversMapping) bool) (map[link.ServerID]map[roots.ID]link.ServerPath, error) {
	ms, err := q.ListAllMappings(ctx)
	if err != nil {
		return nil, err
	}
	out := map[link.ServerID]map[roots.ID]link.ServerPath{}
	for _, mp := range ms {
		if !mp.Shown || !keeps(mp) {
			continue
		}
		folder, err := link.ParsePath(*mp.ServerFolder)
		if err != nil {
			return nil, err
		}
		if out[mp.ServerID] == nil {
			out[mp.ServerID] = map[roots.ID]link.ServerPath{}
		}
		out[mp.ServerID][mp.RootID] = folder
	}
	return out, nil
}

// pathsOf is where a server with folders lists each of fs, in fs's order.
func pathsOf(fs []files.File, folders map[roots.ID]link.ServerPath) ([]link.ServerPath, error) {
	var out []link.ServerPath
	for _, f := range fs {
		folder, ok := folders[f.RootID]
		if !ok {
			continue
		}
		rel, err := storing.ParseRel(f.Path)
		if err != nil {
			return nil, err
		}
		out = append(out, folder.Join(rel))
	}
	return out, nil
}

// topOf is the top item of the first of paths the server's index holds,
// "" for none.
func topOf(ctx context.Context, q *db.Queries, server link.ServerID, paths []link.ServerPath) (string, error) {
	keys := make([]string, len(paths))
	for i, p := range paths {
		keys[i] = p.Key()
	}
	rows, err := q.ListItemsAt(ctx, db.ListItemsAtParams{ServerID: server, PathKeys: keys})
	if err != nil {
		return "", err
	}
	tops := make(map[string]string, len(rows))
	for _, row := range rows {
		tops[row.PathKey] = row.TopKey
	}
	for _, k := range keys {
		if top, ok := tops[k]; ok {
			return top, nil
		}
	}
	return "", nil
}

// lookups are the paths Open in and plays asked each server's sender to
// look up, with the Works waiting on each, and the paths a lookup found
// no item at, with their Works, until missedWait passes.
type lookups struct {
	mu     sync.Mutex
	asked  map[link.ServerID]map[string]lookup
	missed map[link.ServerID]map[string]lookup
}

type lookup struct {
	path  link.ServerPath
	works []works.WorkID
	// missed is when a lookup first found no item at path, zero for
	// never.
	missed time.Time
	// retry is when a missed path is asked again on its own, zero for
	// never.
	retry time.Time
	// pushed is a push since path was asked, so a lookup that finds no
	// item may have read the server before the push's change.
	pushed bool
}

func newLookups() *lookups {
	return &lookups{asked: map[link.ServerID]map[string]lookup{}, missed: map[link.ServerID]map[string]lookup{}}
}

// with is a waiting on ws too.
func (a lookup) with(ws []works.WorkID) lookup {
	for _, w := range ws {
		if !slices.Contains(a.works, w) {
			a.works = append(a.works, w)
		}
	}
	return a
}

// ask has server look up ps for each of ws, none for a play's late file,
// and reports whether a path is newly asked. A path missed within
// missedWait waits for a push or its retry instead, with ws.
func (l *lookups) ask(server link.ServerID, ps []link.ServerPath, now time.Time, ws ...works.WorkID) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.asked[server] == nil {
		l.asked[server] = map[string]lookup{}
	}
	missed := l.missed[server]
	fresh := false
	for _, p := range ps {
		k := p.Key()
		if m, ok := missed[k]; ok {
			if now.Sub(m.missed) < missedWait {
				missed[k] = m.with(ws)
				continue
			}
			delete(missed, k)
		}
		a, ok := l.asked[server][k]
		fresh = fresh || !ok
		a.path = p
		l.asked[server][k] = a.with(ws)
	}
	return fresh
}

// told asks a lookup of each of ps, the paths of changes server was just
// sent that left a file there, even one missed within missedWait: the
// server was told of it since.
func (l *lookups) told(server link.ServerID, ps []link.ServerPath) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.asked[server] == nil {
		l.asked[server] = map[string]lookup{}
	}
	for _, p := range ps {
		k := p.Key()
		if m, ok := l.missed[server][k]; ok {
			delete(l.missed[server], k)
			l.asked[server][k] = lookup{path: p, works: m.works}
			continue
		}
		a := l.asked[server][k]
		a.path = p
		l.asked[server][k] = a
	}
}

// pushed asks again each path a lookup missed on server within
// missedWait, since a push said the server's items changed, and marks the
// paths asked meanwhile.
func (l *lookups) pushed(server link.ServerID, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.asked[server] == nil {
		l.asked[server] = map[string]lookup{}
	}
	for k, a := range l.asked[server] {
		a.pushed = true
		l.asked[server][k] = a
	}
	for k, m := range l.missed[server] {
		if now.Sub(m.missed) < missedWait {
			l.asked[server][k] = m
		}
	}
	delete(l.missed, server)
}

// take is up to n of the paths asked of server, in key order, once each
// missed path whose retry is due by now is asked again.
func (l *lookups) take(server link.ServerID, n int, now time.Time) []link.ServerPath {
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, m := range l.missed[server] {
		if !m.retry.IsZero() && !m.retry.After(now) {
			delete(l.missed[server], k)
			if l.asked[server] == nil {
				l.asked[server] = map[string]lookup{}
			}
			l.asked[server][k] = m
		}
	}
	keys := make([]string, 0, len(l.asked[server]))
	for k := range l.asked[server] {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	out := make([]link.ServerPath, 0, min(n, len(keys)))
	for _, k := range keys[:min(n, len(keys))] {
		out = append(out, l.asked[server][k].path)
	}
	return out
}

// retryAt is when the first missed path of server is asked again on its
// own, zero for none.
func (l *lookups) retryAt(server link.ServerID) time.Time {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out time.Time
	for _, m := range l.missed[server] {
		out = earliest(out, m.retry)
	}
	return out
}

// missedAt is a once a lookup at now found no item at its path: asked
// again after missedRetry, then after as long as it has been missing,
// within missedWait of its first miss.
func (a lookup) missedAt(now time.Time) lookup {
	if a.missed.IsZero() {
		a.missed = now
	}
	a.retry = now.Add(max(missedRetry, now.Sub(a.missed)))
	if a.retry.Sub(a.missed) >= missedWait {
		a.retry = time.Time{}
	}
	return a
}

// answered settles each asked path es names, and answers the Works one
// found an item for. A path a push came for since it was asked is asked
// again rather than missed.
func (l *lookups) answered(server link.ServerID, es []link.IndexEntry, now time.Time) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out []string
	for _, e := range es {
		k := e.Path.Key()
		a, ok := l.asked[server][k]
		if !ok {
			continue
		}
		if e.Gone && a.pushed {
			a.pushed = false
			l.asked[server][k] = a
			continue
		}
		delete(l.asked[server], k)
		if e.Gone {
			if l.missed[server] == nil {
				l.missed[server] = map[string]lookup{}
			}
			l.missed[server][k] = a.missedAt(now)
			continue
		}
		for _, w := range a.works {
			if id := w.String(); !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return out
}
