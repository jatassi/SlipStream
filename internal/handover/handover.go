// Package handover makes another Node the Controller: S50 (Handover). It
// drives both machines from their lifecycle.Handover records, and reads
// every other package through the funcs the composition root fills in its
// Config.
package handover

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/role"
)

// Timings is the timings.handover section.
type Timings struct {
	// Stall is how long either machine waits for the other during the
	// copy before it ends the change.
	Stall time.Duration `yaml:"stall"`
	// AbandonAfter is how long a machine goes without hearing from the
	// other after the commit before the Admin may finish the change
	// without it.
	AbandonAfter time.Duration `yaml:"abandon_after"`
}

func DefaultTimings() Timings {
	return Timings{Stall: time.Minute, AbandonAfter: 30 * time.Minute}
}

// NewID is hex of 16 bytes from rand, the Node's "handover" stream.
func NewID(rand io.Reader) (string, error) {
	var id [16]byte
	if _, err := io.ReadFull(rand, id[:]); err != nil {
		return "", fmt.Errorf("draw a handover id: %w", err)
	}
	return hex.EncodeToString(id[:]), nil
}

type Config struct {
	Dir     lifecycle.Dir
	DataDir string
	Self    role.NodeID
	Key     link.Key
	// Sign is link.SignNotice bound at the root, so the private key stays
	// in link.
	Sign    func(link.Notice) link.Redirect
	Link    Links
	Restart func() error
	Clock   func() time.Time
	Rand    io.Reader
	Timings Timings
	// Redial is the link's redial_min to redial_max backoff after n tries.
	Redial  func(n int) time.Duration
	Version string
	// Before is Test.BeforeHandoverStep, nil in production.
	Before func(Step) error
	Log    *slog.Logger

	// Gather and Peers are set on a running Controller, nil elsewhere.
	Gather Gatherers
	Peers  Peers

	// Stage, Checks, Write and Release are what the Receiver needs, set on
	// a Worker and on paused nas.
	Stage  func(ctx context.Context, r io.Reader, pass archive.Passphrase) (archive.Opened, error)
	Checks Checks
	// Write is the Handover Write, composed in node.
	Write func(ctx context.Context, op *lifecycle.Handover) error
	// Release is home's abort Write, the stamp and History, composed in
	// node.
	Release func(ctx context.Context, op *lifecycle.Handover) error
}

// Links is the part of the link the runners use.
type Links interface {
	Keep(link.Target)
	Drop(link.Key)
	State(link.Key) link.State
	Subscribe(ctx context.Context) <-chan link.Change
}

// Peers are the generated clients, bound at the root through the half's
// dispatch or cluster: HandoverService.On(cluster, id) and
// HandoverPeerService.Call(dispatch).
type Peers struct {
	Node func(id role.NodeID) handoverv1connect.HandoverServiceClient
	Peer func() handoverv1connect.HandoverPeerServiceClient
}

var (
	ErrBusy           = lifecycle.ErrBusy
	ErrCommitted      = errors.New("the change is committed")
	ErrNotAbandonable = errors.New("the other machine was heard from within the wait")
	ErrTyped          = errors.New("the typed confirmation doesn't match")
	ErrNoRun          = errors.New("no Controller change is running here")
	// ErrNotBuilt is a zero body's answer until its lane builds it.
	ErrNotBuilt = errors.New("not built yet")
)

type Service struct {
	cfg Config
}

func New(cfg Config) *Service { return &Service{cfg: cfg} }

func (s *Service) Preview(_ context.Context, _ role.NodeID) (Preview, error) {
	return Preview{}, ErrNotBuilt
}

func (s *Service) Start(_ context.Context, _ role.NodeID, _ StartRequest) (string, error) {
	return "", ErrNotBuilt
}

// Progress is the running change's figures, false when none runs here.
func (s *Service) Progress() (Progress, bool) { return Progress{}, false }

func (s *Service) Cancel(_ context.Context, _ string) error { return ErrNotBuilt }

// Abandon is home's Abandon at committed, and nas's take-over at swapping
// or swapped.
func (s *Service) Abandon(_ context.Context, _, _ string) error { return ErrNotBuilt }

// Moving is api.Services.Moving: the time the pause should end, false
// while this Node isn't paused.
func (s *Service) Moving() (until time.Time, ok bool) { return time.Time{}, false }

// Node is HandoverService's handler, which node mounts on every Node.
func (s *Service) Node() handoverv1connect.HandoverServiceHandler {
	return handoverv1connect.UnimplementedHandoverServiceHandler{}
}

// Peer is HandoverPeerService's handler, which node mounts on both paused
// halves and every running Controller.
func (s *Service) Peer() handoverv1connect.HandoverPeerServiceHandler {
	return handoverv1connect.UnimplementedHandoverPeerServiceHandler{}
}

// Sender is paused home's runner, which node starts per StartOf.
func (s *Service) Sender(op *lifecycle.Handover) *Sender { return &Sender{svc: s, op: op} }

// Receiver is nas's runner, which node starts per StartOf.
func (s *Service) Receiver(op *lifecycle.Handover) *Receiver { return &Receiver{svc: s, op: op} }

// Released is home's runner at aborted or abandoned, which node starts per
// StartOf.
func (s *Service) Released(op *lifecycle.Handover) *Release { return &Release{svc: s, op: op} }
