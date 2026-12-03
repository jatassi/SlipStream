package requests

import (
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/works"
)

// suggestCap is the most (Content Type, query) pairs the suggestion cache
// holds.
const suggestCap = 4096

type suggestKey struct {
	Type works.TypeID
	// Query is normalized.
	Query string
}

// suggestCache holds the catalog's candidates of each Member search for
// ttl, so a repeat reaches neither the catalog nor the searches a minute.
// It never holds what a read derives per caller.
type suggestCache struct {
	mu   sync.Mutex
	ttl  time.Duration
	now  func() time.Time
	held map[suggestKey]suggested
}

type suggested struct {
	At time.Time
	// Cands have their WorkIDs zeroed.
	Cands []works.Candidate
}

func newSuggestCache(ttl time.Duration, now func() time.Time) *suggestCache {
	return &suggestCache{ttl: ttl, now: now, held: map[suggestKey]suggested{}}
}

// lookup is the held candidates of q for each of ts that has them, and
// the others in ts's order.
func (c *suggestCache) lookup(ts []works.TypeID, q string) (got map[works.TypeID][]works.Candidate, missed []works.TypeID) {
	now := c.now()
	got = map[works.TypeID][]works.Candidate{}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, t := range ts {
		if e, ok := c.held[suggestKey{Type: t, Query: q}]; ok && c.fresh(e, now) {
			got[t] = e.Cands
			continue
		}
		missed = append(missed, t)
	}
	return got, missed
}

// store holds each type's candidates of q, after dropping the expired
// ones, and the oldest while the cache is full.
func (c *suggestCache) store(q string, by map[works.TypeID][]works.Candidate) {
	now := c.now()
	c.mu.Lock()
	defer c.mu.Unlock()
	maps.DeleteFunc(c.held, func(_ suggestKey, e suggested) bool { return !c.fresh(e, now) })
	for t, cands := range by {
		k := suggestKey{Type: t, Query: q}
		if _, ok := c.held[k]; !ok && len(c.held) >= suggestCap {
			c.dropOldest()
		}
		c.held[k] = suggested{At: now, Cands: cands}
	}
}

func (c *suggestCache) fresh(e suggested, now time.Time) bool { return now.Before(e.At.Add(c.ttl)) }

func (c *suggestCache) dropOldest() {
	var oldest suggestKey
	var at time.Time
	for k, e := range c.held {
		if at.IsZero() || e.At.Before(at) {
			oldest, at = k, e.At
		}
	}
	delete(c.held, oldest)
}

// normalized is q lowercased, trimmed and with each run of space made one.
func normalized(q string) string { return strings.Join(strings.Fields(strings.ToLower(q)), " ") }
