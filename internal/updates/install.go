package updates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// Preview is what Update now would stop and queue again, and the streams
// it would drop.
type Preview struct {
	Version semver.Version
	Stops   []jobs.Job
	Streams []Playing
	// DockerWorkers is each Docker Worker the Admin updates by hand.
	DockerWorkers []DockerWorker
}

func (u *Updates) Preview(ctx context.Context) (Preview, error) {
	c, err := u.candidateFor(ctx, Admin)
	if err != nil {
		return Preview{}, err
	}
	p := Preview{Version: c.Version}
	if p.Stops, err = u.cfg.Jobs.Running(ctx, u.cfg.Library); err != nil {
		return Preview{}, err
	}
	err = u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		p.DockerWorkers, err = dockerWorkersIn(ctx, r, c.Version)
		return err
	})
	if err != nil {
		return Preview{}, err
	}
	p.Streams, err = u.cfg.Streams(ctx)
	return p, err
}

// Install is Update now: the window and the wait are ignored, and a
// skipped version is taken when it is the only one. A version other than
// the candidate is a stale dialog, ErrNoUpdate.
func (u *Updates) Install(ctx context.Context, by identity.Account, v semver.Version) error {
	c, err := u.candidateFor(ctx, Admin)
	if err != nil {
		return err
	}
	if c.Version.Compare(v) != 0 {
		return ErrNoUpdate
	}
	return u.start(ctx, Run{ID: newRunID(), From: u.cfg.Self.Version, To: v, Cause: lifecycle.CauseNow, By: by})
}

func (u *Updates) candidateFor(ctx context.Context, by Chooser) (Candidate, error) {
	if u.cfg.Install == install.Docker {
		return Candidate{}, ErrDocker
	}
	var c Candidate
	var ok bool
	err := u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		c, ok, err = u.candidateIn(ctx, r, by)
		return err
	})
	if err == nil && !ok {
		err = ErrNoUpdate
	}
	return c, err
}

// candidateIn is Choose over updates_versions, the settings and
// state.json's accepted. A development build has none.
func (u *Updates) candidateIn(ctx context.Context, r storage.Reader[storage.Library], by Chooser) (Candidate, bool, error) {
	if u.cfg.Self.Development() {
		return Candidate{}, false, nil
	}
	state, err := u.cfg.State.Read()
	if err != nil {
		return Candidate{}, false, err
	}
	row, err := storedSettings(ctx, r)
	if err != nil {
		return Candidate{}, false, err
	}
	rows, err := db.New(r).Versions(ctx)
	if err != nil {
		return Candidate{}, false, err
	}
	known := make([]Known, len(rows))
	for i, v := range rows {
		known[i] = knownOf(v)
	}
	c, ok := Choose(ChooseFacts{Self: u.cfg.Self, Accepted: state.Accepted, Versions: settingsOf(row).Versions, Known: known, By: by})
	return c, ok, nil
}

func (u *Updates) platform() Platform {
	return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH, Kind: u.cfg.Install}
}

// prepare checks the space and stages the run's changed files inside
// the staging folder, fetching each one the cache lacks. It holds no lock
// and writes no record.
func (u *Updates) prepare(ctx context.Context, a *active) error {
	state, err := u.cfg.State.Read()
	if err != nil {
		return err
	}
	set, ok, err := u.cfg.Cache.Manifest(a.To)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("the manifest of %s isn't in the update cache", a.To)
	}
	m, _, err := u.cfg.Trust.Admit(set, Want{Tag: a.To.Tag(), Platform: u.platform(), Accepted: state.Accepted})
	if err != nil {
		return err
	}
	root, err := kinds[u.cfg.Install].Root(u.cfg.Layout, u.cfg.DataDir)
	if err != nil {
		return err
	}
	if err := u.keepFrom(ctx, root); err != nil {
		u.cfg.Log.Warn("SlipStream couldn't keep the files of "+u.cfg.Self.Version.String()+" for a rollback", "err", err.Error())
	}
	blobs := u.toFetch(m, root)
	var size int64
	for _, b := range blobs {
		size += b.Size
	}
	if err := u.preflight(ctx, a.To, root, size); err != nil {
		return err
	}
	u.step(a, StepDownload)
	if err := u.fetch(ctx, a.To, blobs); err != nil {
		return err
	}
	a.staged, err = u.cfg.Cache.StageChanged(m, u.platform(), root)
	return err
}

// keepFrom keeps the running version's manifest and copies into the
// cache each installed file whose hash it lists, so a rollback to this
// version needs nothing from GitHub and an unchanged file is never
// fetched.
func (u *Updates) keepFrom(ctx context.Context, root string) error {
	from := u.cfg.Self.Version
	set, kept, err := u.cfg.Cache.Manifest(from)
	if err != nil {
		return err
	}
	if !kept {
		rel, err := u.cfg.Feed.ByTag(ctx, from)
		if err != nil {
			return err
		}
		if set, err = u.cfg.Feed.Manifest(ctx, rel); err != nil {
			return err
		}
	}
	p := u.platform()
	m, _, err := u.cfg.Trust.Admit(set, Want{Tag: from.Tag(), Platform: p, Exempt: AdminRollback})
	if err != nil {
		return err
	}
	if !kept {
		if err := u.cfg.Cache.KeepManifest(from, set); err != nil {
			return err
		}
	}
	line, _ := m.Platform(p.OS, p.Arch)
	installed := map[string]Blob{}
	if w, ok := wholeOf(line, p.Kind); ok {
		installed[root] = Blob{SHA256: w.SHA256, Size: w.Size}
	} else {
		for _, f := range line.Files {
			installed[filepath.Join(root, filepath.FromSlash(f.Name))] = Blob{SHA256: f.SHA256, Size: f.Size}
		}
	}
	var errs []error
	for path, b := range installed {
		if sum, err := sha256Of(path); err == nil && sum == b.SHA256 {
			errs = append(errs, u.cfg.Cache.Adopt(path, b))
		}
	}
	return errors.Join(errs...)
}

// blob is one file to fetch for a run and the release asset holding it.
type blob struct {
	Blob
	asset string
}

// toFetch is the kind's whole, or each file whose installed copy differs.
func (u *Updates) toFetch(m manifest.Manifest, root string) []blob {
	line, _ := m.Platform(runtime.GOOS, runtime.GOARCH)
	if w, ok := wholeOf(line, u.cfg.Install); ok {
		return []blob{{Blob: Blob{SHA256: w.SHA256, Size: w.Size}, asset: w.Asset}}
	}
	var out []blob
	for _, f := range changed(line.Files, root) {
		out = append(out, blob{Blob: Blob{SHA256: f.SHA256, Size: f.Size}, asset: f.Asset})
	}
	return out
}

func (u *Updates) fetch(ctx context.Context, v semver.Version, blobs []blob) error {
	var rel Release
	for _, b := range blobs {
		if u.cfg.Cache.Has(b.Blob) {
			continue
		}
		if rel.Tag == "" {
			var err error
			if rel, err = u.cfg.Feed.ByTag(ctx, v); err != nil {
				return err
			}
		}
		if err := u.cfg.Cache.Put(ctx, b.Blob, u.cfg.Feed.Asset(rel, b.asset)); err != nil {
			return fmt.Errorf("download %s: %w", b.asset, err)
		}
	}
	return nil
}

// cleanStaging deletes the staging folder of a run that didn't swap.
func (u *Updates) cleanStaging(a *active) {
	if a.staged.Root == "" {
		return
	}
	if err := atomicfile.Retried(u.cfg.Timings.WindowsRetry, func() error { return os.RemoveAll(a.staged.Root) }); err != nil {
		u.cfg.Log.Warn("SlipStream couldn't delete the files it staged for "+a.To.String(), "err", err.Error())
	}
}
