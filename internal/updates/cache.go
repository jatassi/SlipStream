package updates

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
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
// mismatch deletes the part with ErrHashMismatch. A blob already present
// answers at once.
func (c Cache) Put(ctx context.Context, b Blob, from Source) error {
	if c.Has(b) {
		return nil
	}
	if err := os.MkdirAll(c.files(), 0o750); err != nil {
		return fmt.Errorf("make the update cache: %w", err)
	}
	part := c.Path(b) + ".part"
	have := c.PartSize(b)
	if have > b.Size {
		if err := atomicfile.Remove(part, c.retry); err != nil {
			return err
		}
		have = 0
	}
	h := sha256.New()
	if err := hashFile(h, part, have); err != nil {
		return err
	}
	r, err := from.Open(ctx, have)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644) //nolint:gosec // a path in the update cache, named by a hash or a version
	if err != nil {
		return fmt.Errorf("open the download of %s: %w", b.SHA256, err)
	}
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(r, b.Size-have))
	if err := errors.Join(err, f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("download %s: %w", b.SHA256, err)
	}
	if have+n < b.Size {
		return fmt.Errorf("download %s: %d of %d bytes: %w", b.SHA256, have+n, b.Size, io.ErrUnexpectedEOF)
	}
	if hex.EncodeToString(h.Sum(nil)) != b.SHA256 {
		return errors.Join(fmt.Errorf("download %s: %w", b.SHA256, ErrHashMismatch), atomicfile.Remove(part, c.retry))
	}
	if err := atomicfile.Rename(part, c.Path(b), c.retry); err != nil {
		return fmt.Errorf("keep the download of %s: %w", b.SHA256, err)
	}
	return nil
}

func hashFile(h io.Writer, part string, size int64) error {
	if size == 0 {
		return nil
	}
	f, err := os.Open(part) //nolint:gosec // a path in the update cache, named by a hash or a version
	if err != nil {
		return fmt.Errorf("read the partial download: %w", err)
	}
	defer func() { _ = f.Close() }()
	if _, err := io.CopyN(h, f, size); err != nil {
		return fmt.Errorf("read the partial download: %w", err)
	}
	return nil
}

func (c Cache) files() string { return filepath.Join(c.dir, "files") }

func (c Cache) Has(b Blob) bool {
	fi, err := os.Stat(c.Path(b))
	return err == nil && fi.Size() == b.Size
}

func (c Cache) Path(b Blob) string { return filepath.Join(c.files(), b.SHA256) }

func (c Cache) PartSize(b Blob) int64 {
	fi, err := os.Stat(c.Path(b) + ".part")
	if err != nil {
		return 0
	}
	return fi.Size()
}

// Adopt copies in an installed file whose hash matches.
func (c Cache) Adopt(installed string, b Blob) error {
	return c.Put(context.Background(), b, fileSource(installed))
}

type fileSource string

func (f fileSource) Open(_ context.Context, offset int64) (io.ReadCloser, error) {
	file, err := os.Open(string(f))
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", string(f), err)
	}
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return nil, errors.Join(fmt.Errorf("read %s: %w", string(f), err), file.Close())
	}
	return file, nil
}

const manifestName = "manifest.json"

func (c Cache) version(v semver.Version) string { return filepath.Join(c.dir, v.String()) }

// KeepManifest writes <v>/manifest.json and each signature, replacing any
// set already kept for v as one rename.
func (c Cache) KeepManifest(v semver.Version, s manifest.Set) error {
	if err := os.MkdirAll(c.dir, 0o750); err != nil {
		return fmt.Errorf("make the update cache: %w", err)
	}
	tmp, err := os.MkdirTemp(c.dir, ".set-")
	if err != nil {
		return fmt.Errorf("keep the manifest of %s: %w", v, err)
	}
	files := map[string][]byte{manifestName: s.Manifest}
	for i, sig := range s.Signatures {
		files[fmt.Sprintf("%s.%d.minisig", manifestName, i)] = sig
	}
	for name, data := range files {
		if err := atomicfile.Write(filepath.Join(tmp, name), data); err != nil {
			return errors.Join(err, os.RemoveAll(tmp))
		}
	}
	if err := os.RemoveAll(c.version(v)); err != nil {
		return errors.Join(fmt.Errorf("keep the manifest of %s: %w", v, err), os.RemoveAll(tmp))
	}
	if err := atomicfile.Rename(tmp, c.version(v), c.retry); err != nil {
		return errors.Join(fmt.Errorf("keep the manifest of %s: %w", v, err), os.RemoveAll(tmp))
	}
	return atomicfile.SyncDir(c.dir)
}

func (c Cache) Manifest(v semver.Version) (manifest.Set, bool, error) {
	dir := c.version(v)
	data, err := os.ReadFile(filepath.Join(dir, manifestName)) //nolint:gosec // a path in the update cache, named by a hash or a version
	if errors.Is(err, fs.ErrNotExist) {
		return manifest.Set{}, false, nil
	}
	if err != nil {
		return manifest.Set{}, false, fmt.Errorf("read the manifest of %s: %w", v, err)
	}
	sigs, err := filepath.Glob(filepath.Join(dir, manifestName+".*.minisig"))
	if err != nil {
		return manifest.Set{}, false, fmt.Errorf("read the signatures of %s: %w", v, err)
	}
	slices.Sort(sigs)
	s := manifest.Set{Manifest: data}
	for _, path := range sigs {
		sig, err := os.ReadFile(path) //nolint:gosec // a path in the update cache, named by a hash or a version
		if err != nil {
			return manifest.Set{}, false, fmt.Errorf("read the signatures of %s: %w", v, err)
		}
		s.Signatures = append(s.Signatures, sig)
	}
	return s, true, nil
}

// needs is what platform p needs of m: the kind's Whole, or every file.
func needs(m manifest.Manifest, p Platform) []Blob {
	line, _ := m.Platform(p.OS, p.Arch)
	if whole, ok := wholeOf(line, p.Kind); ok {
		return []Blob{{SHA256: whole.SHA256, Size: whole.Size}}
	}
	out := make([]Blob, 0, len(line.Files))
	for _, f := range line.Files {
		out = append(out, Blob{SHA256: f.SHA256, Size: f.Size})
	}
	return out
}

func wholeOf(line manifest.Platform, k install.Kind) (manifest.Whole, bool) {
	want, ok := map[install.Kind]manifest.WholeKind{install.App: manifest.App, install.AppImage: manifest.AppImage}[k]
	if !ok {
		return manifest.Whole{}, false
	}
	i := slices.IndexFunc(line.Wholes, func(w manifest.Whole) bool { return w.Kind == want })
	if i < 0 {
		return manifest.Whole{}, false
	}
	return line.Wholes[i], true
}

// Complete is every file, or the kind's Whole, present.
func (c Cache) Complete(m manifest.Manifest, p Platform) bool {
	if _, ok := m.Platform(p.OS, p.Arch); !ok {
		return false
	}
	return !slices.ContainsFunc(needs(m, p), func(b Blob) bool { return !c.Has(b) })
}

// Keep deletes the blobs and versions no kept set names. A kept set's
// manifest verified when the check kept it, so it is read as it is.
func (c Cache) Keep(_ context.Context, sets []SetRef) error {
	versions := map[string]bool{}
	blobs := map[string]bool{}
	for _, ref := range sets {
		s, ok, err := c.Manifest(ref.Version)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		var m manifest.Manifest
		if err := json.Unmarshal(s.Manifest, &m); err != nil {
			return fmt.Errorf("read the kept manifest of %s: %w", ref.Version, err)
		}
		versions[ref.Version.String()] = true
		for _, b := range needs(m, ref.Platform) {
			blobs[b.SHA256] = true
		}
	}
	return errors.Join(c.prune(c.dir, func(name string) bool { return name == "files" || versions[name] }),
		c.prune(c.files(), func(name string) bool { return blobs[strings.TrimSuffix(name, ".part")] }))
}

func (c Cache) prune(dir string, kept func(name string) bool) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the update cache: %w", err)
	}
	var errs []error
	for _, e := range entries {
		if !kept(e.Name()) {
			errs = append(errs, os.RemoveAll(filepath.Join(dir, e.Name())))
		}
	}
	return errors.Join(errs...)
}

// StageChanged writes only inside <root>/.update-<v>/, or the kind's
// .update sibling, and only the changed files. It never writes beside a
// live file.
func (c Cache) StageChanged(m manifest.Manifest, p Platform, root string) (Staged, error) {
	line, ok := m.Platform(p.OS, p.Arch)
	if !ok {
		return Staged{}, fmt.Errorf("%s has no files for %s/%s: %w", m.Version, p.OS, p.Arch, manifest.ErrNoPlatform)
	}
	if whole, ok := wholeOf(line, p.Kind); ok {
		staged := Staged{Root: root + ".update", Moves: []lifecycle.Move{{From: root + ".update", To: root}}, Bytes: whole.Size}
		return staged, c.placeWhole(whole, staged.Root)
	}
	staged := Staged{Root: filepath.Join(root, ".update-"+m.Version)}
	for _, f := range changed(line.Files, root) {
		at := filepath.Join(staged.Root, filepath.FromSlash(f.Name))
		if err := c.place(f, at); err != nil {
			return Staged{}, err
		}
		staged.Moves = append(staged.Moves, lifecycle.Move{From: at, To: filepath.Join(root, filepath.FromSlash(f.Name))})
		staged.Bytes += f.Size
	}
	return staged, nil
}

// StageOld writes each cached file of m as <name>.old beside the live
// file. Only a manual rollback calls it, once its update record is begun,
// so EndRun can always delete what it wrote.
func (c Cache) StageOld(m manifest.Manifest, p Platform, root string) (Staged, error) {
	line, ok := m.Platform(p.OS, p.Arch)
	if !ok {
		return Staged{}, fmt.Errorf("%s has no files for %s/%s: %w", m.Version, p.OS, p.Arch, manifest.ErrNoPlatform)
	}
	if whole, ok := wholeOf(line, p.Kind); ok {
		staged := Staged{Root: root, Moves: []lifecycle.Move{{From: root + ".old", To: root}}, Bytes: whole.Size}
		return staged, c.placeWhole(whole, root+".old")
	}
	staged := Staged{Root: root}
	for _, f := range changed(line.Files, root) {
		live := filepath.Join(root, filepath.FromSlash(f.Name))
		if err := c.place(f, live+".old"); err != nil {
			return Staged{}, err
		}
		staged.Moves = append(staged.Moves, lifecycle.Move{From: live + ".old", To: live})
		staged.Bytes += f.Size
	}
	return staged, nil
}

// changed is the files whose installed copy differs from the manifest's,
// in swap order: the tools, then the trampoline, then the main binary.
func changed(files []manifest.File, root string) []manifest.File {
	var out []manifest.File
	for _, f := range files {
		if sum, err := sha256Of(filepath.Join(root, filepath.FromSlash(f.Name))); err != nil || sum != f.SHA256 {
			out = append(out, f)
		}
	}
	rank := func(name string) int {
		switch strings.TrimSuffix(path.Base(name), ".exe") {
		case "slipstream":
			return 2
		case "slipstream-app":
			return 1
		}
		return 0
	}
	slices.SortStableFunc(out, func(a, b manifest.File) int { return rank(a.Name) - rank(b.Name) })
	return out
}

func sha256Of(file string) (string, error) {
	h := sha256.New()
	f, err := os.Open(file) //nolint:gosec // a program file a verified manifest names
	if err != nil {
		return "", err //nolint:wrapcheck // a missing file is a changed one
	}
	defer func() { _ = f.Close() }()
	if _, err := io.Copy(h, f); err != nil {
		return "", err //nolint:wrapcheck // an unreadable file is a changed one
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// place copies the cached blob of f to at through at.part and a rename
// over any leftover.
func (c Cache) place(f manifest.File, at string) error {
	mode := fs.FileMode(0o644)
	if f.Exec {
		mode = 0o755
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil { //nolint:gosec // the program folder is readable by every user, as its installer leaves it
		return fmt.Errorf("stage %s: %w", f.Name, err)
	}
	return c.copyOut(c.Path(Blob{SHA256: f.SHA256, Size: f.Size}), at, mode)
}

func (c Cache) copyOut(from, at string, mode fs.FileMode) error {
	src, err := os.Open(from) //nolint:gosec // a path in the update cache, named by a hash or a version
	if err != nil {
		return fmt.Errorf("stage %s: %w", at, err)
	}
	defer func() { _ = src.Close() }()
	part := at + ".part"
	dst, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode) //nolint:gosec // a staged path inside the program folder
	if err != nil {
		return fmt.Errorf("stage %s: %w", at, err)
	}
	_, err = io.Copy(dst, src)
	if err := errors.Join(err, dst.Sync(), dst.Close(), os.Chmod(part, mode)); err != nil {
		return errors.Join(fmt.Errorf("stage %s: %w", at, err), os.Remove(part))
	}
	if err := atomicfile.Rename(part, at, c.retry); err != nil {
		return fmt.Errorf("stage %s: %w", at, err)
	}
	return nil
}

// placeWhole writes the Whole's blob at at: the AppImage as one file, the
// bundle unzipped from its .app.zip without __MACOSX/, each written under
// at.part and renamed into place.
func (c Cache) placeWhole(w manifest.Whole, at string) error {
	blob := c.Path(Blob{SHA256: w.SHA256, Size: w.Size})
	if w.Kind == manifest.AppImage {
		return c.copyOut(blob, at, 0o755)
	}
	part := at + ".part"
	if err := errors.Join(os.RemoveAll(part), unzipBundle(blob, part)); err != nil {
		return errors.Join(fmt.Errorf("stage %s: %w", at, err), os.RemoveAll(part))
	}
	if err := os.RemoveAll(at); err != nil {
		return fmt.Errorf("stage %s: %w", at, err)
	}
	if err := atomicfile.Rename(part, at, c.retry); err != nil {
		return fmt.Errorf("stage %s: %w", at, err)
	}
	return nil
}

// unzipBundle writes the bundle in zipPath at dir: the entries under its
// top-level *.app folder, symlinks and modes kept.
func unzipBundle(zipPath, dir string) error {
	z, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open the bundle: %w", err)
	}
	defer func() { _ = z.Close() }()
	for _, f := range z.File {
		top, rest, _ := strings.Cut(f.Name, "/")
		if top == "__MACOSX" || !strings.HasSuffix(top, ".app") || rest == "" || !fs.ValidPath(strings.TrimSuffix(rest, "/")) {
			continue
		}
		if err := unzipEntry(f, filepath.Join(dir, filepath.FromSlash(rest))); err != nil {
			return err
		}
	}
	return nil
}

func unzipEntry(f *zip.File, at string) error {
	mode := f.Mode()
	if mode.IsDir() {
		return os.MkdirAll(at, 0o755) //nolint:wrapcheck,gosec // wrapped by placeWhole; the program folder is readable by every user
	}
	if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil { //nolint:gosec // the program folder is readable by every user, as its installer leaves it
		return err //nolint:wrapcheck // wrapped by placeWhole
	}
	r, err := f.Open()
	if err != nil {
		return fmt.Errorf("read %s from the bundle: %w", f.Name, err)
	}
	defer func() { _ = r.Close() }()
	if mode&fs.ModeSymlink != 0 {
		target, err := io.ReadAll(io.LimitReader(r, 4096))
		if err != nil {
			return fmt.Errorf("read %s from the bundle: %w", f.Name, err)
		}
		return os.Symlink(string(target), at) //nolint:wrapcheck // wrapped by placeWhole
	}
	out, err := os.OpenFile(at, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm()|0o600) //nolint:gosec // a path inside the staged bundle, checked by fs.ValidPath
	if err != nil {
		return err //nolint:wrapcheck // wrapped by placeWhole
	}
	_, err = io.Copy(out, r) //nolint:gosec // the bundle is a blob whose hash a verified manifest names
	return errors.Join(err, out.Close())
}
