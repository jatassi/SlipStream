package trash

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
)

// Outcome is what the three-way compare makes of one field from Base (B),
// the live value (L) and TRaSH Guides' value (T).
type Outcome uint8

const (
	// Unchanged is T == B and L == B.
	Unchanged Outcome = iota
	// ChangedHere is T == B and L != B: the Admin's value stays.
	ChangedHere
	// Upstream is T != B and L == B: L and B take T, unless a rule holds
	// it for the Admin.
	Upstream
	// Agreed is T != B and L == T: B takes T.
	Agreed
	// Conflict is B, L and T all different: a Review with Conflict true.
	Conflict
)

// Merge is one field's Outcome. A nil value is a field with no value,
// which compares like any other.
func Merge(b, l, t json.RawMessage) Outcome {
	switch {
	case jsonEqual(t, b) && jsonEqual(l, b):
		return Unchanged
	case jsonEqual(t, b):
		return ChangedHere
	case jsonEqual(l, b):
		return Upstream
	case jsonEqual(l, t):
		return Agreed
	}
	return Conflict
}

func jsonEqual(a, b json.RawMessage) bool { return bytes.Equal(a, b) }

// rules are what holds or freezes a thing's fields beyond the table.
type rules struct {
	kind Kind
	// frozen is a field that neither applies nor waits: a score of a
	// format TRaSH Guides removed, which that format's Review covers, or a
	// field TRaSH Guides' value can't reach here.
	frozen func(Field) bool
	// refused is the sentence an Upstream field's new value waits with,
	// "" when it may apply.
	refused func(Field, json.RawMessage) string
}

// merged is a thing once its compare applies every change no rule holds.
type merged struct {
	base, live Fields
	// waiting are its Reviews, without their Tracking and Commit.
	waiting []Review
	// applied are the Upstream fields it takes, which wait instead when
	// the thing is held whole.
	applied []Review
}

// compare runs the table over every field of b, l and t and the rules
// over it: a format with a conflict waits whole, naming changes always
// wait, and an Upstream field whose value r refuses waits with r's
// sentence.
func compare(b, l, t Fields, r rules) merged {
	out := merged{base: maps.Clone(b), live: maps.Clone(l)}
	if out.base == nil {
		out.base = Fields{}
	}
	if out.live == nil {
		out.live = Fields{}
	}
	keys := map[Field]bool{}
	for _, fs := range []Fields{b, l, t} {
		for f := range fs {
			keys[f] = true
		}
	}
	type upstream struct {
		field  Field
		reason string
	}
	var ups []upstream
	conflict := false
	for _, f := range slices.Sorted(maps.Keys(keys)) {
		if r.frozen != nil && r.frozen(f) {
			continue
		}
		switch Merge(b[f], l[f], t[f]) {
		case Agreed:
			set(out.base, f, t[f])
		case Conflict:
			conflict = true
			out.waiting = append(out.waiting, Review{Field: f, Theirs: t[f], Conflict: true})
		case Upstream:
			u := upstream{field: f}
			if r.refused != nil {
				u.reason = r.refused(f, t[f])
			}
			ups = append(ups, u)
		case Unchanged, ChangedHere:
		}
	}
	for _, u := range ups {
		rv := Review{Field: u.field, Theirs: t[u.field], Reason: u.reason}
		if u.reason != "" || r.kind == NamingKind || r.kind == FormatKind && conflict {
			out.waiting = append(out.waiting, rv)
			continue
		}
		set(out.base, u.field, t[u.field])
		set(out.live, u.field, t[u.field])
		out.applied = append(out.applied, rv)
	}
	sortedReviews(out.waiting)
	return out
}

func set(fs Fields, f Field, v json.RawMessage) {
	if v == nil {
		delete(fs, f)
		return
	}
	fs[f] = v
}
