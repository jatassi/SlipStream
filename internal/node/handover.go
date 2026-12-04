package node

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/backoff"
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodesystem"
	"github.com/jatassi/slipstream/internal/pairing"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	tv1 "github.com/jatassi/slipstream/internal/pb/slipstream/transfer/v1"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/updates"
)

// resumeHandover applies the Restarted row of the record and does its file
// work, before library.db opens. It leaves the start in n.handoverStart and
// the record after the resume in n.handoverOp, nil once it finished.
func (n *Node) resumeHandover(d lifecycle.Dir, op *lifecycle.Handover) error {
	worker, err := pairing.IsWorker(d.Path)
	if err != nil {
		return refusedRecord(fmt.Errorf("read the claim: %w", err))
	}
	st := handover.StartOf(op, worker)
	n.handoverStart = st
	step := handover.Step{Side: "receiver"}
	if op.Send != nil {
		step.Side, step.Stage = "sender", string(op.Send.Stage)
	} else {
		step.Stage = string(op.Receive.Stage)
	}
	work := n.resumeWork(d, op)[st.Resume]
	if len(work) == 0 {
		step.Do = string(lifecycle.SendRestarted)
		if err := n.env.Test.beforeHandoverStep(step); err != nil {
			return err
		}
		n.handoverOp, err = restarted(d, op, st)
		return err
	}
	for _, w := range work {
		step.Do = w.name
		if err := n.env.Test.beforeHandoverStep(step); err != nil {
			return err
		}
		if err := w.do(); err != nil {
			return fmt.Errorf("resume the Controller change at %s: %w", w.name, err)
		}
	}
	if st.Resume == handover.ResumeSwap {
		n.handoverOp = op
	}
	return nil
}

type fileStep struct {
	name string
	do   func() error
}

// resumeWork is each Resume's file steps in order, each read from what
// exists, so a crash repeats it.
func (n *Node) resumeWork(d lifecycle.Dir, op *lifecycle.Handover) map[handover.Resume][]fileStep {
	retry := d.Retry
	none := func(string) error { return nil }
	leftovers := fileStep{"leftovers", d.Leftovers}
	finish := fileStep{"finish", d.Finish}
	wipe := fileStep{"wipe", func() error { return d.Wipe(none) }}
	return map[handover.Resume][]fileStep{
		handover.ResumeStepDown: {
			{"pairing", func() error { return stepDown(d.Path, op) }},
			wipe,
			{"snapshot", func() error { return atomicfile.Remove(filepath.Join(d.Path, backups.SnapshotFile), retry) }},
			{"artwork", func() error {
				return atomicfile.Retried(retry, func() error { return os.RemoveAll(n.env.DataDir.ArtworkDir()) })
			}},
			finish,
		},
		handover.ResumeLeftovers: {leftovers, finish},
		handover.ResumeSwap: {
			{"swap", func() error { return d.Swap(func(lifecycle.Step) error { return nil }) }},
			{"aside-pairing", d.AsidePairing},
		},
		handover.ResumeDropAside: {{"drop-aside", d.DropAsidePairing}, finish},
		handover.ResumeSwapBack:  {wipe, {"restore-pairing", d.RestorePairing}, leftovers, {"aside", d.Aside}, finish},
	}
}

// restarted writes the stage the Restarted row names when it differs. A
// copy a restart cut short ends aborted as crashed.
func restarted(d lifecycle.Dir, op *lifecycle.Handover, st handover.Start) (*lifecycle.Handover, error) {
	if op.Send == nil || st.Send == op.Send.Stage {
		return op, nil
	}
	next, snd := *op, *op.Send
	snd.Stage = st.Send
	if st.Send == lifecycle.SendAborted {
		snd.Reason = lifecycle.ReasonCrashed
	}
	next.Send, next.At = &snd, time.Now()
	if err := d.Advance(&next); err != nil {
		return nil, fmt.Errorf("write the Controller change record at %s: %w", st.Send, err)
	}
	return &next, nil
}

// stepDown writes home's pairing.json as a Worker of the record's peer,
// redirecting the Nodes home committed.
func stepDown(dataDir string, op *lifecycle.Handover) error {
	self, err := storage.ParseUUID(op.Send.Self)
	if err != nil {
		return fmt.Errorf("read this Node's id: %w", err)
	}
	peer, err := peerTarget(op.Peer)
	if err != nil {
		return err
	}
	c := op.Send.Commit
	red := pairing.Redirecting{HandoverID: op.ID, Notice: link.Redirect{Notice: c.Notice, Signature: c.Signature}}
	for _, e := range c.Entries {
		id, err := storage.ParseUUID(e.NodeID)
		if err != nil {
			return fmt.Errorf("read a following Node's id: %w", err)
		}
		key, err := link.KeyFromBytes(e.Key)
		if err != nil {
			return fmt.Errorf("read a following Node's key: %w", err)
		}
		dial, err := addressesOf(e.Dial)
		if err != nil {
			return err
		}
		red.Entries = append(red.Entries, pairing.Entry{NodeID: role.NodeID{UUID: id}, Key: key, Dial: dial})
	}
	return pairing.WriteStepDown(dataDir, pairing.StepDown{
		Self: role.NodeID{UUID: self}, Controller: peer, Name: op.Peer.Name,
		Generation: c.Generation, Redirecting: red, PairedAt: op.At,
	})
}

func peerTarget(p lifecycle.Peer) (link.Target, error) {
	key, err := link.KeyFromBytes(p.Key)
	if err != nil {
		return link.Target{}, fmt.Errorf("read the other Node's key: %w", err)
	}
	addrs, err := addressesOf(p.Addresses)
	return link.Target{Key: key, Addresses: addrs}, err
}

func peerID(p lifecycle.Peer) (role.NodeID, error) {
	id, err := storage.ParseUUID(p.NodeID)
	if err != nil {
		return role.NodeID{}, fmt.Errorf("read the other Node's id: %w", err)
	}
	return role.NodeID{UUID: id}, nil
}

// addressesOf is a record's addresses, zero for none.
func addressesOf(in []string) (link.Addresses, error) {
	if len(in) == 0 {
		return link.Addresses{}, nil
	}
	list := make([]netip.AddrPort, 0, len(in))
	for _, a := range in {
		ap, err := netip.ParseAddrPort(a)
		if err != nil {
			return link.Addresses{}, fmt.Errorf("read an address of the other Node: %w", err)
		}
		list = append(list, ap)
	}
	return link.ParseAddresses(list)
}

// startPaused is the half of home or nas while the change is paused: the
// record's peer is the only key the link admits and the only Controller
// the handover services answer, and the holder settles on its cached
// intents with no Controller to reach.
func (n *Node) startPaused(ctx context.Context, op *lifecycle.Handover) error {
	lib, err := n.openLibrary(ctx)
	if err != nil {
		return err
	}
	self, err := n.selfIn(ctx, lib)
	if err != nil {
		return err
	}
	peer, err := peerTarget(op.Peer)
	if err != nil {
		return err
	}
	peerNode, err := peerID(op.Peer)
	if err != nil {
		return err
	}
	n.mediaLink = n.newMediaLink()
	holding, local, copier, err := n.startHolding(ctx, self, role.Detached(), rpc.Detached(n.key.Public()), nil, nil, nil)
	if err != nil {
		return err
	}
	dispatch := rpc.NewDispatch(n.link, n.key.Public(), peer.Key, holding.Holds)
	cluster := rpc.NewCluster(dispatch, handover.OneRow{ID: peerNode, Peer: peer.Key})
	cfg := n.handoverConfig(self, dispatch, cluster)
	cfg.Gather = handover.Gatherers{
		Members:    func(ctx context.Context) ([]handover.Member, error) { return frozenMembers(ctx, lib.db) },
		Generation: func(ctx context.Context) (uint64, error) { return generationIn(ctx, lib.db) },
	}
	cfg.Snapshot = func(ctx context.Context, ship func(context.Context, backups.Shipment) error) (backups.Entry, error) {
		return n.backups.TakeHandover(ctx, lib.db, lib.keys, ship)
	}
	svc := handover.New(cfg)
	handoverv1connect.HandoverService.Mount(dispatch, svc.Node())
	handoverv1connect.HandoverPeerService.Mount(cluster, svc.Peer())
	n.lockstep.Handle("/", dispatch)
	n.setHalf(&half{self: self, peers: handover.PausedTrust{Peer: peer.Key}, dispatch: dispatch, holding: holding, cluster: cluster, copier: copier, handover: svc})
	n.link.Keep(peer)
	switch n.handoverStart.Run {
	case handover.RunSender:
		n.claimed.Go("handover", svc.Sender(op).Run)
	case handover.RunReceiver:
		n.claimed.Go("handover", svc.Receiver(op).Run)
	case handover.RunNone, handover.RunStaged, handover.RunRelease:
	}
	n.env.Test.started(Half{Link: n.link, Dispatch: dispatch, Local: local, Library: lib.db, Cluster: cluster, Hub: n.hub, Updating: n.updating, Handover: svc})
	return nil
}

// handoverConfig is what every half's S50 (Handover) service shares.
// Peers reach the record's peer or the roster through cluster, which is
// nil on a Worker, and the Controller through dispatch.
func (n *Node) handoverConfig(self role.NodeID, dispatch *rpc.Dispatch, cluster *rpc.Cluster) handover.Config {
	dataDir := n.env.DataDir.Path()
	t := n.cfg.Timings
	cfg := handover.Config{
		Dir:     n.lifecycleDir(),
		DataDir: dataDir,
		Self:    self,
		Key:     n.key.Public(),
		Sign:    func(nt link.Notice) link.Redirect { return link.SignNotice(n.key, nt) },
		Link:    n.link,
		Restart: n.Restart,
		Clock:   time.Now,
		Rand:    rand.Reader,
		Timings: t.Handover,
		Redial: func(i int) time.Duration {
			return backoff.Delay(t.Link.RedialMin, t.Link.RedialMax, i, n.handoverRand)
		},
		Version:   n.env.Version,
		Before:    n.env.Test.BeforeHandoverStep,
		Log:       n.rootLog.With("subsystem", "handover"),
		Folder:    n.env.DataDir.Resolve(n.cfg.Backups.Folder),
		Params:    archive.Params{ScryptLog: t.Backups.Scrypt, ZstdWindow: t.Backups.ZstdWindow},
		Handshake: t.Link.Handshake,
		Stage: func(ctx context.Context, r io.Reader, pass archive.Passphrase) (archive.Opened, error) {
			free, err := n.dataDirFree(ctx)
			if err != nil {
				return archive.Opened{}, err
			}
			return backups.StageStream(ctx, r, pass, backups.StageConfig{
				Dir: dataDir, Retry: t.Backups.WindowsRetry, Schemas: n.librarySchemas(),
				Limits: archive.Limits{Library: free, ZstdWindow: t.Backups.ZstdWindow, ZstdMemory: t.Backups.ZstdMemory},
			})
		},
		Checks: handover.Checks{
			Free:   n.dataDirFree,
			Record: func() (string, error) { return recordName(n.lifecycleDir()) },
			Certificate: func(_ context.Context, cert, key, name string) error {
				_, err := certificates.CheckFiles(cert, key, name, time.Now())
				return err
			},
			Mail: func(ctx context.Context, host string, port uint16, security string) error {
				s := mail.SMTP{Server: mail.Server{Host: host, Port: port, Security: mail.Security(security)}, Timings: n.cfg.Timings.Mail, Dial: n.env.Net.DialContext}
				return s.Reach(ctx)
			},
			Zone: n.zone,
		},
		Write: n.handoverWrite,
		Index: func(home backups.HandoverHome) error {
			l, err := backups.ReadStagedIndex(dataDir)
			if err != nil {
				return err
			}
			l = backups.HandoverIndex(l, home, self, n.env.DataDir.Resolve(n.cfg.Backups.Folder))
			return backups.WriteStagedIndex(dataDir, l, t.Backups.WindowsRetry)
		},
		Peers: handover.Peers{
			Peer: func() handoverv1connect.HandoverPeerServiceClient {
				return handoverv1connect.HandoverPeerService.Call(dispatch)
			},
		},
	}
	if cluster != nil {
		cfg.Peers.Node = func(id role.NodeID) handoverv1connect.HandoverServiceClient {
			return handoverv1connect.HandoverService.On(cluster, id)
		}
	}
	return cfg
}

func (n *Node) dataDirFree(ctx context.Context) (int64, error) {
	v, err := n.store.Volume(ctx, n.env.DataDir.Path())
	return v.Free, err
}

// recordName is the op lifecycle.json names, "" for none.
func recordName(d lifecycle.Dir) (string, error) {
	op, ok, err := d.Read()
	if err != nil || !ok {
		return "", err
	}
	switch op.(type) {
	case *lifecycle.Restore:
		return "restore", nil
	case *lifecycle.Update:
		return "update", nil
	case *lifecycle.Wipe:
		return "wipe", nil
	case *lifecycle.Handover:
		return "handover", nil
	}
	return "", fmt.Errorf("a lifecycle record of %T", op)
}

// selfIn is this Node's id in lib, found by its key.
func (n *Node) selfIn(ctx context.Context, lib *libraryDB) (role.NodeID, error) {
	var named []nodes.Named
	err := lib.db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		named, err = nodes.Names(ctx, r)
		return err
	})
	if err != nil {
		return role.NodeID{}, err
	}
	key := n.key.Public()
	i := slices.IndexFunc(named, func(m nodes.Named) bool { return m.Key == key })
	if i < 0 {
		return role.NodeID{}, errors.New("the library has no row for this Node's key")
	}
	return named[i].ID, nil
}

// frozenMembers is every live Node in the paused library, as the redirect
// set reads it.
func frozenMembers(ctx context.Context, db *storage.DB[storage.Library]) ([]handover.Member, error) {
	var peers map[nodes.ID]nodes.Peer
	err := db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		peers, err = nodes.PeersIn(ctx, r)
		return err
	})
	if err != nil {
		return nil, err
	}
	out := make([]handover.Member, 0, len(peers))
	for id, p := range peers {
		if p.Removed {
			continue
		}
		addrs, err := addressesOf(p.Addresses)
		if err != nil {
			return nil, err
		}
		dial, err := addressesOf(p.Dial)
		if err != nil {
			return nil, err
		}
		out = append(out, handover.Member{ID: id, Name: p.Name, Key: p.Key, Address: addrs, Dial: dial})
	}
	return out, nil
}

func generationIn(ctx context.Context, db *storage.DB[storage.Library]) (gen uint64, err error) {
	err = db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		gen, _, err = nodes.ReadStamp(ctx, r)
		return err
	})
	return gen, err
}

func stampIn(ctx context.Context, db *storage.DB[storage.Library]) (s handover.Stamp, err error) {
	err = db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		_, st, err := nodes.ReadStamp(ctx, r)
		s = handover.Stamp{ID: st.HandoverID, Outcome: handover.Outcome(st.Outcome)}
		return err
	})
	return s, err
}

// handoverWrite is the Handover Write on paused nas, once by the stamp:
// the nodes tables and every Media Server fallback to untested.
func (n *Node) handoverWrite(ctx context.Context, op *lifecycle.Handover) error {
	lib := n.lib.Load()
	self, err := n.selfIn(ctx, lib)
	if err != nil {
		return err
	}
	home, err := peerID(op.Peer)
	if err != nil {
		return err
	}
	r := op.Receive
	f := nodes.HandoverFacts{ID: op.ID, Generation: r.Generation, Self: self, Redirector: home, By: r.By, TimeZone: r.TimeZone}
	for _, e := range r.Entries {
		id, err := storage.ParseUUID(e.NodeID)
		if err != nil {
			return fmt.Errorf("read a following Node's id: %w", err)
		}
		f.Following = append(f.Following, nodes.ID{UUID: id})
	}
	return lib.db.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		wrote, err := nodes.HandoverWrite(ctx, tx, f)
		if err != nil || !wrote {
			return err
		}
		return mediaservers.ResetFallbacks(ctx, tx)
	})
}

// controlHandover is the running Controller's S50 (Handover) service: the
// preview's and Start's reads, the following pushes, and the stamp that
// says this Controller runs the library.
type controlHandover struct {
	n        *Node
	lib      *libraryDB
	side     *nodes.Service
	systems  *nodesystem.Nodes
	cluster  *rpc.Cluster
	dispatch *rpc.Dispatch
	reach    *reachability.Reachability
	servers  *mediaservers.MediaServers
	kept     *backups.Backups
	upgrader *updates.Updates
	certs    *certificates.Certificates
	owed     *owedLists
	// history records the change's rows, registered before the catalog
	// seals.
	history entry.Recorder
}

func (c controlHandover) service() *handover.Service {
	cfg := c.n.handoverConfig(c.side.Self(), c.dispatch, c.cluster)
	cfg.Gather = c.gatherers()
	cfg.Release = c.releaseWrite
	cfg.Stamp = func(ctx context.Context) (handover.Stamp, error) { return stampIn(ctx, c.lib.db) }
	return handover.New(cfg)
}

// releaseWrite is home's abort Write: the stamp (id, failed) and its
// History row, once.
func (c controlHandover) releaseWrite(ctx context.Context, op *lifecycle.Handover) error {
	return c.lib.db.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return releaseIn(ctx, tx, c.history, op)
	})
}

func (c controlHandover) gatherers() handover.Gatherers {
	db := c.lib.db
	return handover.Gatherers{
		Members:     c.members,
		Record:      func() (string, error) { return recordName(c.n.lifecycleDir()) },
		Reconciling: c.reconciling,
		Check:       c.check,
		Estimate:    db.Estimate,
		PairRate:    c.pairRate,
		Reach:       c.reachable,
		Following:   c.following,
		Destinations: func(_ context.Context, target role.NodeID) (bool, error) {
			l := c.kept.Ledger()
			active := l.Active()
			return len(active) > 0 && !slices.ContainsFunc(active, func(d backups.Destination) bool { return d.Node != target }), nil
		},
		Rollback: func(ctx context.Context) (string, bool, error) {
			v, err := c.upgrader.View(ctx)
			if err != nil || v.Back == nil {
				return "", false, err
			}
			return v.Back.String(), true, nil
		},
		Zone: func() (bool, *time.Location) {
			if z := c.side.Zone(); z != nil {
				return true, z
			}
			return false, c.n.zone()
		},
		MediaServers: c.mediaServers,
		ViaPairs:     c.viaPairs,
		Certificate: func(ctx context.Context) (handover.CertificateSource, error) {
			v, err := c.certs.View(ctx)
			s := v.Settings
			return handover.CertificateSource{OwnFiles: s.Source == certificates.Files, Cert: s.CertFile, Key: s.KeyFile, Name: s.Name}, err
		},
		RelayUI: func() bool {
			return slices.ContainsFunc(c.side.Serving(role.Relaying), func(id role.NodeID) bool {
				return len(c.reach.RoutesThrough(id)) > 0
			})
		},
		Generation:    func(ctx context.Context) (uint64, error) { return generationIn(ctx, db) },
		DropFollowing: c.side.DropFollowing,
	}
}

func (c controlHandover) members(ctx context.Context) ([]handover.Member, error) {
	list, err := c.side.List(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]handover.Member, 0, len(list))
	for _, nd := range list {
		m := handover.Member{ID: nd.ID, Name: nd.Name, Key: nd.Key, Address: nd.Addresses, Standing: handover.StandingOffline}
		switch {
		case nd.Link == nodes.Mismatched || nd.Standing == nodes.MismatchedNode:
			m.Standing = handover.StandingMismatched
		case nd.Link == nodes.Up || nd.Link == nodes.Local:
			m.Standing = handover.StandingLive
		}
		if nd.Build != nil {
			m.Version = nd.Build.Version
		}
		m.Serving = slices.ContainsFunc(nd.Roles, func(r nodes.RoleView) bool { return r.Role == role.Serving })
		if len(nd.Dial.ControllerDials) > 0 {
			if m.Dial, err = link.ParseAddresses(nd.Dial.ControllerDials); err != nil {
				return nil, err
			}
		}
		out = append(out, m)
	}
	return out, nil
}

func (c controlHandover) reconciling(ctx context.Context) (handover.ReconcileState, error) {
	if c.n.superseded() {
		return handover.Superseded, nil
	}
	var blocked bool
	err := c.lib.db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		blocked, err = reconciling.Blocked(ctx, r)
		return err
	})
	if blocked {
		return handover.Reconciling, err
	}
	return handover.NotReconciling, err
}

// check calls Check on target, with the certificate files to try when the
// certificate comes from the Admin's own files, and the mail server to dial
// while mail is set up.
func (c controlHandover) check(ctx context.Context, target role.NodeID, probeOffset int64) (*handoverv1.CheckResponse, error) {
	req := &handoverv1.CheckRequest{ProbeOffset: probeOffset}
	if probeOffset == 0 {
		v, err := c.certs.View(ctx)
		if err != nil {
			return nil, err
		}
		if s := v.Settings; s.Source == certificates.Files {
			req.Certificate = &handoverv1.CertificatePaths{Cert: s.CertFile, Key: s.KeyFile, Name: s.Name}
		}
		m, err := c.lib.mail.Settings(ctx)
		if err != nil {
			return nil, err
		}
		if m.Host != "" {
			req.Mail = &handoverv1.MailServer{Host: m.Host, Port: uint32(m.Port), Security: string(m.Security)}
		}
	}
	return handoverv1connect.HandoverService.On(c.cluster, target).Check(ctx, req)
}

func (c controlHandover) pairRate(ctx context.Context, a, b role.NodeID) (float64, bool) {
	var rates map[[2]role.NodeID]float64
	err := c.lib.db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		rates, err = transfers.Rates(ctx, r)
		return err
	})
	rate := rates[[2]role.NodeID{a, b}]
	return rate, err == nil && rate > 0
}

// reachable is whether from connects to any of to's addresses within
// timings.nodes.reach, as the Nodes reach test bounds each of its own.
func (c controlHandover) reachable(ctx context.Context, from role.NodeID, to link.Addresses) bool {
	ctx, cancel := context.WithTimeout(ctx, c.n.cfg.Timings.Nodes.Reach)
	defer cancel()
	for _, a := range to.All() {
		r, err := c.systems.Reach(ctx, from, nodesystem.Target{Host: a.Addr().String(), Port: a.Port()})
		if err == nil && r.OK {
			return true
		}
	}
	return false
}

func (c controlHandover) following(ctx context.Context) ([]handover.Straggler, error) {
	var rows []nodes.Following
	err := c.lib.db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		rows, err = nodes.ListFollowing(ctx, r)
		return err
	})
	out := make([]handover.Straggler, 0, len(rows))
	for _, f := range rows {
		out = append(out, handover.Straggler{ID: f.Node, Redirector: f.Redirector, Name: c.side.Name(f.Node)})
	}
	return out, err
}

// mediaServers names each Media Server the Controller reaches itself, or
// can't reach without its Node: the change resets both to untested.
func (c controlHandover) mediaServers(ctx context.Context) ([]string, error) {
	list, err := c.servers.Service().List(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, s := range list {
		if s.Fallback == "available" || s.Fallback == "none" {
			out = append(out, s.Name)
		}
	}
	return out, nil
}

// viaPairs is each pair of Nodes, neither of them target, whose last
// Transfer went through the Node link, with how many directions did.
func (c controlHandover) viaPairs(ctx context.Context, target role.NodeID) ([]handover.PairFact, error) {
	var routes map[[2]role.NodeID]transfers.Pair
	err := c.lib.db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		routes, err = transfers.Routes(ctx, r)
		return err
	})
	if err != nil {
		return nil, err
	}
	counts := map[[2]string]int{}
	var order [][2]string
	for pair, p := range routes {
		if p.Route != tv1.Route_ROUTE_NODE_LINK || pair[0] == target || pair[1] == target {
			continue
		}
		names := [2]string{c.side.Name(pair[0]), c.side.Name(pair[1])}
		slices.Sort(names[:])
		if counts[names] == 0 {
			order = append(order, names)
		}
		counts[names]++
	}
	slices.SortFunc(order, func(a, b [2]string) int { return slices.Compare(a[:], b[:]) })
	out := make([]handover.PairFact, 0, len(order))
	for _, names := range order {
		out = append(out, handover.PairFact{A: names[0], B: names[1], Count: counts[names]})
	}
	return out, nil
}

// run starts the running Controller's change work: the at-start following
// pushes, the owed lists, and the Release a start after an abort runs.
func (c controlHandover) run(moving *handover.Service) {
	n := c.n
	n.claimed.Go("controller change followers", moving.Followers().Run)
	n.claimed.Go("controller change following", c.runFollowing)
	if n.handoverStart.Run != handover.RunRelease {
		return
	}
	released := moving.Released(n.handoverOp)
	n.claimed.Go("controller change release", func(ctx context.Context) error {
		if err := released.Run(ctx); err != nil {
			return err
		}
		return released.Announce(ctx)
	})
}

// owedLists is the newest following list owed to each redirector, kept
// until a push of it lands: nas's Workers can connect before home does,
// and home hears the list once its own session is Live.
type owedLists struct {
	mu    sync.Mutex
	lists map[nodes.ID][]nodes.ID
	kick  chan struct{}
}

func newOwedLists() *owedLists {
	return &owedLists{lists: map[nodes.ID][]nodes.ID{}, kick: make(chan struct{}, 1)}
}

// pushFollowing owes redirector the Nodes it still redirects after a
// Write changed its list.
func (c controlHandover) pushFollowing(redirector nodes.ID, remaining []nodes.ID) {
	c.owed.mu.Lock()
	c.owed.lists[redirector] = remaining
	c.owed.mu.Unlock()
	select {
	case c.owed.kick <- struct{}{}:
	default:
	}
}

// runFollowing pushes each owed list, with the last change's id, at each
// new list and each Live session, until it lands.
func (c controlHandover) runFollowing(ctx context.Context) error {
	changes := c.n.link.Subscribe(ctx)
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-c.owed.kick:
		case ch, open := <-changes:
			if !open {
				return nil
			}
			if _, live := ch.State.(link.Live); !live {
				continue
			}
		}
		c.owed.mu.Lock()
		lists := maps.Clone(c.owed.lists)
		c.owed.mu.Unlock()
		for redirector, remaining := range lists {
			if !c.sendFollowing(ctx, redirector, remaining) {
				continue
			}
			c.owed.mu.Lock()
			if slices.Equal(c.owed.lists[redirector], remaining) {
				delete(c.owed.lists, redirector)
			}
			c.owed.mu.Unlock()
		}
	}
}

func (c controlHandover) sendFollowing(ctx context.Context, redirector nodes.ID, remaining []nodes.ID) bool {
	ctx, cancel := context.WithTimeout(ctx, c.n.cfg.Timings.Link.Handshake)
	defer cancel()
	stamp, err := stampIn(ctx, c.lib.db)
	if err != nil {
		c.n.log.Warn("couldn't read the last Controller change", "err", err.Error())
		return false
	}
	req := &handoverv1.FollowingRequest{Id: stamp.ID}
	for _, id := range remaining {
		req.Remaining = append(req.Remaining, id.Bytes())
	}
	if _, err := handoverv1connect.HandoverService.On(c.cluster, redirector).Following(ctx, req); err != nil {
		c.n.log.Debug("the Node that was the Controller didn't receive the following list", "node", redirector, "err", err.Error())
		return false
	}
	return true
}
