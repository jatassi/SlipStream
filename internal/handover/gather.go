package handover

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Gatherers is every read the preview and Start make on home's running
// Controller, filled at the composition root, so handover imports none of
// their packages.
type Gatherers struct {
	// Members is a narrow copy of nodes.Service.Board.
	Members func(ctx context.Context) ([]Member, error)
	// Record is this disk's lifecycle op name, "" when none.
	Record      func() (string, error)
	Reconciling func(ctx context.Context) (ReconcileState, error)
	Check       func(ctx context.Context, target role.NodeID, probeOffset int64) (*handoverv1.CheckResponse, error)
	// Estimate is storage.DB.Estimate of library.db.
	Estimate func(ctx context.Context) (int64, error)
	// PairRate is the transfers_pair EWMA in bytes a second.
	PairRate func(ctx context.Context, a, b role.NodeID) (float64, bool)
	Reach    func(ctx context.Context, from role.NodeID, to link.Addresses) bool
	// Following is nodes_following: an earlier change's stragglers.
	Following    func(ctx context.Context) ([]Straggler, error)
	Destinations func(ctx context.Context, target role.NodeID) (allOnTarget bool, err error)
	// Rollback is updates.Offer.
	Rollback func(ctx context.Context) (version string, offered bool, err error)
	Zone     func() (set bool, loc *time.Location)
	// MediaServers names the Media Servers whose fallback is available or
	// none.
	MediaServers func(ctx context.Context) ([]string, error)
	// ViaPairs is the pairs whose Transfers go through the Node link,
	// neither end target.
	ViaPairs    func(ctx context.Context, target role.NodeID) ([]PairFact, error)
	Certificate func(ctx context.Context) (CertificateSource, error)
	// RelayUI is reachability.RoutesThrough.
	RelayUI func() bool
	// Generation is nodes_generation, read frozen.
	Generation func(ctx context.Context) (uint64, error)
	// DropFollowing is nodes.DropFollowing: each affected redirector's
	// remaining list.
	DropFollowing func(ctx context.Context, ids []role.NodeID) (map[role.NodeID][]role.NodeID, error)
}

type Standing uint8

const (
	StandingLive Standing = iota + 1
	StandingOffline
	StandingMismatched
)

type ReconcileState uint8

const (
	NotReconciling ReconcileState = iota
	Reconciling
	Superseded
)

type Member struct {
	ID       role.NodeID
	Name     string
	Key      link.Key
	Standing Standing
	Version  string
	Serving  bool
	// Address is what the Node advertises.
	Address link.Addresses
	// Dial is its nodes_dial addresses.
	Dial link.Addresses
}

type Straggler struct {
	ID, Redirector role.NodeID
	Name           string
}

// PairFact is a pair of Nodes, by name, and how many of their Transfers
// went through the Node link.
type PairFact struct {
	A, B  string
	Count int
}

type CertificateSource struct {
	OwnFiles        bool
	Cert, Key, Name string
}

// ErrNoNode is a target no Node of this cluster has.
var ErrNoNode = errors.New("no Node has that id")

// probes is how many Check calls of probeBytes each Gather times when no
// pair rate exists.
const (
	probes      = 4
	probeBytes  = 1 << 20
	reachAtOnce = 10
)

// Preview is what making target the Controller would do, read now.
func (s *Service) Preview(ctx context.Context, target role.NodeID) (Preview, error) {
	f, err := Gather(ctx, s.cfg.Gather, s.cfg.Self, target)
	if err != nil {
		return Preview{}, err
	}
	return Verdict(f), nil
}

// Gather is the shell: the Gatherers, one Check on the target, up to four
// probe Checks when no pair rate exists, and Reach at most 10 at a time.
// A target that isn't live in step gets no call, since Verdict refuses it
// before it reads one.
func Gather(ctx context.Context, g Gatherers, self, target role.NodeID) (Facts, error) {
	members, err := g.Members(ctx)
	if err != nil {
		return Facts{}, fmt.Errorf("read the Nodes: %w", err)
	}
	var f Facts
	var hasSelf, hasTarget bool
	for _, m := range members {
		if m.ID == self {
			f.Self, hasSelf = m, true
		}
		if m.ID == target {
			f.Target, hasTarget = m, true
		}
		if m.ID != self && m.ID != target {
			f.Workers = append(f.Workers, m)
		}
	}
	switch {
	case !hasTarget:
		return Facts{}, ErrNoNode
	case !hasSelf:
		return Facts{}, fmt.Errorf("this Node %s isn't among the Nodes", self)
	}
	if err := gatherHere(ctx, g, &f); err != nil {
		return Facts{}, err
	}
	if f.Target.Standing != StandingLive || f.Target.ID == self {
		return f, nil
	}
	if err := gatherTarget(ctx, g, &f); err != nil {
		return Facts{}, err
	}
	f.CantConnect = cantConnect(ctx, g, f.Target, f.Workers)
	return f, nil
}

// gatherHere is every read of this Node's own library and config.
func gatherHere(ctx context.Context, g Gatherers, f *Facts) error {
	var err error
	if f.Record, err = g.Record(); err != nil {
		return fmt.Errorf("read the lifecycle record: %w", err)
	}
	if f.Reconciling, err = g.Reconciling(ctx); err != nil {
		return fmt.Errorf("read Reconciling: %w", err)
	}
	if f.LibraryBytes, err = g.Estimate(ctx); err != nil {
		return fmt.Errorf("estimate the library: %w", err)
	}
	if f.Stragglers, err = g.Following(ctx); err != nil {
		return fmt.Errorf("read the Nodes still following: %w", err)
	}
	if f.AllOnTarget, err = g.Destinations(ctx, f.Target.ID); err != nil {
		return fmt.Errorf("read the Backup destinations: %w", err)
	}
	version, offered, err := g.Rollback(ctx)
	if err != nil {
		return fmt.Errorf("read the rollback offer: %w", err)
	}
	if offered {
		f.Rollback = version
	}
	var loc *time.Location
	f.ZoneSet, loc = g.Zone()
	f.SelfOffsets = OffsetsOf(loc, time.Now())
	if f.MediaServers, err = g.MediaServers(ctx); err != nil {
		return fmt.Errorf("read the Media Servers: %w", err)
	}
	if f.ViaPairs, err = g.ViaPairs(ctx, f.Target.ID); err != nil {
		return fmt.Errorf("read the Transfer routes: %w", err)
	}
	if f.Certificate, err = g.Certificate(ctx); err != nil {
		return fmt.Errorf("read the certificate source: %w", err)
	}
	f.RelayUI = g.RelayUI()
	return nil
}

// gatherTarget is the Check on the target and the rate.
func gatherTarget(ctx context.Context, g Gatherers, f *Facts) error {
	c, err := g.Check(ctx, f.Target.ID, 0)
	if err != nil {
		return fmt.Errorf("check %s: %w", f.Target.Name, err)
	}
	f.Check = targetCheckOf(c)
	if rate, ok := g.PairRate(ctx, f.Self.ID, f.Target.ID); ok {
		f.Rate = Rate{BytesPerSecond: rate, From: RatePair}
		return nil
	}
	began := time.Now()
	var got int
	for i := range probes {
		c, err := g.Check(ctx, f.Target.ID, int64(i+1)*probeBytes)
		if err != nil {
			return fmt.Errorf("time a copy to %s: %w", f.Target.Name, err)
		}
		got += len(c.GetProbe())
	}
	if took := time.Since(began); took > 0 {
		f.Rate = Rate{BytesPerSecond: float64(got) / took.Seconds(), From: RateProbe}
	}
	return nil
}

func targetCheckOf(c *handoverv1.CheckResponse) TargetCheck {
	t := TargetCheck{
		Free:    c.GetFreeBytes(),
		Record:  c.GetRecord(),
		Version: c.GetVersion(),
		Offsets: Offsets{Now: int(c.GetOffsets().GetNow())},
	}
	for i, tr := range c.GetOffsets().GetNext() {
		if i == len(t.Offsets.Next) {
			break
		}
		t.Offsets.Next[i] = Transition{At: time.Unix(tr.GetAtUnix(), 0), Offset: int(tr.GetOffset())}
	}
	if c.GetMail() == handoverv1.MailReach_MAIL_REACH_FAILED {
		t.Mail = MailReach{State: MailFailed, Host: c.GetMailHost(), Port: uint16(c.GetMailPort())} //nolint:gosec // a port the target read as uint16
	} else {
		t.Mail.State = mailStates[c.GetMail()]
	}
	t.Certificate = certificateChecks[c.GetCertificate()]
	return t
}

var mailStates = map[handoverv1.MailReach]MailState{
	handoverv1.MailReach_MAIL_REACH_REACHED: MailReached,
}

var certificateChecks = map[handoverv1.CertificateFiles]CertificateCheck{
	handoverv1.CertificateFiles_CERTIFICATE_FILES_OK:     CertificateFilesOK,
	handoverv1.CertificateFiles_CERTIFICATE_FILES_FAILED: CertificateFilesFailed,
}

// cantConnect is each live Worker that reaches none of the target's
// addresses and that the target can't reach at its dial addresses.
func cantConnect(ctx context.Context, g Gatherers, target Member, workers []Member) []role.NodeID {
	var (
		mu   sync.Mutex
		out  []role.NodeID
		wg   sync.WaitGroup
		slot = make(chan struct{}, reachAtOnce)
	)
	for _, w := range workers {
		if w.Standing != StandingLive {
			continue
		}
		wg.Go(func() {
			slot <- struct{}{}
			defer func() { <-slot }()
			if g.Reach(ctx, w.ID, target.Address) || !w.Dial.IsZero() && g.Reach(ctx, target.ID, w.Dial) {
				return
			}
			mu.Lock()
			out = append(out, w.ID)
			mu.Unlock()
		})
	}
	wg.Wait()
	slices.SortFunc(out, func(a, b role.NodeID) int { return a.Compare(b.UUID) })
	return out
}
