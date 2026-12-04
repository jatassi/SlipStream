package trash

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash/internal/db"
	"github.com/jatassi/slipstream/internal/works"
)

// Changed tells Admins that what follows TRaSH Guides, what waits for
// them or the latest check changed.
type Changed struct{}

var ChangedEvent = live.AdminEvent[Changed]("trash.changed")

type Publisher interface {
	Publish(ctx context.Context, c Changed)
}

// Tasks is the Scheduler as the check task's owner reaches it.
type Tasks interface {
	EveryIn(ctx context.Context, r storage.Reader[storage.Library], id tasks.TaskID) (*int64, error)
	SetCadence(ctx context.Context, id tasks.TaskID, v setting.Stored[int64]) error
	Start(ctx context.Context, st tasks.Start) (tasks.Started, error)
	Soon(id tasks.TaskID)
}

type Config struct {
	Library *storage.DB[storage.Library]
	Files   *files.Files
	Naming  *naming.Naming
	// Types are the Content Types that read TRaSH Guides' data, with the
	// app each reads it for.
	Types map[works.TypeID]formats.Dialect
	// Store holds the snapshots fetched from GitHub beside the bundle's,
	// and Fetcher fetches them. A nil Store reads the bundle alone.
	Store   *Store
	Fetcher Fetcher
	// Current, when set, is the snapshot every compare reads in place of
	// Store's, for a test.
	Current func() (*Snapshot, error)
	Tasks   Tasks
	History entry.Recorder
	Changed Publisher
	// Zone is the Controller's time zone, which a failed check's words
	// tell times in.
	Zone func() *time.Location
}

// Trash keeps what came from TRaSH Guides following it: the Targets added
// from its quality profiles, the formats they need and the file names set
// from its templates.
type Trash struct{ cfg Config }

func New(cfg Config) *Trash { return &Trash{cfg: cfg} }

// Current is the snapshot the library is compared against: the newest
// held that is no older than the one the library follows, else
// ErrBehindLibrary.
func (t *Trash) Current(ctx context.Context) (*Snapshot, error) {
	switch {
	case t.cfg.Current != nil:
		return t.cfg.Current()
	case t.cfg.Store == nil:
		return Bundled()
	}
	var c Compared
	err := t.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		c, err = comparedIn(ctx, r)
		return err
	})
	if err != nil {
		return nil, err
	}
	return t.cfg.Store.Current(c)
}

// comparedIn is the snapshot the library follows, zero while nothing came
// from TRaSH Guides.
func comparedIn(ctx context.Context, r storage.Reader[storage.Library]) (Compared, error) {
	st, err := db.New(r).GetState(ctx)
	if errors.Is(err, storage.ErrNoRows) {
		return Compared{}, nil
	}
	return Compared{Commit: st.Commit, Date: st.CommittedAt.Time()}, err
}

// AppOf is the app whose data Content Type ct reads, false for a type
// that reads none.
func (t *Trash) AppOf(ct works.TypeID) (App, bool) {
	d, ok := t.cfg.Types[ct]
	return App(d), ok
}

// world is the library as a compare reads it, in one snapshot.
type world struct {
	tracked
	formats   []targets.StoredFormat
	targets   []targets.Target
	profiles  []targets.Profile
	starter   *targets.TargetID
	templates map[works.TypeID]map[string]string
	servers   []link.KindName
}

func (t *Trash) read(ctx context.Context) (world, error) {
	var w world
	err := t.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		if w.tracked, err = readTracked(ctx, r); err != nil {
			return err
		}
		if w.formats, err = targets.AllFormats(ctx, r); err != nil {
			return err
		}
		if w.targets, err = targets.All(ctx, r); err != nil {
			return err
		}
		if w.profiles, err = targets.AllProfiles(ctx, r); err != nil {
			return err
		}
		if w.starter, err = targets.StarterIn(ctx, r); err != nil {
			return err
		}
		if w.servers, err = mediaservers.KindsIn(ctx, r); err != nil {
			return err
		}
		w.templates = map[works.TypeID]map[string]string{}
		for ct := range t.cfg.Types {
			if w.templates[ct], err = naming.TemplatesIn(ctx, r, ct); err != nil {
				return err
			}
		}
		return nil
	})
	return w, err
}

func (w world) format(id formats.ID) (targets.StoredFormat, bool) {
	for _, f := range w.formats {
		if f.ID == id {
			return f, true
		}
	}
	return targets.StoredFormat{}, false
}

func (w world) target(id targets.TargetID) (targets.Target, bool) {
	for _, t := range w.targets {
		if t.ID == id {
			return t, true
		}
	}
	return targets.Target{}, false
}
