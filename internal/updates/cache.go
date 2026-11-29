package updates

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// Cache is updates/ in the data dir: files/<sha256> and <version>/ sets.
type Cache struct {
	dir   string
	retry time.Duration
}

func NewCache(dir string, retry time.Duration) Cache { return Cache{dir: dir, retry: retry} }

type Platform struct {
	OS, Arch string
	Kind     install.Kind
}

type Blob struct {
	SHA256 string
	Size   int64
}

// Source opens a blob's bytes from an offset: the feed's asset URL on the
// Controller, FetchArtifact on a Worker, an installed file in Adopt.
type Source interface {
	Open(ctx context.Context, offset int64) (io.ReadCloser, error)
}

type SetRef struct {
	Version  semver.Version
	Platform Platform
}

type Staged struct {
	Root string
	// Moves are in swap order: tools, trampoline, main binary.
	Moves []lifecycle.Move
	Bytes int64
}

var ErrHashMismatch = errors.New("download doesn't match its manifest")

// Put reads up to f.Size from r into files/<sha>.part, resuming from the
// part's size, hashes while writing, and renames into place on a match. A
// mismatch deletes the part with ErrHashMismatch.
func (c Cache) Put(context.Context, Blob, Source) error { return errNotBuilt }

func (c Cache) Has(Blob) bool { return false }

func (c Cache) Path(Blob) string { return "" }

func (c Cache) PartSize(Blob) int64 { return 0 }

// Adopt copies in an installed file whose hash matches.
func (c Cache) Adopt(string, Blob) error { return errNotBuilt }

func (c Cache) KeepManifest(semver.Version, manifest.Set) error { return errNotBuilt }

func (c Cache) Manifest(semver.Version) (manifest.Set, bool, error) {
	return manifest.Set{}, false, nil
}

// Complete is every file, or the kind's Whole, present.
func (c Cache) Complete(manifest.Manifest, Platform) bool { return false }

// Keep deletes the blobs and versions no kept set names.
func (c Cache) Keep(context.Context, []SetRef) error { return errNotBuilt }

// StageChanged writes only inside <root>/.update-<v>/, or the kind's
// .update sibling, and only the changed files. It never writes beside a
// live file.
func (c Cache) StageChanged(manifest.Manifest, Platform, string) (Staged, error) {
	return Staged{}, errNotBuilt
}

// StageOld writes each cached file of m as <name>.old beside the live
// file. Only a manual rollback calls it, once its update record is begun,
// so EndRun can always delete what it wrote.
func (c Cache) StageOld(manifest.Manifest, Platform, string) (Staged, error) {
	return Staged{}, errNotBuilt
}
