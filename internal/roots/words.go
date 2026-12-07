package roots

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Words is each root's words, the one way copy names a root: "Movies
// library root on Media server", or "Movies library root at /mnt/4k on
// Media server" when its Node holds another root of its type.
func (r *Roots) Words(ctx context.Context) (map[ID]string, error) {
	names, err := r.cfg.Names(ctx)
	if err != nil {
		return nil, err
	}
	var all []Root
	err = r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[file]) error {
		all, err = All(ctx, rd)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read the library roots: %w", err)
	}
	return r.wordsOf(all, names), nil
}

// WordsIn is Words read in rd, naming only the Nodes not removed: a
// Library scan unit's label.
func (r *Roots) WordsIn(ctx context.Context, rd storage.Reader[file]) (map[ID]string, error) {
	return WordsWith(ctx, rd, r.cfg.Describe)
}

// WordsWith is WordsIn for a reader that holds no Roots, naming each
// Content Type through describe.
func WordsWith(ctx context.Context, rd storage.Reader[file], describe func(works.TypeID) (works.Description, bool)) (map[ID]string, error) {
	all, err := All(ctx, rd)
	if err != nil {
		return nil, err
	}
	live, err := nodes.Names(ctx, rd)
	if err != nil {
		return nil, err
	}
	names := make(map[role.NodeID]nodes.Named, len(live))
	for _, n := range live {
		names[n.ID] = n
	}
	return wordsOf(all, names, describe), nil
}

func (r *Roots) wordsOf(all []Root, names map[role.NodeID]nodes.Named) map[ID]string {
	return wordsOf(all, names, r.cfg.Describe)
}

func wordsOf(all []Root, names map[role.NodeID]nodes.Named, describe func(works.TypeID) (works.Description, bool)) map[ID]string {
	type typeOn struct {
		t    works.TypeID
		node role.NodeID
	}
	twins := map[typeOn]int{}
	for _, root := range all {
		twins[typeOn{root.ContentType, root.Node}]++
	}
	out := make(map[ID]string, len(all))
	for _, root := range all {
		node := names[root.Node].Name
		d, _ := describe(root.ContentType)
		out[root.ID] = d.Work.Many + " library root on " + node
		if twins[typeOn{root.ContentType, root.Node}] > 1 {
			out[root.ID] = d.Work.Many + " library root at " + root.Path + " on " + node
		}
	}
	return out
}

// trouble is what a root says of each State that is wrong: what the
// root's row says, then what to do.
var trouble = map[State]struct{ sentence, fix string }{
	Missing:      {"The folder isn't there.", "Restore it, or edit the root to where it is now."},
	Unmounted:    {"The folder is there but looks unmounted.", "Plug in or mount the disk."},
	Foreign:      {"Another library root already uses this folder.", "Edit the root to point at a different folder."},
	Unwritable:   {"SlipStream can't write to the folder.", "Let SlipStream write to it."},
	Unresponsive: {"The folder isn't responding.", "Check the disk or share it is on."},
	WrittenOff:   {"SlipStream gave up this root's Node, so its files count as missing.", "Re-home the root to a Node with the Storage Role."},
}

// Trouble is what a root in s says and what to do, the sentences its
// Storage item uses. ok is false for a State that is not wrong: Ready,
// and Checking or Offline, which wait on the Node.
func Trouble(s State) (sentence, fix string, ok bool) {
	t, ok := trouble[s]
	return t.sentence, t.fix, ok
}

// Ready is every root that reads Ready at its place now.
func (r *Roots) Ready(ctx context.Context) ([]Root, error) {
	all, states, err := r.states(ctx)
	if err != nil {
		return nil, err
	}
	var out []Root
	for i, root := range all {
		if states[i].state == Ready {
			out = append(out, root)
		}
	}
	return out, nil
}

// StateOf is root id and the State it reads now. ErrNotFound when no root
// has id.
func (r *Roots) StateOf(ctx context.Context, id ID) (Root, State, error) {
	all, states, err := r.states(ctx)
	if err != nil {
		return Root{}, "", err
	}
	for i, root := range all {
		if root.ID == id {
			return root, states[i].state, nil
		}
	}
	return Root{}, "", ErrNotFound
}

// states is every root with its State, from one snapshot.
func (r *Roots) states(ctx context.Context) ([]Root, []judged, error) {
	var (
		all  []Root
		lost map[ID]bool
	)
	err := r.cfg.Library.Read(ctx, func(ctx context.Context, rd storage.Reader[file]) error {
		var err error
		if all, err = All(ctx, rd); err != nil {
			return err
		}
		lost, err = LostIn(ctx, rd)
		return err
	})
	if err != nil {
		return nil, nil, fmt.Errorf("read the library roots: %w", err)
	}
	states, err := r.judge(all, lost)
	if err != nil {
		return nil, nil, err
	}
	return all, states, nil
}
