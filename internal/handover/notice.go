package handover

import (
	"slices"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/role"
)

// RedirectSet is every Node but home, nas and dropped, in id order, offline
// ones included so home redirects them when they come back. Workers that
// can't connect stay in it.
func RedirectSet(members []Member, self, target role.NodeID, dropped []role.NodeID) []lifecycle.Entry {
	moved := slices.DeleteFunc(slices.Clone(members), func(m Member) bool {
		return m.ID == self || m.ID == target || slices.Contains(dropped, m.ID)
	})
	slices.SortFunc(moved, func(a, b Member) int { return a.ID.Compare(b.ID.UUID) })
	out := make([]lifecycle.Entry, 0, len(moved))
	for _, m := range moved {
		var dial []string
		for _, a := range m.Dial.All() {
			dial = append(dial, a.String())
		}
		out = append(out, lifecycle.Entry{NodeID: m.ID.String(), Key: m.Key[:], Dial: dial})
	}
	return out
}
