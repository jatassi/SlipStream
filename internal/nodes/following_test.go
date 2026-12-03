package nodes

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"testing"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestARemovalDropsTheRowsNamingTheNode has seedbox and late yet to
// connect through crate after a change to generation 1. Removing a Node
// deletes every row naming it, as a Node to connect or as the redirector,
// and pushes the list of the redirector it followed, once the Write
// commits.
func TestARemovalDropsTheRowsNamingTheNode(t *testing.T) {
	late := nodeID("0190a0e0-0000-7000-8000-000000000004")
	for _, c := range []struct {
		name   string
		remove ID
		rows   []ID
		pushes map[ID][]ID
	}{
		{"a Node to connect", box, []ID{late}, map[ID][]ID{crate: {late}}},
		{"the redirector", crate, nil, map[ID][]ID{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var mu sync.Mutex
			pushes := map[ID][]ID{}
			s, lib := afterAChange(t, []ID{box, late}, func(redirector ID, remaining []ID) {
				mu.Lock()
				defer mu.Unlock()
				pushes[redirector] = remaining
			})
			if _, err := s.Apply(t.Context(), Remove{Node: c.remove}); err != nil {
				t.Fatal(err)
			}
			rows, err := ListFollowing(t.Context(), lib)
			if err != nil {
				t.Fatal(err)
			}
			var left []ID
			for _, r := range rows {
				left = append(left, r.Node)
			}
			if !slices.Equal(left, c.rows) || !maps.EqualFunc(pushes, c.pushes, slices.Equal) {
				t.Errorf("rows %v and pushes %v, want %v and %v", left, pushes, c.rows, c.pushes)
			}
		})
	}
}

// TestDropFollowingAnswersEachRedirectorsList drops seedbox, whose
// redirector crate keeps late, and a Node with no row.
func TestDropFollowingAnswersEachRedirectorsList(t *testing.T) {
	late := nodeID("0190a0e0-0000-7000-8000-000000000004")
	s, _ := afterAChange(t, []ID{box, late}, nil)
	got, err := s.DropFollowing(t.Context(), []ID{box, home})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[ID][]ID{crate: {late}}; !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("DropFollowing = %v, want %v", got, want)
	}
	if a := s.Admit(keyOf(late)); a != (link.Pinned{Generation: 1}) {
		t.Errorf("late is admitted as %#v, want pinned at generation 1", a)
	}
}

func keyOf(id ID) link.Key {
	var k link.Key
	copy(k[:], id.Bytes())
	return k
}

// afterAChange is crate's Controller home opened on a library whose
// Handover Write named following yet to connect through crate.
func afterAChange(t *testing.T, following []ID, push func(ID, []ID)) (*Service, *storage.DB[storage.Library]) {
	t.Helper()
	lib := storagetest.Library(t, Schema(), role.LibrarySchema())
	err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, n := range append([]ID{crate}, following...) {
			k := keyOf(n)
			if _, err := tx.ExecContext(ctx, "INSERT INTO nodes_node (id, public_key, name, paired_at) VALUES (?, ?, ?, 0)", n, k[:], n.String()); err != nil {
				return err
			}
		}
		_, err := HandoverWrite(ctx, tx, HandoverFacts{ID: "00112233445566778899aabbccddeeff", Generation: 1, Self: home, Redirector: crate, Following: following, By: "Jackson"})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	owners := make([]Owner, 0, len(role.Names()))
	for _, r := range role.Names() {
		owners = append(owners, Unowned(r))
	}
	s, err := Open(t.Context(), Config{Library: lib, Name: "home", Link: noLink{}, Changed: unheard{}, Owners: owners, Following: push, Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	return s, lib
}
