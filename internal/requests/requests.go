package requests

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/requests/internal/stage"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type Config struct {
	Library  *storage.DB[storage.Library]
	Works    *works.Works
	Composer *library.Library
	Files    *files.Files
	Grabs    *grabs.Grabs
	// Requestable is contenttype.Set.Requestable().
	Requestable []works.TypeID
	Hub         *live.Hub
	Changed     live.AdminPublisher[Changed]
	Mine        live.AccountPublisher[MyChanged]
	Listed      live.EveryonePublisher[Listed]
	History     entry.Recorder
	Timings     Timings
	// Clock is n.today: the calendar files decides Released by.
	Clock func() time.Time
	// Zone is n.zone.
	Zone func() *time.Location
	Log  *slog.Logger
	// ReadHook, when set, runs before each pass's read and fails the pass
	// with its error. Only tests set it.
	ReadHook func() error
}

// Requests is the Controller's Requests: what Members ask for, and the
// Admin decisions on them.
type Requests struct {
	cfg      Config
	current  atomic.Pointer[snapshot]
	urgent   chan urgent
	searches *limiter
	// ready closes when the start pass has stored its snapshot, and
	// stopped when Run returns.
	ready   chan struct{}
	stopped chan struct{}
}

func New(cfg Config) *Requests {
	s := &Requests{cfg: cfg, urgent: make(chan urgent), searches: newLimiter(cfg.Clock), ready: make(chan struct{}), stopped: make(chan struct{})}
	s.current.Store((&snapshot{}).with(nil, nil))
	return s
}

// Carried is what a restore keeps of the replaced library.
var Carried = []storage.Carry{{Table: "requests_member", Key: "account_id"}}

// The stage vocabulary the API words, re-exported because requestsapi
// can't import requests/internal/stage.
type (
	Stage = stage.Stage
	Why   = stage.Why
	Out   = stage.Out
)

const (
	StagePending       = stage.StagePending
	StageApproved      = stage.StageApproved
	StageSearching     = stage.StageSearching
	StageDownloading   = stage.StageDownloading
	StageProcessing    = stage.StageProcessing
	StageAvailable     = stage.StageAvailable
	StageDenied        = stage.StageDenied
	DelayedNoFile      = stage.DelayedNoFile
	DelayedFailed      = stage.DelayedFailed
	DelayedUnmonitored = stage.DelayedUnmonitored
)
