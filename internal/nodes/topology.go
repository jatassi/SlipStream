package nodes

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
)

// Topology is every Node and the link between the Controller and each
// Worker at one instant, as the canvas draws them. Rates travel apart,
// in nodes.traffic.
type Topology struct {
	At time.Time
	// Sentence says what stands out, in plain words.
	Sentence string
	Nodes    []TopologyNode
	Links    []TopologyLink
}

type TopologyNode struct {
	NodeView
	Roles []RoleView
	// Probes is the Node's last probe verdicts, kept while it is away.
	Probes []role.ProbeResult
	// Downloading is its client's torrents, nil unless it is in step and
	// stands in Downloading.
	Downloading *Downloading
	// Storage is its roots and their volumes, nil unless it stands in
	// Storage; while it is away, as it last reported them.
	Storage *StorageFigures
	// Television is whether any Media Server it reaches responds, false
	// unless it stands in Media Server link.
	Television bool
	// Relaying is what it forwards now, nil unless it is in step and
	// stands in Relaying.
	Relaying *RelayFigures
}

// RelayFigures is what a Relay Node forwards now.
type RelayFigures struct {
	Open          int
	InBps, OutBps int64
}

type StorageFigures struct {
	Roots   []StorageRoot
	Volumes []storing.Volume
}

type StorageRoot struct {
	ID          storage.UUID
	ContentType string
	Path        string
	// State is the root's state as the Library roots section names it.
	State string
	// VolumeID is empty before its Node found it ready at its place.
	VolumeID string
}

type Downloading struct {
	Torrents []Torrent
}

// Torrent is one Torrent a Node's client keeps.
type Torrent struct {
	ID     storage.UUID
	Title  string
	Done   int64
	Wanted int64
	Peers  int
}

// TopologyLink is the link between the Controller and Worker.
type TopologyLink struct {
	Worker ID
	// Dialer is the Node that dialed the live session, zero while down.
	Dialer ID
	// State is Up, Down or Mismatched.
	State LinkState
	// RTT is zero until the live session's first ping is answered.
	RTT time.Duration
	// Via is the Relay Node a spliced session runs through, zero while
	// it runs direct or is down.
	Via ID
}

func (s *Service) Topology(ctx context.Context) (Topology, error) {
	board := s.Board()
	t := Topology{At: time.Now()}
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		rows, err := ListFollowing(ctx, r)
		if err != nil {
			return err
		}
		t.Sentence = sentence(board, rows)
		for _, v := range board.nodes {
			n, err := s.topologyNode(ctx, r, board, v)
			if err != nil {
				return err
			}
			t.Nodes = append(t.Nodes, n)
			if !v.Controller {
				t.Links = append(t.Links, s.linkTo(v.ID))
			}
		}
		return nil
	})
	if err != nil {
		return Topology{}, fmt.Errorf("read the topology: %w", err)
	}
	return t, nil
}

func (s *Service) topologyNode(ctx context.Context, r storage.Reader[file], board *Board, v NodeView) (TopologyNode, error) {
	held, _, err := s.work(ctx, r, v.ID)
	if err != nil {
		return TopologyNode{}, err
	}
	n := TopologyNode{NodeView: v, Roles: board.Roles(v.ID, held), Probes: s.probesOf(v.ID)}
	if v.Standing == InStep && board.Who(role.Downloading).Serves(v.ID) {
		kept, err := s.cfg.Kept(ctx, r, v.ID)
		if err != nil {
			return TopologyNode{}, fmt.Errorf("read the Torrents node %s keeps: %w", v.ID, err)
		}
		live, _ := s.cfg.Torrents.Live(v.ID)
		n.Downloading = &Downloading{Torrents: torrentsOf(kept, live)}
	}
	if board.Who(role.Storage).Serves(v.ID) {
		f, err := s.cfg.Storage(ctx, r, v.ID)
		if err != nil {
			return TopologyNode{}, fmt.Errorf("read node %s's Storage: %w", v.ID, err)
		}
		n.Storage = &f
	}
	if board.Who(role.MediaServerLink).Serves(v.ID) {
		n.Television = s.cfg.Television(v.ID)
	}
	if v.Standing == InStep && board.Who(role.Relaying).Serves(v.ID) {
		if f, ok := s.cfg.Relaying(v.ID); ok {
			n.Relaying = &f
		}
	}
	return n, nil
}

// torrentsOf is each Torrent of kept, in kept's order, with its live
// sample when it has one.
func torrentsOf(kept []Kept, live LiveClient) []Torrent {
	out := make([]Torrent, len(kept))
	for i, k := range kept {
		out[i] = Torrent{ID: k.Torrent, Title: k.Title, Done: k.Done, Wanted: k.Wanted}
		if l, ok := live.Torrents[k.Torrent]; ok {
			out[i].Done, out[i].Wanted, out[i].Peers = l.Done, l.Wanted, l.Peers
		}
	}
	return out
}

func (s *Service) linkTo(worker ID) TopologyLink {
	l := TopologyLink{Worker: worker, State: Down}
	key, ok := s.Key(worker)
	if !ok {
		return l
	}
	up, live := s.cfg.Link.State(key).(link.Live)
	if !live {
		return l
	}
	l.State, l.Dialer = Up, worker
	if !up.Matched {
		l.State = Mismatched
	}
	if up.Dialed {
		l.Dialer = s.self
	}
	if st, ok := s.cfg.Link.Stats(key); ok {
		l.RTT = st.RTT
	}
	l.Via, _ = s.NodeOf(up.Via)
	return l
}

// sentence says what stands out on b: each Node out of step or settling,
// the Roles the Controller covers in their place, and each Node draining,
// writing off or keeping a Role. With nothing to say, it says every Node is
// online.
func sentence(b *Board, following []Following) string {
	var parts []string
	controller := ""
	for _, v := range b.nodes {
		if v.Controller {
			controller = v.Name
		}
	}
	if len(following) > 0 {
		parts = append(parts, followingWords(b, controller, following))
	}
	yet := map[ID]bool{}
	for _, f := range following {
		yet[f.Node] = true
	}
	for _, v := range b.nodes {
		switch {
		case v.Controller, yet[v.ID]:
		case v.Settling:
			parts = append(parts, v.Name+" is back online and takes new work again shortly.")
		case v.Standing == Reconnecting:
			parts = append(parts, v.Name+" is reconnecting.")
		case v.Standing == Offline, v.Standing == LapsedNode:
			parts = append(parts, v.Name+" is offline.")
		case v.Standing == MismatchedNode:
			parts = append(parts, v.Name+" runs another version.")
		case v.Standing == InStep:
		}
	}
	if covered := b.covering(); covered != 0 {
		parts = append(parts, controller+" is "+doingAll(covered)+" in "+placeOf(b, covered)+" place.")
	}
	for i, v := range b.nodes {
		var draining, writingOff []role.Name
		for _, r := range role.Names() {
			switch b.states[i][r] {
			case Draining:
				draining = append(draining, r)
			case WritingOff:
				writingOff = append(writingOff, r)
			case Keeping:
				parts = append(parts, keepingWords(v))
			case NoState, Holding, Away, Lapsed, Covering:
			}
		}
		if len(draining) > 0 {
			parts = append(parts, v.Name+" is finishing its "+labels(draining)+" work.")
		}
		if len(writingOff) > 0 {
			parts = append(parts, "SlipStream is giving up "+v.Name+"'s "+labels(writingOff)+" work.")
		}
	}
	switch {
	case len(parts) > 0:
		return strings.Join(parts, " ")
	case len(b.nodes) == 1:
		return controller + " is the only Node."
	case len(b.nodes) == 2:
		return "Both Nodes are online."
	}
	return "All " + strconv.Itoa(len(b.nodes)) + " Nodes are online."
}

// followingWords is the lead while Nodes are yet to connect after a
// Controller change: how many Workers have, and which redirector to keep
// running until the rest do.
func followingWords(b *Board, controller string, following []Following) string {
	workers := len(b.nodes) - 1
	connected := workers - len(following)
	have := "have"
	if connected == 1 {
		have = "has"
	}
	words := []string{fmt.Sprintf("%s is the Controller. %d of %d Workers %s connected to it.", controller, connected, workers, have)}
	var redirectors []ID
	yet := map[ID][]string{}
	for _, f := range following {
		if _, ok := yet[f.Redirector]; !ok {
			redirectors = append(redirectors, f.Redirector)
		}
		v, _ := b.Node(f.Node)
		yet[f.Redirector] = append(yet[f.Redirector], v.Name)
	}
	for _, r := range redirectors {
		by, _ := b.Node(r)
		connects := " connects."
		if len(yet[r]) > 1 {
			connects = " connect."
		}
		words = append(words, "Keep "+by.Name+" running until "+and(yet[r])+connects)
	}
	return strings.Join(words, " ")
}

// placeOf is "its" when the Roles the Controller covers belong to one
// Node, else "their".
func placeOf(b *Board, covered role.Set) string {
	var holder ID
	for i, v := range b.nodes {
		for _, r := range covered.Names() {
			if st := b.states[i][r]; st != Holding && st != Lapsed {
				continue
			}
			if !holder.IsZero() && holder != v.ID {
				return "their"
			}
			holder = v.ID
		}
	}
	return "its"
}

func doingAll(set role.Set) string {
	var out []string
	for _, r := range set.Names() {
		out = append(out, doing(r))
	}
	return and(out)
}

func labels(rs []role.Name) string {
	out := make([]string, len(rs))
	for i, r := range rs {
		out[i] = r.Label()
	}
	return and(out)
}

func and(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " and " + words[len(words)-1]
}

// doing is what a holder of r is doing, from its purpose: "searches"
// becomes "searching", "stores the library" "storing the library".
func doing(r role.Name) string {
	verb, rest, _ := strings.Cut(r.Purpose(), " ")
	switch {
	case strings.HasSuffix(verb, "ches"), strings.HasSuffix(verb, "shes"):
		verb = strings.TrimSuffix(verb, "es")
	default:
		verb = strings.TrimSuffix(verb, "s")
	}
	verb = strings.TrimSuffix(verb, "e")
	if rest != "" {
		rest = " " + rest
	}
	return verb + "ing" + rest
}
