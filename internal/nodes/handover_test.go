package nodes_test

import (
	"context"
	"crypto/rand"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// handoverLib is a library whose Controller was home, with nas, seedbox
// and edge as Workers, an unused and a used Join Code, and addresses and
// dial addresses for nas and seedbox.
type handoverLib struct {
	lib                      *storage.DB[storage.Library]
	home, nas, seedbox, edge nodes.ID
}

func newHandoverLib(t *testing.T) handoverLib {
	t.Helper()
	h := handoverLib{lib: storagetest.Library(t, nodes.Schema(), role.LibrarySchema())}
	for _, id := range []*nodes.ID{&h.home, &h.nas, &h.seedbox, &h.edge} {
		*id = nodes.ID{UUID: storage.NewUUID()}
	}
	type row struct {
		stmt string
		args []any
	}
	const (
		node    = "INSERT INTO nodes_node (id, public_key, name, paired_at) VALUES (?, ?, ?, 1)"
		address = "INSERT INTO nodes_address (node_id, position, address) VALUES (?, 0, '192.0.2.1:8485')"
		dial    = "INSERT INTO nodes_dial (node_id, position, address) VALUES (?, 0, '192.0.2.2:8485')"
		code    = "INSERT INTO nodes_join_code (id, secret_hash, created_at, expires_at, used_by, used_at) VALUES (?, ?, 1, 2, ?, ?)"
	)
	rows := []row{
		{node, []any{h.home, random32(), "home"}},
		{node, []any{h.nas, random32(), "nas"}},
		{node, []any{h.seedbox, random32(), "seedbox"}},
		{node, []any{h.edge, random32(), "edge"}},
		{address, []any{h.nas}}, {dial, []any{h.nas}},
		{address, []any{h.seedbox}}, {dial, []any{h.seedbox}},
		{code, []any{storage.NewUUID(), random32(), nil, nil}},
		{code, []any{storage.NewUUID(), random32(), h.seedbox, 1}},
	}
	err := h.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, r := range rows {
			if _, err := tx.ExecContext(ctx, r.stmt, r.args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func random32() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
}

// libraryState is what the Handover Write and the abort Write change.
type libraryState struct {
	Generation           uint64
	Stamp                nodes.Stamp
	AnnounceBy           string
	AnnounceFrom         nodes.ID
	Announced            bool
	Following            []nodes.Following
	UnusedCodes, Codes   int
	NasRows, SeedboxRows int
	TimeZone             string
}

func (h handoverLib) state(t *testing.T) libraryState {
	t.Helper()
	var s libraryState
	err := h.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		if s.Generation, s.Stamp, err = nodes.ReadStamp(ctx, r); err != nil {
			return err
		}
		if s.AnnounceBy, s.AnnounceFrom, s.Announced, err = nodes.Announce(ctx, r); err != nil {
			return err
		}
		s.Following, err = nodes.ListFollowing(ctx, r)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	count := func(query string, args ...any) int {
		var n int
		if err := h.lib.QueryRowContext(t.Context(), query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	s.Codes = count("SELECT count(*) FROM nodes_join_code")
	s.UnusedCodes = count("SELECT count(*) FROM nodes_join_code WHERE used_by IS NULL")
	rowsOf := "SELECT (SELECT count(*) FROM nodes_address WHERE node_id = ?1) + (SELECT count(*) FROM nodes_dial WHERE node_id = ?1)"
	s.NasRows, s.SeedboxRows = count(rowsOf, h.nas), count(rowsOf, h.seedbox)
	if err := h.lib.QueryRowContext(t.Context(), "SELECT time_zone FROM nodes_settings").Scan(&s.TimeZone); err != nil {
		t.Fatal(err)
	}
	return s
}

// untouched is newHandoverLib's state before any Write.
var untouched = libraryState{Following: []nodes.Following{}, Codes: 2, UnusedCodes: 1, NasRows: 2, SeedboxRows: 2}

const (
	idA = "0123456789abcdef0123456789abcdef"
	idB = "fedcba9876543210fedcba9876543210"
)

// writeStep is one library Write; wrote is what the call answered.
type writeStep func(ctx context.Context, tx *storage.Tx[storage.Library], h handoverLib) (wrote bool, err error)

func handoverStep(id string, generation uint64, zone *string, following func(h handoverLib) []nodes.ID) writeStep {
	return func(ctx context.Context, tx *storage.Tx[storage.Library], h handoverLib) (bool, error) {
		return nodes.HandoverWrite(ctx, tx, nodes.HandoverFacts{
			ID: id, Generation: generation, Self: h.nas, Redirector: h.home, Following: following(h), By: "admin", TimeZone: zone,
		})
	}
}

func releaseStep(id string) writeStep {
	return func(ctx context.Context, tx *storage.Tx[storage.Library], _ handoverLib) (bool, error) {
		return nodes.ReleaseWrite(ctx, tx, id)
	}
}

func clearStep(ctx context.Context, tx *storage.Tx[storage.Library], _ handoverLib) (bool, error) {
	return true, nodes.ClearAnnounce(ctx, tx)
}

func rawStep(stmt string) writeStep {
	return func(ctx context.Context, tx *storage.Tx[storage.Library], _ handoverLib) (bool, error) {
		_, err := tx.ExecContext(ctx, stmt)
		return true, err
	}
}

func TestHandoverWriteOnce(t *testing.T) {
	berlin := "Europe/Berlin"
	workers := func(h handoverLib) []nodes.ID { return []nodes.ID{h.seedbox, h.edge} }
	none := func(handoverLib) []nodes.ID { return nil }
	// written is untouched after idA's Write of workers at generation 1.
	written := func(h handoverLib) libraryState {
		s := untouched
		s.Generation, s.Stamp = 1, nodes.Stamp{HandoverID: idA, Outcome: "changed"}
		s.AnnounceBy, s.AnnounceFrom, s.Announced = "admin", h.home, true
		s.Following = []nodes.Following{{Node: h.seedbox, Redirector: h.home, Generation: 1}, {Node: h.edge, Redirector: h.home, Generation: 1}}
		slices.SortFunc(s.Following, func(a, b nodes.Following) int { return strings.Compare(a.Node.String(), b.Node.String()) })
		s.Codes, s.UnusedCodes, s.NasRows, s.TimeZone = 1, 0, 0, berlin
		return s
	}
	for _, tc := range []struct {
		name  string
		steps []writeStep
		// wrote is each step's answer; the last step fails with refused
		// when it is set.
		wrote   []bool
		refused error
		want    func(h handoverLib) libraryState
	}{
		{
			name: "a library with no change keeps generation 0",
			want: func(handoverLib) libraryState { return untouched },
		},
		{
			name:  "the first run writes the generation, following, codes, addresses and zone",
			steps: []writeStep{handoverStep(idA, 1, &berlin, workers)},
			wrote: []bool{true},
			want:  written,
		},
		{
			name:  "a second run with the same id changes nothing",
			steps: []writeStep{handoverStep(idA, 1, &berlin, workers), handoverStep(idA, 1, nil, none)},
			wrote: []bool{true, false},
			want:  written,
		},
		{
			name:    "a generation that isn't the stored one plus 1 is refused",
			steps:   []writeStep{handoverStep(idA, 2, &berlin, workers)},
			refused: nodes.ErrGeneration,
			want:    func(handoverLib) libraryState { return untouched },
		},
		{
			name:  "another id runs, keeping the zone it doesn't answer",
			steps: []writeStep{handoverStep(idA, 1, &berlin, workers), clearStep, handoverStep(idB, 2, nil, none)},
			wrote: []bool{true, true, true},
			want: func(h handoverLib) libraryState {
				s := written(h)
				s.Generation, s.Stamp.HandoverID = 2, idB
				return s
			},
		},
		{
			name:  "a cleared announce is gone",
			steps: []writeStep{handoverStep(idA, 1, &berlin, workers), clearStep},
			wrote: []bool{true, true},
			want: func(h handoverLib) libraryState {
				s := written(h)
				s.AnnounceBy, s.AnnounceFrom, s.Announced = "", nodes.ID{}, false
				return s
			},
		},
		{
			name:    "following the redirector itself is refused",
			steps:   []writeStep{handoverStep(idA, 1, &berlin, func(h handoverLib) []nodes.ID { return []nodes.ID{h.home} })},
			refused: errCheck,
			want:    func(handoverLib) libraryState { return untouched },
		},
		{
			name:  "a release stamps the id failed and keeps the generation",
			steps: []writeStep{releaseStep(idA), releaseStep(idA)},
			wrote: []bool{true, false},
			want: func(handoverLib) libraryState {
				s := untouched
				s.Stamp = nodes.Stamp{HandoverID: idA, Outcome: "failed"}
				return s
			},
		},
		{
			name:  "a release of the id the Handover Write stamped changes nothing",
			steps: []writeStep{handoverStep(idA, 1, &berlin, workers), releaseStep(idA)},
			wrote: []bool{true, false},
			want:  written,
		},
		{
			name:    "a failed stamp under a pending announce is refused",
			steps:   []writeStep{handoverStep(idA, 1, &berlin, workers), releaseStep(idB)},
			wrote:   []bool{true},
			refused: errCheck,
			want:    written,
		},
		{
			name:    "an outcome without an id is refused",
			steps:   []writeStep{rawStep("UPDATE nodes_generation SET handover_outcome = 'failed'")},
			refused: errCheck,
			want:    func(handoverLib) libraryState { return untouched },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHandoverLib(t)
			h.run(t, tc.steps, tc.wrote, tc.refused)
			if want, got := tc.want(h), h.state(t); !reflect.DeepEqual(got, want) {
				t.Errorf("library = %+v\nwant %+v", got, want)
			}
		})
	}
}

// run runs each step in its own Write, checking what it answered. With
// refused set, the last step must fail with it.
func (h handoverLib) run(t *testing.T, steps []writeStep, wrote []bool, refused error) {
	t.Helper()
	for i, step := range steps {
		var got bool
		err := h.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			var err error
			got, err = step(ctx, tx, h)
			return err
		})
		if i == len(steps)-1 && refused != nil {
			if !refusedAs(err, refused) {
				t.Fatalf("step %d: err = %v, want %v", i, err, refused)
			}
			return
		}
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if got != wrote[i] {
			t.Errorf("step %d wrote %v, want %v", i, got, wrote[i])
		}
	}
}

// errCheck stands for a CHECK constraint's refusal.
var errCheck = errors.New("CHECK constraint failed")

func refusedAs(err, want error) bool {
	if errors.Is(want, errCheck) {
		return err != nil && strings.Contains(err.Error(), want.Error())
	}
	return errors.Is(err, want)
}

// TestFollowedAnswersTheRedirectorsRemainingList records each Node of a
// change connecting in turn: the redirector's list shrinks to empty, and a
// Node with no row answers ok false.
func TestFollowedAnswersTheRedirectorsRemainingList(t *testing.T) {
	h := newHandoverLib(t)
	h.run(t, []writeStep{handoverStep(idA, 1, nil, func(h handoverLib) []nodes.ID { return []nodes.ID{h.seedbox, h.edge} })}, []bool{true}, nil)
	for _, tc := range []struct {
		node      nodes.ID
		ok        bool
		remaining []nodes.ID
	}{
		{h.seedbox, true, []nodes.ID{h.edge}},
		{h.seedbox, false, nil},
		{h.edge, true, nil},
	} {
		err := h.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			redirector, remaining, ok, err := nodes.Followed(ctx, tx, tc.node)
			if err != nil {
				return err
			}
			if ok != tc.ok || (ok && redirector != h.home) || !slices.Equal(remaining, tc.remaining) {
				t.Errorf("Followed(%s) = %s, %v, %v; want home, %v, %v", tc.node, redirector, remaining, ok, tc.remaining, tc.ok)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// TestARunCountsANodeAlreadyLive has seedbox's session live before the
// new Controller's roster runs, as a Worker's dial can land between the
// link admitting it and the roster's first read of the link. The roster
// records that seedbox connected and pushes crate's list without it.
func TestARunCountsANodeAlreadyLive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		pushed := map[nodes.ID][]nodes.ID{}
		c := startController(t, func(cfg *nodes.Config) {
			cfg.Following = func(redirector nodes.ID, remaining []nodes.ID) {
				mu.Lock()
				defer mu.Unlock()
				pushed[redirector] = remaining
			}
		})
		_, crate := c.pair(t, c.worker(t, "crate", "127.0.0.3"), c.mint(t), "crate")
		seedbox := c.worker(t, "seedbox", "127.0.0.4")
		_, seedboxID := c.pair(t, seedbox, c.mint(t), "seedbox")
		c.stop()
		err := c.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			gen, _, err := nodes.ReadStamp(ctx, tx)
			if err != nil {
				return err
			}
			_, err = nodes.HandoverWrite(ctx, tx, nodes.HandoverFacts{ID: idA, Generation: gen + 1, Self: c.svc.Self(), Redirector: crate, Following: []nodes.ID{seedboxID}, By: "Ada"})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if _, live := c.node.State(seedbox.Key).(link.Live); !live {
			t.Fatal("seedbox's session isn't live before the roster runs")
		}
		c.open(t, &side{})
		synctest.Wait()
		rows, err := nodes.ListFollowing(t.Context(), c.lib)
		if err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		defer mu.Unlock()
		if left, ok := pushed[crate]; len(rows) != 0 || !ok || len(left) != 0 {
			t.Errorf("following rows %v and crate's pushed list %v (pushed %v), want no rows and an empty list pushed", rows, left, ok)
		}
	})
}
