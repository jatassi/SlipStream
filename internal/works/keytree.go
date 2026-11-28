package works

// KeyTree is a tree as catalog keys, from a record or an outline.
type KeyTree struct {
	Levels []KeyLevel
	Items  []KeyItem
}

type KeyLevel struct {
	Key, Parent Key
	Label       string
	Aside       bool
}

type KeyItem struct {
	// Level is its direct parent, "" for none.
	Key, Level Key
	Label      string
	Withdrawn  bool
}

func KeysOf(t Tree) KeyTree {
	keys := make(map[LevelID]Key, len(t.Levels))
	for _, l := range t.Levels {
		keys[l.ID] = l.Key
	}
	out := KeyTree{Levels: make([]KeyLevel, len(t.Levels)), Items: make([]KeyItem, len(t.Items))}
	for i, l := range t.Levels {
		out.Levels[i] = KeyLevel{Key: l.Key, Parent: keys[l.ParentID], Label: l.Label, Aside: l.Aside}
	}
	for i, it := range t.Items {
		out.Items[i] = KeyItem{Key: it.Key, Level: keys[it.LevelID], Label: it.Label, Withdrawn: !it.Live()}
	}
	return out
}

func keysOfParsed(p parsed) KeyTree {
	out := KeyTree{Levels: make([]KeyLevel, len(p.Levels)), Items: make([]KeyItem, len(p.Items))}
	for i, l := range p.Levels {
		out.Levels[i] = KeyLevel{Key: l.Key, Parent: l.Parent, Label: l.Label, Aside: l.Aside}
	}
	for i, it := range p.Items {
		out.Items[i] = KeyItem{Key: it.Key, Level: it.Parent, Label: it.Label, Withdrawn: !it.WithdrawnAt.IsZero()}
	}
	return out
}
