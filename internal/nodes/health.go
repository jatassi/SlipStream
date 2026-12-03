package nodes

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/nodesystem"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

var HealthAbout = health.About{
	ID:     health.NodesID,
	Label:  "Nodes",
	Phrase: "Nodes",
	Events: []live.Event{ChangedEvent},
}

// UpdateStanding is NotUpdating, Updating, UpdateFailed or ManualUpdate.
type UpdateStanding interface{ standing() }

type (
	NotUpdating struct{}
	// Updating holds a Node's version item unsure while it converges.
	Updating struct{}
	// UpdateFailed is a Node that couldn't update to Version and is still
	// on Still.
	UpdateFailed struct{ Version, Still string }
	// ManualUpdate is a Docker Node still on Still, updated by pulling
	// Pull.
	ManualUpdate struct{ Version, Still, Pull string }
)

func (NotUpdating) standing()  {}
func (Updating) standing()     {}
func (UpdateFailed) standing() {}
func (ManualUpdate) standing() {}

// HealthSource answers what is wrong with the Nodes from the board, the
// probe verdicts kept from their facts and the results skipped from them,
// and re-runs a Node's probes for Check now. It stores nothing.
func (s *Service) HealthSource() health.Source {
	return health.Source{
		Answer: func(ctx context.Context) (health.Answer, error) {
			rejected, err := s.controls.Rejected(ctx)
			if err != nil {
				return health.Answer{}, err
			}
			fence, fenced, err := FenceIn(ctx, s.cfg.Library)
			if err != nil {
				return health.Answer{}, err
			}
			rows, err := ListFollowing(ctx, s.cfg.Library)
			if err != nil {
				return health.Answer{}, err
			}
			s.mu.Lock()
			probes := maps.Clone(s.probes)
			s.mu.Unlock()
			a := itemsOf(s.Board(), probes, rejected, s.cfg.Updating, s.cfg.RelayRoutes, rows)
			if fenced && fence.State == Unproven {
				a.Items = append(a.Items, unprovenItem(s.Board(), fence))
			}
			return a, nil
		},
		Check: s.healthCheck,
	}
}

// probeFixes is what to do about each reason a probe finds.
var probeFixes = map[role.ProbeReason]string{
	role.EngineNotListening:      "Check that no other program holds its torrent port, then Check now.",
	role.DownloadsNotWritable:    "Let SlipStream write to its downloads folder, then Check now.",
	role.DownloadsOnNetworkShare: "Move its downloads folder to a local disk, then Check now.",
	role.DataNotWritable:         "Let SlipStream write to its data folder, then Check now.",
	role.HTTPNotListening:        "Check that no other program holds its web port, then Check now.",
	role.FFmpegFails:             "Check that its ffmpeg path, if one is set, is a working ffmpeg, then Check now.",
	role.NoGPU:                   "Update its graphics driver, then Check now.",
	role.FFmpegTesting:           "Wait a minute, then Check now.",
	role.PortTaken:               "Stop that program or move it to another port, then Check now.",
	role.UserService:             "Install SlipStream from the deb or rpm package, then Check now.",
	role.DockerBridge:            "Start the container with --network host, then Check now.",
}

// itemsOf is the Nodes category's answer on b: a Node lapsed or on another
// version fails, unless it is updating, which is unsure; a Node waiting to be adopted warns, linked to Reconciling;
// a probe that fails or is weak for a Role the Node holds
// fails or warns; results skipped from a Node and the Controller covering a
// Role warn. A Node away inside its grace, and a probe whose verdict isn't
// in since the Controller started, is unsure, so a blip or a restart
// neither raises nor clears. A Node yet to connect after a Controller
// change warns under its own key in place of its standing.
func itemsOf(b *Board, probes map[ID][]role.ProbeResult, rejected map[ID]role.Rejected, updating func(ID) UpdateStanding, relayRoutes func(ID) int, following []Following) health.Answer {
	var a health.Answer
	redirector := map[ID]ID{}
	for _, f := range following {
		redirector[f.Node] = f.Redirector
	}
	for i, v := range b.nodes {
		key := health.KeyOf(v.ID.String())
		switch by, followed := redirector[v.ID]; {
		case followed:
			a.Items = append(a.Items, followingItem(b, v, by))
		case v.Standing == InStep:
		case v.Standing == Reconnecting, v.Standing == Offline:
			a.Unsure = append(a.Unsure, health.Unsure{Key: key, Says: health.Says{Subject: v.Name, Text: awayWords(v)}})
		case v.Standing == LapsedNode:
			a.Items = append(a.Items, lapsedItem(b, v, relayRoutes))
		case v.Standing == MismatchedNode:
			switch u := updating(v.ID).(type) {
			case NotUpdating:
				a.Items = append(a.Items, nodeItem(v, v.Name+" runs another version of SlipStream. Update it to the Controller's version.", "Since"))
			case Updating:
				a.Unsure = append(a.Unsure, health.Unsure{Key: key, Says: health.Says{Subject: v.Name, Text: v.Name + " is updating to the Controller's version."}})
			case UpdateFailed:
				a.Items = append(a.Items, nodeItem(v, v.Name+" couldn't update to "+u.Version+" and is still on "+u.Still+". It starts no new work until it updates. Retry it in Settings > Updates.", "Since"))
			case ManualUpdate:
				a.Items = append(a.Items, nodeItem(v, v.Name+" is still on "+u.Still+". Pull "+u.Pull+" on it and recreate the container.", "Since"))
			}
		}
		if v.Pending {
			a.Items = append(a.Items, pendingItem(v))
		}
		if r, ok := rejected[v.ID]; ok {
			a.Items = append(a.Items, rejectedItem(v, r))
		}
		for _, p := range role.Probes() {
			roles := probing(b, i, p)
			if len(roles) == 0 {
				continue
			}
			pk := health.KeyOf(v.ID.String(), string(p))
			subject := labels(roles) + " on " + v.Name
			verdict, ok := verdictOf(probes[v.ID], p)
			switch {
			case v.Standing != InStep:
				a.Unsure = append(a.Unsure, health.Unsure{Key: pk, Says: health.Says{Subject: subject, Text: awayWords(v) + " SlipStream checks " + labels(roles) + " on it again once it's back."}})
			case !ok:
				a.Unsure = append(a.Unsure, health.Unsure{Key: pk, Says: health.Says{Subject: subject, Text: v.Name + " hasn't sent its check results since SlipStream started."}})
			case verdict.Reason == role.FFmpegTesting:
				a.Unsure = append(a.Unsure, health.Unsure{Key: pk, Says: health.Says{Subject: subject, Text: v.Name + " hasn't finished its first ffmpeg test run."}})
			case verdict.Reason == role.EngineNotListening, verdict.Reason == role.NoGPU:
				// Download Clients reports a listener that can't bind, beside the
				// port it is set to. A Node with no usable graphics card converts
				// on its processor.
			case verdict.Fit == role.Fails:
				a.Items = append(a.Items, probeItem(pk, health.Fail, subject, fmt.Sprintf("%s can't run on %s.", labels(roles), v.Name), verdict))
			case verdict.Fit == role.Weak:
				a.Items = append(a.Items, probeItem(pk, health.Warn, subject, fmt.Sprintf("%s may run poorly on %s.", labels(roles), v.Name), verdict))
			}
		}
	}
	a.Items = append(a.Items, coveringItems(b)...)
	return a
}

// followingItem is a Node yet to connect to this Controller after a
// change, which can find it only through redirector.
func followingItem(b *Board, v NodeView, redirector ID) health.Item {
	by, _ := b.Node(redirector)
	var controller string
	for _, n := range b.nodes {
		if n.Controller {
			controller = n.Name
		}
	}
	text := v.Name + " hasn't connected to " + controller + " since " + controller + " became the Controller. Start " + v.Name + " while " + by.Name + " is running."
	if by.Standing == Offline || by.Standing == LapsedNode {
		text = v.Name + " can find " + controller + " only through " + by.Name + ", and " + by.Name + " is offline. Start " + by.Name + ", or add " + v.Name + " again with a Join Code."
	}
	return health.Item{Key: health.KeyOf(v.ID.String()), Level: health.Warn, Says: health.Says{
		Subject: v.Name,
		Text:    text,
		Action:  health.LinkAction("/nodes/"+v.ID.String(), "Open "+v.Name),
	}}
}

func nodeItem(v NodeView, text, since string) health.Item {
	return health.Item{Key: health.KeyOf(v.ID.String()), Level: health.Fail, Says: health.Says{
		Subject: v.Name,
		Text:    text,
		Detail:  []health.Fact{{Label: since, At: v.Since}},
		Action:  health.LinkAction("/nodes/"+v.ID.String(), "Open "+v.Name),
	}}
}

// lapsedItem is a lapsed Node's item. A Relay Node's names the routes
// that don't work without it and offers to replace it.
func lapsedItem(b *Board, v NodeView, relayRoutes func(ID) int) health.Item {
	text := v.Name + " has been offline for longer than the Offline grace"
	if !b.Who(role.Relaying).Holds(v.ID) {
		return nodeItem(v, text+". Start SlipStream on it, or remove it if you no longer use it.", "Offline since")
	}
	switch routes := relayRoutes(v.ID); routes {
	case 0:
	case 1:
		text += ", so 1 route through it doesn't work"
	default:
		text += fmt.Sprintf(", so %d routes through it don't work", routes)
	}
	it := nodeItem(v, text+". Start SlipStream on "+v.Name+", or replace it.", "Offline since")
	it.Action = health.LinkAction("/nodes/"+v.ID.String()+"/relay", "Replace relay")
	return it
}

func rejectedItem(v NodeView, r role.Rejected) health.Item {
	text := "SlipStream skipped a result " + v.Name + " sent because it couldn't apply it. Find the error in the Controller's log, fix its cause, then Check now."
	if r.Count > 1 {
		text = fmt.Sprintf("SlipStream skipped %d results %s sent because it couldn't apply them. Find the errors in the Controller's log, fix their cause, then Check now.", r.Count, v.Name)
	}
	return health.Item{Key: health.KeyOf(v.ID.String(), rejectedKey), Level: health.Warn, Says: health.Says{
		Subject: v.Name,
		Text:    text,
		Detail:  []health.Fact{{Label: "Last skipped", At: r.Last}},
		Action:  health.CheckAction(),
	}}
}

// pendingItem is a Node waiting to be adopted, linked to the Reconciling
// page that adopts it.
func pendingItem(v NodeView) health.Item {
	return health.Item{Key: health.KeyOf(v.ID.String(), pendingKey), Level: health.Warn, Says: health.Says{
		Subject: v.Name,
		Text:    keepingWords(v) + " Open Reconciling to see what's left to do.",
		Action:  health.LinkAction("/reconciling", "Open Reconciling"),
	}}
}

// pendingKey ends the key of a pending Node's item.
const pendingKey = "pending"

// unprovenItem is the Error a pinned Worker's claim with no proof of a
// restore raises: this Controller keeps running, and the Admin decides.
func unprovenItem(b *Board, f Fence) health.Item {
	v, _ := b.Node(f.ByNode)
	return health.Item{Key: health.KeyOf(v.ID.String(), unprovenKey), Level: health.Fail, Says: health.Says{
		Subject: v.Name + " is paired with another Controller",
		Text: v.Name + " now connects to a different Controller and doesn't accept this one. This Controller keeps running because " + v.Name +
			" sent no proof of a restore. If you restored a Backup on another machine, stop this Controller. If you didn't, remove " + v.Name + ".",
		Detail: []health.Fact{{Label: "Other Controller's key", Text: f.By.Fingerprint()}, {Label: "Since", At: f.At}},
		Action: health.LinkAction("/nodes/"+v.ID.String(), "Open "+v.Name),
	}}
}

// unprovenKey ends the key of the item an unproven claim raises.
const unprovenKey = "unproven"

// rejectedKey ends the key of a Node's skipped results item.
const rejectedKey = "rejected"

func probeItem(key health.Key, level health.Level, subject, verdict string, p role.ProbeResult) health.Item {
	return health.Item{Key: key, Level: level, Says: health.Says{
		Subject: subject,
		Text:    verdict + " " + p.Reason.Words() + " " + probeFixes[p.Reason],
		Detail:  []health.Fact{{Label: "Probed", At: p.At}},
		Action:  health.CheckAction(),
	}}
}

// coveringItems is a warning for each Role the Controller covers, naming
// the holders it covers for.
func coveringItems(b *Board) []health.Item {
	var controller NodeView
	for _, v := range b.nodes {
		if v.Controller {
			controller = v
		}
	}
	var out []health.Item
	for _, r := range b.covering().Names() {
		var holders []NodeView
		for _, v := range b.nodes {
			if !v.Controller && b.Who(r).Holds(v.ID) {
				holders = append(holders, v)
			}
		}
		names := make([]string, len(holders))
		for i, h := range holders {
			names[i] = h.Name
		}
		out = append(out, health.Item{Key: health.KeyOf("covering", string(r)), Level: health.Warn, Says: health.Says{
			Subject: r.Label() + " on " + controller.Name,
			Text: fmt.Sprintf("%s %s offline for longer than the Offline grace, so %s is %s in %s place. Bring %s back online, or give %s to another Node.",
				and(names), haveBeen(len(names)), controller.Name, doing(r), theirs(len(names)), and(names), r.Label()),
			Action: health.LinkAction("/nodes/"+holders[0].ID.String(), "Open "+holders[0].Name),
		}})
	}
	return out
}

// probing is the Roles the Node at i holds that p judges, in table order.
func probing(b *Board, i int, p role.Probe) []role.Name {
	var out []role.Name
	for _, r := range role.Names() {
		if r.Rule().Probe == p && b.Who(r).Holds(b.nodes[i].ID) {
			out = append(out, r)
		}
	}
	return out
}

func verdictOf(kept []role.ProbeResult, p role.Probe) (role.ProbeResult, bool) {
	for _, k := range kept {
		if k.Probe == p {
			return k, true
		}
	}
	return role.ProbeResult{}, false
}

// awayWords is why a Node that isn't in step can't be judged or reached.
func awayWords(v NodeView) string {
	switch v.Standing {
	case Reconnecting:
		return v.Name + " is reconnecting."
	case MismatchedNode:
		return v.Name + " runs another version of SlipStream."
	case InStep, Offline, LapsedNode:
	}
	return v.Name + " is offline."
}

// healthCheck re-runs the probes of the Node item names, or of every Node
// when item is "". A Node out of step is unreached. Check now on a Node's
// skipped results item also forgets them.
func (s *Service) healthCheck(ctx context.Context, item health.Key) ([]health.Unreached, error) {
	b := s.Board()
	views := b.nodes
	if item != "" {
		head, tail, _ := strings.Cut(string(item), ".")
		u, err := storage.ParseUUID(head)
		if err != nil {
			return nil, fmt.Errorf("item %s names no Node", item)
		}
		if tail == rejectedKey {
			if err := s.controls.ForgetRejected(ctx, ID{UUID: u}); err != nil {
				return nil, err
			}
		}
		v, ok := b.Node(ID{UUID: u})
		if !ok {
			return nil, nil
		}
		views = []NodeView{v}
	}
	var (
		mu        sync.Mutex
		unreached []health.Unreached
		errs      []error
		wg        sync.WaitGroup
	)
	for _, v := range views {
		wg.Go(func() {
			words, err := s.reprobe(ctx, v)
			mu.Lock()
			defer mu.Unlock()
			if words != "" {
				unreached = append(unreached, health.Unreached{Key: item, Words: words})
			}
			if err != nil {
				errs = append(errs, err)
			}
		})
	}
	wg.Wait()
	slices.SortFunc(unreached, func(a, b health.Unreached) int { return cmp.Compare(a.Words, b.Words) })
	return unreached, errors.Join(errs...)
}

// reprobe re-runs v's probes, answering why it couldn't instead when v is
// out of step.
func (s *Service) reprobe(ctx context.Context, v NodeView) (unreached string, err error) {
	if v.Standing != InStep {
		return awayWords(v), nil
	}
	err = s.Probe(ctx, v.ID)
	switch {
	case errors.Is(err, nodesystem.ErrOffline):
		return v.Name + " is offline.", nil
	case errors.Is(err, nodesystem.ErrMismatched):
		return v.Name + " runs another version of SlipStream.", nil
	case err != nil:
		return "", fmt.Errorf("probe %s: %w", v.Name, err)
	}
	return "", nil
}

func haveBeen(n int) string {
	if n == 1 {
		return "has been"
	}
	return "have been"
}

func theirs(n int) string {
	if n == 1 {
		return "its"
	}
	return "their"
}
