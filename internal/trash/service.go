package trash

import (
	"context"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type Config struct {
	Library *storage.DB[storage.Library]
	Files   *files.Files
	Naming  *naming.Naming
	// Types are the Content Types that read TRaSH Guides' data, with the
	// app each reads it for.
	Types map[works.TypeID]formats.Dialect
	// Current is the snapshot the library is compared against: the newest
	// on disk. Nil reads the bundle.
	Current func() (*Snapshot, error)
}

// Trash keeps what came from TRaSH Guides following it: the Targets added
// from its quality profiles, the formats they need and the file names set
// from its templates.
type Trash struct{ cfg Config }

func New(cfg Config) *Trash { return &Trash{cfg: cfg} }

// Current is the snapshot the library is compared against.
func (t *Trash) Current() (*Snapshot, error) {
	if t.cfg.Current == nil {
		return Bundled()
	}
	return t.cfg.Current()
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
