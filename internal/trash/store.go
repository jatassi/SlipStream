package trash

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
)

// Store is the snapshot store in a folder under the Controller's data
// folder: blobs/<git blob sha> holds each file once, and
// commits/<commit>.json maps each path of a commit to its blob. The
// bundle's files count as held, so a fetch never downloads what the
// release embeds.
type Store struct {
	dir string
}

func OpenStore(dir string) *Store { return &Store{dir: dir} }

// Compared is the commit the library's tracking was last compared against,
// with its committer date. The zero Compared is a library that tracks nothing.
type Compared struct {
	Commit string
	Date   time.Time
}

// ErrBehindLibrary is Current's answer when neither the bundle nor the
// store holds a snapshot at least as new as the library's commit.
var ErrBehindLibrary = errors.New("no TRaSH Guides snapshot held is as new as the library's")

// bundleFiles are the bundle's files by their path in the store layout.
var bundleFiles = sync.OnceValues(func() (map[string][]byte, error) {
	files, _, err := untar(bundle)
	return files, err
})

// BundledFiles are the bundle's files by their path in the store layout,
// commits/<commit>.json and blobs/<sha>. The map is shared: never change it.
func BundledFiles() (map[string][]byte, error) { return bundleFiles() }

// HasBlob reports whether the bundle or the store holds the blob sha.
func (s *Store) HasBlob(sha string) bool {
	_, err := s.open("blobs/" + sha)
	return err == nil
}

// Has reports whether the bundle or the store holds commit.
func (s *Store) Has(commit string) bool {
	_, err := s.open("commits/" + commit + ".json")
	return err == nil
}

func (s *Store) blob(sha string) ([]byte, error) { return s.open("blobs/" + sha) }

// put stores blobs, each by its sha, then the index that names them, so a
// crash never leaves an index whose blobs are missing. A blob already
// held is left as it is, since its name is its content.
func (s *Store) put(idx index, blobs map[string][]byte) error {
	for _, sub := range []string{"blobs", "commits"} {
		if err := os.MkdirAll(filepath.Join(s.dir, sub), 0o750); err != nil {
			return fmt.Errorf("create the TRaSH Guides store: %w", err)
		}
	}
	for sha, b := range blobs {
		if s.HasBlob(sha) {
			continue
		}
		if err := atomicfile.Write(filepath.Join(s.dir, "blobs", sha), b); err != nil {
			return fmt.Errorf("store TRaSH Guides blob %s: %w", sha, err)
		}
	}
	b, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return fmt.Errorf("encode TRaSH Guides %s's index: %w", idx.Commit, err)
	}
	if err := atomicfile.Write(filepath.Join(s.dir, "commits", idx.Commit+".json"), append(b, '\n')); err != nil {
		return fmt.Errorf("store TRaSH Guides %s's index: %w", idx.Commit, err)
	}
	return nil
}

// Read reads the snapshot of commit from the store and the bundle.
func (s *Store) Read(commit string) (*Snapshot, error) { return read(s.open, commit) }

// Current is the newest snapshot by committer date across the bundle and
// the store that is the library's commit or newer than it. It answers
// ErrBehindLibrary when none is, as after a restore onto a machine whose
// store lacks the library's commit and whose bundle is older.
func (s *Store) Current(library Compared) (*Snapshot, error) {
	commit, err := s.Newest(library)
	if err != nil {
		return nil, err
	}
	return s.Read(commit)
}

// Newest is the commit Current reads, without reading its snapshot.
func (s *Store) Newest(library Compared) (string, error) {
	held, err := s.commits()
	if err != nil {
		return "", err
	}
	var newest *index
	for i, c := range held {
		if library.Commit != "" && c.Commit != library.Commit && !c.Date.After(library.Date) {
			continue
		}
		if newest == nil || c.Date.After(newest.Date) {
			newest = &held[i]
		}
	}
	if newest == nil {
		return "", ErrBehindLibrary
	}
	return newest.Commit, nil
}

// commits are the indexes of every commit the bundle and the store hold,
// without their paths, in a stable order.
func (s *Store) commits() ([]index, error) {
	files, err := bundleFiles()
	if err != nil {
		return nil, fmt.Errorf("read the bundled TRaSH Guides snapshot: %w", err)
	}
	names := map[string]bool{}
	for name := range files {
		if strings.HasPrefix(name, "commits/") {
			names[name] = true
		}
	}
	entries, err := os.ReadDir(filepath.Join(s.dir, "commits"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("list the TRaSH Guides store: %w", err)
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
			names["commits/"+e.Name()] = true
		}
	}
	out := make([]index, 0, len(names))
	for name := range names {
		var idx index
		if err := readJSON(s.open, name, &idx); err != nil {
			return nil, err
		}
		out = append(out, index{Commit: idx.Commit, Date: idx.Date})
	}
	slices.SortFunc(out, func(a, b index) int { return cmp.Compare(a.Commit, b.Commit) })
	return out, nil
}

// open reads name from the store, or from the bundle when the store lacks
// it.
func (s *Store) open(name string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(s.dir, filepath.FromSlash(name)))
	if err == nil {
		return b, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read the TRaSH Guides store's %s: %w", name, err)
	}
	files, berr := bundleFiles()
	if berr != nil {
		return nil, fmt.Errorf("read the bundled TRaSH Guides snapshot: %w", berr)
	}
	if b, ok := files[name]; ok {
		return b, nil
	}
	return nil, fmt.Errorf("TRaSH Guides store %s: %w", name, fs.ErrNotExist)
}
