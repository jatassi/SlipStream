package trash

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"
)

// Snapshot is TRaSH Guides' data at one commit, read into typed values.
type Snapshot struct {
	Commit string
	Date   time.Time
	guides map[App]*Guide
}

// Guide is one app's data in a snapshot.
type Guide struct {
	App App
	// Formats, QualityProfiles, Groups and Sizes are by trash_id.
	Formats         map[string]Format
	QualityProfiles map[string]QualityProfile
	Groups          map[string]Group
	Sizes           map[string]Sizes
	// ProfileGroups are the display groups of quality profiles, in order.
	ProfileGroups []ProfileGroup
	// Conflicts are sets of formats, by trash_id, to score only one of.
	Conflicts [][]string
	// Naming is each template by "<section>.<variant>", a nested section's
	// names joined by ".", such as "episodes.standard.default".
	Naming map[string]string
}

func (s *Snapshot) Guide(a App) *Guide { return s.guides[a] }

//go:embed bundle/snapshot.tar.gz
var bundle []byte

// Bundled is the snapshot this release embeds.
var Bundled = sync.OnceValues(func() (*Snapshot, error) {
	files, commit, err := untar(bundle)
	if err != nil {
		return nil, fmt.Errorf("read the bundled TRaSH Guides snapshot: %w", err)
	}
	return read(func(name string) ([]byte, error) {
		b, ok := files[name]
		if !ok {
			return nil, fmt.Errorf("%s: %w", name, fs.ErrNotExist)
		}
		return b, nil
	}, commit)
})

// Read reads the snapshot of commit from fsys, which holds
// commits/<commit>.json and the blobs/<sha> it names.
func Read(fsys fs.FS, commit string) (*Snapshot, error) {
	return read(func(name string) ([]byte, error) { return fs.ReadFile(fsys, name) }, commit)
}

func untar(gz []byte) (files map[string][]byte, commit string, err error) {
	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return nil, "", fmt.Errorf("unzip the bundle: %w", err)
	}
	files = map[string][]byte{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("read the bundle: %w", err)
		}
		b, err := io.ReadAll(tr)
		if err != nil {
			return nil, "", fmt.Errorf("read the bundle's %s: %w", h.Name, err)
		}
		files[h.Name] = b
		if name, ok := strings.CutPrefix(h.Name, "commits/"); ok {
			commit = strings.TrimSuffix(name, ".json")
		}
	}
	if commit == "" {
		return nil, "", errors.New("it holds no commit")
	}
	return files, commit, nil
}

type index struct {
	Commit string            `json:"commit"`
	Date   time.Time         `json:"date"`
	Paths  map[string]string `json:"paths"`
}

// metadata is TRaSH Guides' metadata.json, the paths of each kind of file.
type metadata struct {
	Paths map[App]appPaths `json:"json_paths"`
}

type appPaths struct {
	Formats         []string `json:"custom_formats"`
	Sizes           []string `json:"qualities"`
	Naming          []string `json:"naming"`
	QualityProfiles []string `json:"quality_profiles"`
	Groups          []string `json:"custom_format_groups"`
	ProfileGroups   []string `json:"quality_profile_groups"`
	Conflicts       []string `json:"conflicts"`
}

func read(open func(string) ([]byte, error), commit string) (*Snapshot, error) {
	var idx index
	if err := readJSON(open, "commits/"+commit+".json", &idx); err != nil {
		return nil, err
	}
	blob := func(file string) ([]byte, error) {
		sha, ok := idx.Paths[file]
		if !ok {
			return nil, fmt.Errorf("TRaSH Guides %s has no %s", commit, file)
		}
		return open("blobs/" + sha)
	}
	var meta metadata
	if err := readJSON(blob, "metadata.json", &meta); err != nil {
		return nil, err
	}
	s := &Snapshot{Commit: idx.Commit, Date: idx.Date, guides: map[App]*Guide{}}
	for _, app := range Apps() {
		p, ok := meta.Paths[app]
		if !ok {
			return nil, fmt.Errorf("TRaSH Guides %s's metadata.json lists no %s paths", commit, app)
		}
		g, err := guideOf(app, blob, func(roots []string) []string { return filesUnder(idx.Paths, roots) }, p)
		if err != nil {
			return nil, fmt.Errorf("TRaSH Guides %s %s: %w", commit, app, err)
		}
		s.guides[app] = g
	}
	return s, nil
}

func guideOf(app App, blob func(string) ([]byte, error), under func([]string) []string, p appPaths) (*Guide, error) {
	g := &Guide{App: app}
	var err error
	if g.Formats, err = readAll(blob, under(p.Formats), formatOf(app)); err != nil {
		return nil, err
	}
	if g.QualityProfiles, err = readAll(blob, under(p.QualityProfiles), qualityProfileOf); err != nil {
		return nil, err
	}
	if g.Groups, err = readAll(blob, under(p.Groups), groupOf); err != nil {
		return nil, err
	}
	if g.Sizes, err = readAll(blob, under(p.Sizes), sizesOf); err != nil {
		return nil, err
	}
	if g.ProfileGroups, err = profileGroupsOf(blob, under(p.ProfileGroups)); err != nil {
		return nil, err
	}
	if g.Conflicts, err = conflictsOf(blob, under(p.Conflicts)); err != nil {
		return nil, err
	}
	if g.Naming, err = namingOf(blob, under(p.Naming)); err != nil {
		return nil, err
	}
	return g, nil
}

// filesUnder are the paths of the index that are one of roots or under
// one, in order.
func filesUnder(paths map[string]string, roots []string) []string {
	var out []string
	for _, file := range slices.Sorted(maps.Keys(paths)) {
		if slices.ContainsFunc(roots, func(r string) bool { return file == r || strings.HasPrefix(file, r+"/") }) && path.Ext(file) == ".json" {
			out = append(out, file)
		}
	}
	return out
}

func readJSON(open func(string) ([]byte, error), name string, into any) error {
	b, err := open(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// readAll reads each file with parse, keyed by the trash_id parse answers.
func readAll[T any](blob func(string) ([]byte, error), files []string, parse func([]byte) (string, T, error)) (map[string]T, error) {
	out := make(map[string]T, len(files))
	for _, file := range files {
		b, err := blob(file)
		if err != nil {
			return nil, err
		}
		id, v, err := parse(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if _, ok := out[id]; ok {
			return nil, fmt.Errorf("%s: another file has the trash_id %s", file, id)
		}
		out[id] = v
	}
	return out, nil
}
