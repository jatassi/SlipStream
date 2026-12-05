package trash_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash"
	"github.com/jatassi/slipstream/internal/works"
)

// film names the fixture type's files as a movie type does, so TRaSH
// Guides' Radarr templates pass its save check.
type film struct{ *contenttypetest.Fixture }

func (film) Naming() naming.Declaration {
	return naming.Declaration{
		Tokens: []naming.Token{
			{Name: "Movie Title", Kind: naming.KindTitle, Scope: naming.WorkScope, Example: "Heat"},
			{Name: "Year", Aliases: []string{"Release Year"}, Kind: naming.KindYear, Scope: naming.WorkScope, Example: "1995"},
			{Name: "ImdbId", Kind: naming.KindID, Scope: naming.WorkScope},
			{Name: "TmdbId", Kind: naming.KindID, Scope: naming.WorkScope},
		},
		Folder: "{Movie Title} {(Year)}",
		Files:  []naming.Variant{{Key: "standard", Label: "Movie file", File: "{Movie Title} {(Year)} - {Edition Tag} {Target}", Anchor: naming.FolderAnchor()}},
		Samples: []naming.Sample{
			{Label: "Heat", Work: naming.Set{"Movie Title": naming.Text("Heat"), "Year": naming.Number(1995), "ImdbId": naming.Text("tt0113277"), "TmdbId": naming.Text("949")}},
			{Label: "Nothing known", Missing: true, Work: naming.Set{"Movie Title": naming.Text("Heat")}},
		},
	}
}

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

// idle is a Scheduler that runs nothing and keeps what it was told.
type idle struct {
	cadence setting.Stored[int64]
	soon    []tasks.TaskID
}

func (i *idle) EveryIn(context.Context, storage.Reader[storage.Library], tasks.TaskID) (*int64, error) {
	return i.cadence.Override(), nil
}

func (i *idle) SetCadence(_ context.Context, _ tasks.TaskID, v setting.Stored[int64]) error {
	i.cadence = v
	return nil
}

func (i *idle) Start(context.Context, tasks.Start) (tasks.Started, error) {
	return tasks.Started{}, nil
}

func (i *idle) Soon(id tasks.TaskID) { i.soon = append(i.soon, id) }

// lib is the trash API test world: a library with real formats, Targets,
// naming and files, whose Content Type reads Radarr's data, and snap as
// the current snapshot.
type lib struct {
	db      *storage.DB[storage.Library]
	fx      *contenttypetest.Fixture
	works   *works.Works
	goals   *targets.Targets
	shelf   *files.Files
	cfg     trash.Config
	trash   *trash.Trash
	snap    *trash.Snapshot
	profile targets.Profile
	history *entrytest.Recorder
	tasks   *idle
}

func newLib(t *testing.T) *lib {
	t.Helper()
	db := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), works.Schema(), targets.Schema(), roots.Schema(),
		downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), naming.Schema(), conversions.Schema(), mediaservers.Schema(), trash.Schema())
	fx := contenttypetest.New()
	w, err := works.Open(t.Context(), works.Config{
		Library: db, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: fx}, Source: fx.Source(), Artwork: fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{},
	})
	if err != nil {
		t.Fatal(err)
	}
	goals, err := targets.Open(t.Context(), targets.Config{
		Library: db, Works: w, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: fx}, Changed: discard[targets.Changed]{},
		Subtitled: func(works.TypeID) bool { return false },
	})
	if err != nil {
		t.Fatal(err)
	}
	names := naming.New(naming.Config{
		Library: db, Facets: map[works.TypeID]naming.Facet{contenttypetest.ID: film{fx}}, Describe: w.Describe,
		Budget: roots.SmallestBudget, Changed: discard[naming.Changed]{},
	})
	types := map[works.TypeID]formats.Dialect{contenttypetest.ID: formats.Radarr}
	shelf, err := files.Open(t.Context(), files.Config{
		Library: db, Targets: goals, Grabs: imports.Cells{Grabs: grabs.GrabCells{InStep: func(role.NodeID) bool { return true }}},
		Naming: names, TRaSH: types, Today: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	rec, kept := entrytest.New("trash", trash.Entries())
	l := &lib{db: db, fx: fx, works: w, goals: goals, shelf: shelf, snap: bundled(t), history: kept, tasks: &idle{}}
	l.cfg = trash.Config{
		Library: db, Files: shelf, Naming: names, Types: types, Current: func() (*trash.Snapshot, error) { return l.snap, nil },
		Tasks: l.tasks, History: rec, Changed: discard[trash.Changed]{},
	}
	l.trash = trash.New(l.cfg)
	ps := must(goals.ListProfiles(t.Context(), identity.Admin{}))(t)
	l.profile = ps[slices.IndexFunc(ps, func(p targets.Profile) bool { return p.Default })]
	return l
}

func must[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

var save = files.Mode{Unwanted: files.Delete}

// add adds the quality profile id of Radarr with TRaSH Guides' default
// pick to the fixture type's default Profile.
func (l *lib) add(t *testing.T, id string) trash.Added {
	t.Helper()
	pick := l.snap.Guide(trash.Radarr).DefaultPick(id)
	a := trash.Adding{App: trash.Radarr, QualityProfile: id, Groups: pick.Groups, Optional: pick.Optional, Profiles: []targets.ProfileID{l.profile.ID}}
	added, _, err := l.trash.AddTarget(t.Context(), identity.Admin{}, a, save)
	if err != nil {
		t.Fatal(err)
	}
	return added
}

// check compares the library with the current snapshot and applies every
// Step, as "Apply automatically" does when nothing deletes a file.
func (l *lib) check(t *testing.T) {
	t.Helper()
	p := must(l.trash.Compare(t.Context(), l.snap))(t)
	if _, err := l.trash.Save(t.Context(), identity.Admin{}, p, save, nil); err != nil {
		t.Fatal(err)
	}
}

func (l *lib) change(t *testing.T, c targets.Change) {
	t.Helper()
	if _, err := l.shelf.Change(t.Context(), identity.Admin{}, c, save); err != nil {
		t.Fatal(err)
	}
}

func (l *lib) choose(t *testing.T, cs ...trash.Chosen) {
	t.Helper()
	if _, err := l.trash.Choose(t.Context(), identity.Admin{}, cs, save); err != nil {
		t.Fatal(err)
	}
}

func (l *lib) format(t *testing.T, name string) targets.StoredFormat {
	t.Helper()
	fs := must(l.goals.ListFormats(t.Context(), identity.Admin{}))(t)
	i := slices.IndexFunc(fs, func(f targets.StoredFormat) bool { return f.Name == name })
	if i < 0 {
		t.Fatalf("no Custom Format is named %s", name)
	}
	return fs[i]
}

func (l *lib) target(t *testing.T, id targets.TargetID) targets.Target {
	t.Helper()
	return must(l.goals.GetTarget(t.Context(), identity.Admin{}, id))(t)
}

// mark is the mark of the thing named name.
func (l *lib) mark(t *testing.T, name string) trash.Mark {
	t.Helper()
	ms := must(l.trash.Marks(t.Context()))(t)
	i := slices.IndexFunc(ms, func(m trash.Mark) bool { return m.Name == name })
	if i < 0 {
		t.Fatalf("nothing tracked is named %s", name)
	}
	return ms[i]
}

// bundleFiles is the bundle's snapshot as each TRaSH Guides path's body,
// with the commit's index.
func bundleFiles(t *testing.T) (map[string][]byte, snapshotIndex) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("bundle", "snapshot.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	raw := map[string][]byte{}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if raw[h.Name], err = io.ReadAll(tr); err != nil {
			t.Fatal(err)
		}
	}
	var idx snapshotIndex
	for name, body := range raw {
		if strings.HasPrefix(name, "commits/") {
			if err := json.Unmarshal(body, &idx); err != nil {
				t.Fatal(err)
			}
		}
	}
	out := map[string][]byte{}
	for path, sha := range idx.Paths {
		out[path] = raw["blobs/"+sha]
	}
	return out, idx
}

type snapshotIndex struct {
	Commit string            `json:"commit"`
	Date   time.Time         `json:"date"`
	Paths  map[string]string `json:"paths"`
}

// storeOf is fs in the snapshot store's layout as commit, a day after
// date.
func storeOf(t *testing.T, fs map[string][]byte, commit string, date time.Time) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	idx := snapshotIndex{Commit: commit, Date: date, Paths: map[string]string{}}
	for path, body := range fs {
		sum := sha256.Sum256(body)
		sha := hex.EncodeToString(sum[:])
		idx.Paths[path] = sha
		out["blobs/"+sha] = &fstest.MapFile{Data: body}
	}
	b, err := json.Marshal(idx)
	if err != nil {
		t.Fatal(err)
	}
	out["commits/"+commit+".json"] = &fstest.MapFile{Data: b}
	return out
}

// edited is the bundle with edit applied to its files, a day newer.
func edited(t *testing.T, edit func(fs map[string][]byte)) *trash.Snapshot {
	t.Helper()
	fs, idx := bundleFiles(t)
	edit(fs)
	commit := strings.Repeat("b", 40)
	s, err := trash.Read(storeOf(t, fs, commit, idx.Date.Add(24*time.Hour)), commit)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// formatFile is the path of Radarr's Custom Format with trash_id id.
func formatFile(t *testing.T, fs map[string][]byte, id string) string {
	t.Helper()
	for path, body := range fs {
		if !strings.Contains(path, "/radarr/cf/") {
			continue
		}
		var w struct {
			TrashID string `json:"trash_id"`
		}
		if json.Unmarshal(body, &w) == nil && w.TrashID == id {
			return path
		}
	}
	t.Fatalf("Radarr has no Custom Format %s", id)
	return ""
}

// editJSON rewrites the JSON file at path through edit.
func editJSON(t *testing.T, fs map[string][]byte, path string, edit func(m map[string]any)) {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(fs[path], &m); err != nil {
		t.Fatal(err)
	}
	edit(m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	fs[path] = b
}
