package requeststest

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/storage"
)

// Faults is the Plan the World's fakes read, the catalogs' included: a
// rule's Target names the fake, such as tvdb.
func (w *World) Faults() *fault.Plan { return w.sim.Faults() }

// Node is a level or Item of a catalog record.
type Node struct {
	Key, Label string
}

// Record is a catalog record's tree as keys: each level with its Items,
// and the Items in no level.
type Record struct {
	Label  string
	Levels []Node
	Items  map[string][]Node
	Loose  []Node
}

// Record is the record contentType's source knows by key, as an add would
// make it.
func (w *World) Record(t *testing.T, contentType, key string) Record {
	t.Helper()
	p := Decode[struct {
		Work struct {
			Label  string `json:"label"`
			Levels []struct {
				ID, Key, Label string
			} `json:"levels"`
			Items []struct {
				LevelID    *string `json:"levelId"`
				Key, Label string
			} `json:"items"`
		} `json:"work"`
	}](t, w.Keyed(t, http.MethodGet, "/api/v1/content-types/"+contentType+"/catalog/"+key, nil), http.StatusOK)
	r := Record{Label: p.Work.Label, Items: map[string][]Node{}}
	keys := map[string]string{}
	for _, l := range p.Work.Levels {
		r.Levels = append(r.Levels, Node{Key: l.Key, Label: l.Label})
		keys[l.ID] = l.Key
	}
	for _, it := range p.Work.Items {
		n := Node{Key: it.Key, Label: it.Label}
		if it.LevelID == nil {
			r.Loose = append(r.Loose, n)
			continue
		}
		r.Items[keys[*it.LevelID]] = append(r.Items[keys[*it.LevelID]], n)
	}
	return r
}

// Asked is a Request to store. Items are Item picks, each with
// its level.
type Asked struct {
	By          Person
	ContentType string
	Key         string
	Label       string
	Levels      []Node
	Items       []ItemPick
	Future      bool
	// Auto stores it approved automatically, with no Work, so it counts
	// toward By's limit.
	Auto bool
}

type ItemPick struct {
	Node
	In *Node
}

// simToday is the clock the sim gives each Node, which requests reads.
func simToday() time.Time { return time.Now().AddDate(26, 0, 0) }

// Seed stores each ask as a Request made now, Pending unless Auto, as
// a create would leave it, and restarts the Controller so its start pass reads
// them. It answers their ids, in order.
func (w *World) Seed(t *testing.T, asks ...Asked) []string {
	t.Helper()
	ids := make([]string, len(asks))
	err := w.Lib().Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for i, a := range asks {
			id, err := seedIn(ctx, tx, a)
			if err != nil {
				return err
			}
			ids[i] = id.String()
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	w.Restart(t)
	return ids
}

func seedIn(ctx context.Context, tx *storage.Tx[storage.Library], a Asked) (storage.UUID, error) {
	id := storage.NewUUID()
	by, err := storage.ParseUUID(a.By.Account)
	if err != nil {
		return id, err
	}
	now := storage.FromTime(simToday())
	decision, approval, decided := "pending", (*string)(nil), storage.Time{}
	if a.Auto {
		decision, approval, decided = "approved", new("auto"), now
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO requests_request (id, content_type, work_key, label, account_id, future, made_at, decision, approval, decided_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, a.ContentType, a.Key, a.Label, by, a.Future, now, decision, approval, decided); err != nil {
		return id, err
	}
	for _, l := range a.Levels {
		if _, err := tx.ExecContext(ctx, `INSERT INTO requests_pick (request_id, level_key, label) VALUES (?, ?, ?)`, id, l.Key, l.Label); err != nil {
			return id, err
		}
	}
	for _, it := range a.Items {
		var key, label *string
		if it.In != nil {
			key, label = &it.In.Key, &it.In.Label
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO requests_pick (request_id, item_key, label, parent_key, parent_label) VALUES (?, ?, ?, ?, ?)`,
			id, it.Key, it.Label, key, label); err != nil {
			return id, err
		}
	}
	return id, nil
}
