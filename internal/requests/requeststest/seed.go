package requeststest

import (
	"context"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Generated is a library of generated Works: Ones Works of one Item, and
// Manys Works of Levels levels of Items Items each.
type Generated struct {
	Ones, Manys, Levels, Items int
	ones, manys                []string
}

// Option launches the World with g's Works in its catalogs and no
// Indexer, so the monitored Works search for nothing.
func (g *Generated) Option() Option {
	return func(s *scenario.Scenario) {
		if s.TMDB == nil {
			s.TMDB = &scenario.TMDB{}
		}
		if s.TVDB == nil {
			s.TVDB = &scenario.TVDB{}
		}
		s.TMDB.Generated = &scenario.TMDBGenerated{Count: g.Ones, Seed: "requests-scale"}
		s.TVDB.Generated = append(s.TVDB.Generated, scenario.TVDBGenerated{Count: g.Manys, Seasons: g.Levels, Episodes: g.Items, Seed: "requests-scale"})
		s.Library.Indexers = nil
		g.ones, g.manys = nil, nil
		for i := range g.Ones {
			g.ones = append(g.ones, strconv.FormatInt(s.TMDB.Generated.ID(i), 10))
		}
		for series := range s.TVDB.All() {
			if series.ID >= scenario.TVDBGeneratedFirstID && len(g.manys) < g.Manys {
				g.manys = append(g.manys, strconv.FormatInt(series.ID, 10))
			}
		}
	}
}

// Shelved is a Work the World added, with its tree as keys.
type Shelved struct {
	ID, ContentType, Key string
	Record
}

// Shelve has the Admin as add every Work of g with everything monitored,
// and answers the one-Item Works, then the many-Item ones.
func (w *World) Shelve(t *testing.T, as Person, g *Generated) (ones, manys []Shelved) {
	t.Helper()
	one, many := w.Types(t, as)
	for _, key := range g.ones {
		ones = append(ones, w.shelve(t, as, one.ID, key))
	}
	for _, key := range g.manys {
		manys = append(manys, w.shelve(t, as, many.ID, key))
	}
	return ones, manys
}

func (w *World) shelve(t *testing.T, as Person, contentType, key string) Shelved {
	t.Helper()
	added := Decode[struct {
		Work struct {
			ID     string `json:"id"`
			Label  string `json:"label"`
			Levels []struct {
				ID, Key, Label string
			} `json:"levels"`
			Items []struct {
				LevelID    *string `json:"levelId"`
				Key, Label string
			} `json:"items"`
		} `json:"work"`
	}](t, w.Call(t, as, http.MethodPost, "/api/v1/works", map[string]string{"contentType": contentType, "key": key, "preset": "all"}), http.StatusOK)
	s := Shelved{ID: added.Work.ID, ContentType: contentType, Key: key, Record: Record{Label: added.Work.Label, Items: map[string][]Node{}}}
	keys := map[string]string{}
	for _, l := range added.Work.Levels {
		s.Levels = append(s.Levels, Node{Key: l.Key, Label: l.Label})
		keys[l.ID] = l.Key
	}
	for _, it := range added.Work.Items {
		n := Node{Key: it.Key, Label: it.Label}
		if it.LevelID == nil {
			s.Loose = append(s.Loose, n)
			continue
		}
		s.Items[keys[*it.LevelID]] = append(s.Items[keys[*it.LevelID]], n)
	}
	return s
}

// Decision is how a Stored Request stands.
type Decision string

const (
	Pending  Decision = "pending"
	Approved Decision = "approved"
	Denied   Decision = "denied"
)

// Stored is a Request to store on a Work the World shelved: By asked
// for Levels of it, none being the whole Work, Ago before now, and the
// Admin decided it then.
type Stored struct {
	By       Person
	Work     Shelved
	Levels   []Node
	Decision Decision
	Ago      time.Duration
	Watchers []Person
}

// Store stores every Request in one Write, each decided by admin, and
// doesn't restart the Controller, so its next start pass is the first to
// read them.
func (w *World) Store(t *testing.T, admin Person, rs []Stored) {
	t.Helper()
	decider, err := accountOf(admin)
	if err != nil {
		t.Fatal(err)
	}
	err = w.Lib().Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		for _, r := range rs {
			if err := storeIn(ctx, q, decider, r); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func storeIn(ctx context.Context, q *db.Queries, decider identity.AccountID, r Stored) error {
	by, err := accountOf(r.By)
	if err != nil {
		return err
	}
	work, err := storage.ParseUUID(r.Work.ID)
	if err != nil {
		return err
	}
	id, at := db.RequestID{UUID: storage.NewUUID()}, storage.FromTime(simToday().Add(-r.Ago))
	err = q.InsertRequest(ctx, db.InsertRequestParams{ID: id, ContentType: works.TypeID(r.Work.ContentType), WorkKey: works.Key(r.Work.Key), WorkID: works.WorkID{UUID: work}, Label: r.Work.Label, AccountID: by, MadeAt: at})
	if err != nil {
		return err
	}
	for _, l := range r.Levels {
		if err := q.InsertPick(ctx, db.InsertPickParams{RequestID: id, LevelKey: new(works.Key(l.Key)), Label: l.Label}); err != nil {
			return err
		}
	}
	for _, p := range r.Watchers {
		watcher, err := accountOf(p)
		if err != nil {
			return err
		}
		if err := q.InsertWatcher(ctx, db.InsertWatcherParams{RequestID: id, AccountID: watcher, WatchedAt: at}); err != nil {
			return err
		}
	}
	switch r.Decision {
	case Approved:
		return q.Decide(ctx, db.DecideParams{ID: id, Decision: string(Approved), Approval: new("admin"), DecidedBy: decider, DecidedAt: at})
	case Denied:
		return q.Decide(ctx, db.DecideParams{ID: id, Decision: string(Denied), DecidedBy: decider, DecidedAt: at, Reason: new("Not this one.")})
	case Pending:
	}
	return nil
}

func accountOf(p Person) (identity.AccountID, error) {
	id, err := storage.ParseUUID(p.Account)
	return identity.AccountID{UUID: id}, err
}
