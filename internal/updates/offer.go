package updates

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// RollbackOffer is whether Roll back is offered, and what it restores:
// the previous version, its cached manifest for this platform and the
// update Backup taken before it was left.
type RollbackOffer struct {
	Offered  bool
	Reason   RollbackReason
	Version  semver.Version
	Manifest manifest.Manifest
	Backup   backups.Entry
}

// RollbackReason is why Roll back isn't offered.
type RollbackReason uint8

const (
	NoPrevious RollbackReason = iota + 1
	BackupDeleted
	FilesMissing
	OnDocker
	OnDevelopment
	ControllerChanged
)

type RollbackUnavailableError struct{ Reason RollbackReason }

func (e *RollbackUnavailableError) Error() string { return "rollback isn't available" }

// Words is why Roll back isn't offered, for the host command, on the
// Controller named controller.
func (r RollbackReason) Words(controller string) string {
	switch r {
	case NoPrevious:
		return "Roll back isn't available. SlipStream has no previous version to go back to until the next update"
	case BackupDeleted:
		return "Roll back isn't available. The Backup taken before the update was deleted. To keep Roll back available longer next time, raise " + backups.KeepEach.Label + " in Settings > Backups"
	case FilesMissing:
		return "Roll back isn't available. SlipStream no longer has the files of the previous version"
	case OnDocker:
		return "Roll back isn't available. This Node runs in Docker. Pull the previous image and recreate the container"
	case OnDevelopment:
		return "Roll back isn't available. This is a development build"
	case ControllerChanged:
		return "Roll back isn't available because " + controller + " became the Controller after the last update. It's available again after the next update"
	}
	panic(fmt.Sprintf("updates: rollback reason %d has no words", r))
}

// OfferSource is what the offer reads: the dashboard's from the running
// Controller, the host command's from the stopped data dir.
type OfferSource struct {
	Library  *storage.DB[storage.Library]
	State    StateFile
	Cache    Cache
	Trust    Trust
	Self     Self
	Platform Platform
	Ledger   backups.Ledger
	// Fetch downloads a version's manifest and files the cache lacks from
	// its release. Nil offline, where only the cache counts.
	Fetch func(ctx context.Context, v semver.Version) error
}

// ThisPlatform is the platform this binary runs on, as kind installed it.
func ThisPlatform(kind install.Kind) Platform {
	return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH, Kind: kind}
}

// offerFacts is what decides the offer, read once.
type offerFacts struct {
	Development bool
	Docker      bool
	Previous    *Previous
	// Newest is the newest run in the library, nil with none.
	Newest *db.NewestRunRow
	Backup *backups.Entry
	// Files is the previous version's manifest verified with every file
	// for this platform cached.
	Files bool
}

// offerOf is the offer's rule, top row first. A Controller change leaves
// a passed run in the library that no previous on this machine names.
func offerOf(f offerFacts) RollbackOffer {
	switch {
	case f.Development:
		return RollbackOffer{Reason: OnDevelopment}
	case f.Docker:
		return RollbackOffer{Reason: OnDocker}
	case f.Newest != nil && f.Newest.Outcome == "passed" && (f.Previous == nil || string(f.Newest.ID) != f.Previous.RunID):
		return RollbackOffer{Reason: ControllerChanged}
	case f.Previous == nil:
		return RollbackOffer{Reason: NoPrevious}
	case f.Backup == nil:
		return RollbackOffer{Reason: BackupDeleted, Version: f.Previous.Version}
	case !f.Files:
		return RollbackOffer{Reason: FilesMissing, Version: f.Previous.Version}
	}
	return RollbackOffer{Offered: true, Version: f.Previous.Version, Backup: *f.Backup}
}

// Offer reads the facts and answers the offer, with the previous
// version's manifest when it is offered.
func Offer(ctx context.Context, s OfferSource) (RollbackOffer, error) {
	f := offerFacts{Development: s.Self.Development(), Docker: s.Platform.Kind == install.Docker}
	if f.Development || f.Docker {
		return offerOf(f), nil
	}
	state, err := s.State.Read()
	if err != nil {
		return RollbackOffer{}, err
	}
	f.Previous = state.Previous
	err = s.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		row, err := db.New(r).NewestRun(ctx)
		if errors.Is(err, storage.ErrNoRows) {
			return nil
		}
		f.Newest = &row
		return err
	})
	if err != nil {
		return RollbackOffer{}, err
	}
	var m manifest.Manifest
	if p := f.Previous; p != nil {
		if e, ok := listed(s.Ledger, p.BackupID); ok {
			f.Backup = &e
		}
		if m, f.Files, err = cachedFiles(s, p.Version); err != nil {
			return RollbackOffer{}, err
		}
		if !f.Files && f.Backup != nil && s.Fetch != nil && s.Fetch(ctx, p.Version) == nil {
			if m, f.Files, err = cachedFiles(s, p.Version); err != nil {
				return RollbackOffer{}, err
			}
		}
	}
	offer := offerOf(f)
	if offer.Offered {
		offer.Manifest = m
	}
	return offer, nil
}

func listed(l backups.Ledger, name string) (backups.Entry, bool) {
	for _, e := range l.Backups {
		if e.Name.String() == name && e.State == backups.Verified && e.Local {
			return e, true
		}
	}
	return backups.Entry{}, false
}

// cachedFiles is v's cached manifest for this platform, and whether it
// verifies and every file it names is cached. A manifest that no longer
// verifies holds no files a rollback may run.
func cachedFiles(s OfferSource, v semver.Version) (manifest.Manifest, bool, error) {
	set, ok, err := s.Cache.Manifest(v)
	if err != nil || !ok {
		return manifest.Manifest{}, false, err
	}
	m, _, err := s.Trust.Admit(set, Want{Tag: v.Tag(), Platform: s.Platform, Exempt: AdminRollback})
	if err != nil {
		return manifest.Manifest{}, false, nil //nolint:nilerr // a manifest that doesn't verify is files missing
	}
	return m, s.Cache.Complete(m, s.Platform), nil
}

// RollbackPreview is the Roll back dialog's facts.
type RollbackPreview struct {
	Version semver.Version
	Backup  backups.Entry
	// Lost is what the rollback undoes, counted from the Backup's time.
	Lost history.Lost
	// DockerWorkers is each Docker Worker the Admin rolls back by hand.
	DockerWorkers []DockerWorker
}

type DockerWorker struct {
	Name string
	Pull string
}

// DockerPull is the image a Docker Node pulls to run v.
func DockerPull(v semver.Version) string { return "ghcr.io/jatassi/slipstream:" + v.String() }

// PreviewRollback is the dialog's facts for an offer, which it refuses
// unless offered.
func PreviewRollback(ctx context.Context, lib *storage.DB[storage.Library], offer RollbackOffer) (RollbackPreview, error) {
	if !offer.Offered {
		return RollbackPreview{}, &RollbackUnavailableError{Reason: offer.Reason}
	}
	p := RollbackPreview{Version: offer.Version, Backup: offer.Backup}
	err := lib.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		if p.Lost, err = history.CountSince(ctx, r, offer.Backup.TakenAt); err != nil {
			return err
		}
		p.DockerWorkers, err = dockerWorkersIn(ctx, r, offer.Version)
		return err
	})
	return p, err
}

// dockerWorkersIn is each Docker Worker, which pulls v by hand.
func dockerWorkersIn(ctx context.Context, r storage.Reader[storage.Library], v semver.Version) ([]DockerWorker, error) {
	docker, err := db.New(r).DockerNodes(ctx)
	if err != nil {
		return nil, err
	}
	named, err := nodes.Names(ctx, r)
	if err != nil {
		return nil, err
	}
	var out []DockerWorker
	for _, n := range named {
		if !n.Removed && slices.Contains(docker, n.ID) {
			out = append(out, DockerWorker{Name: n.Name, Pull: DockerPull(v)})
		}
	}
	return out, nil
}

func (u *Updates) offerSource() OfferSource {
	return OfferSource{
		Library: u.cfg.Library, State: u.cfg.State, Cache: u.cfg.Cache, Trust: u.cfg.Trust, Self: u.cfg.Self,
		Platform: ThisPlatform(u.cfg.Install), Ledger: u.cfg.Backups.Ledger(), Fetch: u.fetchOld,
	}
}

// fetchOld downloads v's manifest and every file of it the cache lacks
// from its release, which must still verify.
func (u *Updates) fetchOld(ctx context.Context, v semver.Version) error {
	err := u.downloadOld(ctx, v)
	if err != nil {
		u.cfg.Log.Warn("SlipStream couldn't download the files of "+v.String()+" for a rollback", "err", err.Error())
	}
	return err
}

func (u *Updates) downloadOld(ctx context.Context, v semver.Version) error {
	rel, err := u.cfg.Feed.ByTag(ctx, v)
	if err != nil {
		return err
	}
	set, err := u.cfg.Feed.Manifest(ctx, rel)
	if err != nil {
		return err
	}
	p := u.platform()
	m, _, err := u.cfg.Trust.Admit(set, Want{Tag: v.Tag(), Platform: p, Exempt: AdminRollback})
	if err != nil {
		return err
	}
	if err := u.cfg.Cache.KeepManifest(v, set); err != nil {
		return err
	}
	line, _ := m.Platform(p.OS, p.Arch)
	if w, ok := wholeOf(line, p.Kind); ok {
		return u.fetch(ctx, v, []blob{{Blob: Blob{SHA256: w.SHA256, Size: w.Size}, asset: w.Asset}})
	}
	blobs := make([]blob, 0, len(line.Files))
	for _, f := range line.Files {
		blobs = append(blobs, blob{Blob: Blob{SHA256: f.SHA256, Size: f.Size}, asset: f.Asset})
	}
	return u.fetch(ctx, v, blobs)
}

func (u *Updates) RollbackPreview(ctx context.Context) (RollbackPreview, error) {
	offer, err := Offer(ctx, u.offerSource())
	if err != nil {
		return RollbackPreview{}, err
	}
	return PreviewRollback(ctx, u.cfg.Library, offer)
}
