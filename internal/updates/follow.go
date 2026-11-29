package updates

import (
	"context"
	"log/slog"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
)

type FollowConfig struct {
	Client linkv1connect.UpdateServiceClient
	// Changes is the Controller key's link changes.
	Changes <-chan LinkChange
	Dir     lifecycle.Dir
	State   StateFile
	Cache   Cache
	Trust   Trust
	Self    Self
	Install install.Kind
	Layout  install.Layout
	// Running is the Worker's running Conversions.
	Running func(ctx context.Context) ([]jobs.Job, error)
	Swap    func(Swap) error
	Timings Timings
	Clock   func() time.Time
	Log     *slog.Logger
}

type LinkChange struct {
	Live    bool
	Matched bool
	// PeerVersion is the Controller's stamp from Hello.
	PeerVersion string
}

// Follower is a Worker converging on the Controller's version.
type Follower struct{ cfg FollowConfig }

func NewFollower(cfg FollowConfig) *Follower { return &Follower{cfg: cfg} }

func (f *Follower) Run(context.Context) error { return errNotBuilt }

// Pass writes state.json and finishes the record.
func (f *Follower) Pass(context.Context, *lifecycle.Update) error { return errNotBuilt }
