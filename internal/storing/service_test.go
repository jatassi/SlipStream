package storing

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/media"
	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1/storagev1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

var node = role.NodeID{UUID: storage.NewUUID()}

func remoteOf(s *Store) Remote {
	return func(role.NodeID) storagev1connect.StorageServiceHandler { return s }
}

func foldersOf(s *Store) Folders {
	return func(role.NodeID) storagev1connect.FolderServiceHandler { return s }
}

func folderErr(t *testing.T, err error) *FolderError {
	t.Helper()
	fe, ok := errors.AsType[*FolderError](err)
	if !ok {
		t.Fatalf("error = %v, want a *FolderError", err)
	}
	return fe
}

func notReady(t *testing.T, err error) *NotReady {
	t.Helper()
	nr, ok := errors.AsType[*NotReady](err)
	if !ok {
		t.Fatalf("error = %v, want a *NotReady", err)
	}
	return nr
}

func TestBrowseTypesEveryError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newTestDisk(t)
		remote := foldersOf(newStore(d))
		base := t.TempDir()
		denied, hung, broken := dir(t, base, "denied"), dir(t, base, "hung"), dir(t, base, "broken")
		d.flag(d.denied, denied)
		d.flag(d.broken, broken)
		release := d.hang(hung)
		defer release()
		for _, c := range []struct {
			path    string
			kind    FolderErrorKind
			text    string
			account string
		}{
			{filepath.Join(base, "gone"), FolderNotFound, "gone", ""},
			{write(t, filepath.Join(base, "notes.txt"), "x"), FolderNotAFolder, "not a folder", ""},
			{denied, FolderDenied, "permission denied", "media"},
			{hung, FolderUnresponsive, "hasn't responded within 10s", ""},
			{broken, FolderIO, "input/output error", ""},
		} {
			_, err := remote.Browse(t.Context(), node, c.path, false, 0)
			fe := folderErr(t, err)
			if fe.Kind != c.kind || !strings.Contains(fe.Text, c.text) || fe.Account != c.account {
				t.Errorf("Browse %s = %+v, want %v with %q and account %q", c.path, fe, c.kind, c.text, c.account)
			}
		}
	})
}

func TestBrowseShowsLinksAndUnreadableFolders(t *testing.T) {
	d := newTestDisk(t)
	base := t.TempDir()
	d.volumes[base] = Volume{ID: "fs-1", Name: "Media", Mount: base, Kind: Local, Total: 100, Free: 40}
	for _, name := range []string{"Season 10", "Season 2", "season 1", ".cache", "@eaDir", "Locked"} {
		dir(t, base, name)
	}
	write(t, filepath.Join(base, "notes.txt"), "x")
	d.flag(d.unreadable, filepath.Join(base, "Locked"))
	var want []Folder
	wantHidden := 2
	if nativeStyle == Windows {
		want, wantHidden = append(want, Folder{".cache", filepath.Join(base, ".cache"), true}), 1
	}
	want = append(want, []Folder{
		{"Locked", filepath.Join(base, "Locked"), false},
		{"season 1", filepath.Join(base, "season 1"), true},
		{"Season 2", filepath.Join(base, "Season 2"), true},
		{"Season 10", filepath.Join(base, "Season 10"), true},
	}...)
	if err := os.Symlink(dir(t, t.TempDir(), "Elsewhere"), filepath.Join(base, "Shortcut")); err == nil {
		want = append(want, Folder{"Shortcut", filepath.Join(base, "Shortcut"), true})
	} else {
		t.Logf("no symlink on this runner: %v", err)
	}
	remote := foldersOf(newStore(d))

	l, err := remote.Browse(t.Context(), node, base, false, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(l.Folders, want) {
		t.Errorf("folders = %v, want %v", l.Folders, want)
	}
	if l.Hidden != wantHidden {
		t.Errorf("hidden = %d, want %d", l.Hidden, wantHidden)
	}
	if l.Path != base || l.Volume == nil || l.Volume.ID != "fs-1" || l.Volume.Kind != Local {
		t.Errorf("listing = path %q volume %+v, want %q on fs-1", l.Path, l.Volume, base)
	}
	if parent, _ := styleHere.Parent(base); l.Parent != parent {
		t.Errorf("parent = %q, want %q", l.Parent, parent)
	}
	if segs := l.Segments; len(segs) < 2 || segs[len(segs)-1].Path != base || segs[len(segs)-1].Name != filepath.Base(base) {
		t.Errorf("segments = %v, want them to end at %s", segs, base)
	}

	shown, err := remote.Browse(t.Context(), node, base, true, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(shown.Folders) != len(want)+wantHidden || shown.Hidden != 0 {
		t.Errorf("with hidden shown: %d folders and %d hidden, want %d and 0", len(shown.Folders), shown.Hidden, len(want)+wantHidden)
	}
}

func TestBrowsePlacesListTheRootsFirst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := newTestDisk(t)
		d.host.Service = true
		d.places = []Place{{Name: "C:", Path: `C:\`, Kind: Local, Free: 5, Total: 9}, {Name: `\\nas\media`, Path: `\\nas\media\`, Kind: Network}}
		id := storage.NewUUID()
		folder := marked(t, id)
		d.volumes[folder] = Volume{ID: "fs-1", Kind: Removable, Total: 100, Free: 40}
		s := newStore(d)
		running(t, s, intentOf(rootAt(id, folder, false))).next(t)

		l, err := foldersOf(s).Browse(t.Context(), node, "", false, 0)
		if err != nil {
			t.Fatal(err)
		}
		want := append([]Place{{Name: folder, Path: folder, Kind: Removable, Free: 40, Total: 100, Root: id}}, d.places...)
		if !slices.Equal(l.Places, want) || !l.Service {
			t.Errorf("places = %+v service %v, want %+v on a service", l.Places, l.Service, want)
		}
	})
}

// listing is a Disk that only lists, for path rules this machine's
// folders can't play.
type listing struct {
	Disk
	style   PathStyle
	folders map[string][]string
	files   map[string][]string
}

type folderInfo struct{}

func (folderInfo) Dir() bool          { return true }
func (folderInfo) Size() int64        { return 0 }
func (folderInfo) ModTime() time.Time { return time.Time{} }
func (folderInfo) Same(Info) bool     { return false }
func (folderInfo) FileID() []byte     { return nil }
func (folderInfo) Volume() string     { return "" }

func (l listing) Host() Host { return Host{Style: l.style} }

func (listing) Volume(context.Context, string) (Volume, error) {
	return Volume{}, errors.ErrUnsupported
}

func (l listing) Stat(_ context.Context, p string) (Info, error) {
	if _, ok := l.folders[p]; !ok {
		return nil, &fs.PathError{Op: "stat", Path: p, Err: fs.ErrNotExist}
	}
	return folderInfo{}, nil
}

func (l listing) ReadDir(_ context.Context, p string) ([]Entry, error) {
	var es []Entry
	for _, name := range l.folders[p] {
		es = append(es, Entry{Name: name, Dir: true, Hidden: hidden(l.style, name, 0), Readable: true})
	}
	for _, name := range l.files[p] {
		es = append(es, Entry{Name: name, Hidden: hidden(l.style, name, 0), Readable: true})
	}
	return es, nil
}

func TestBrowseForADatabaseListsItsDBFiles(t *testing.T) {
	remote := foldersOf(NewStore(Config{Disk: listing{style: Windows,
		folders: map[string][]string{`C:\Users\jack\AppData\Local\SlipStream`: {"logs"}},
		files: map[string][]string{`C:\Users\jack\AppData\Local\SlipStream`: {
			"slipstream.db", "slipstream.db-wal", "Old.DB", "config.yaml", "slipstream_dev.db",
		}},
	}, Timings: Timings{Stat: time.Second}}))
	at := `C:\Users\jack\AppData\Local\SlipStream`
	for _, c := range []struct {
		purpose Purpose
		want    []DatabaseFile
	}{
		{PurposeDatabase, []DatabaseFile{
			{Name: "Old.DB", Path: at + `\Old.DB`},
			{Name: "slipstream.db", Path: at + `\slipstream.db`},
			{Name: "slipstream_dev.db", Path: at + `\slipstream_dev.db`},
		}},
		{0, nil},
	} {
		l, err := remote.Browse(t.Context(), node, at, false, c.purpose)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(l.Files, c.want) || len(l.Folders) != 1 {
			t.Errorf("Browse for %d = files %+v, folders %+v; want files %+v and the logs folder", c.purpose, l.Files, l.Folders, c.want)
		}
	}
}

func TestSuggestKeepsTheTypedSeparators(t *testing.T) {
	many := make([]string, 0, 30)
	for i := range 30 {
		many = append(many, fmt.Sprintf("Show %d", i))
	}
	windows := foldersOf(NewStore(Config{Disk: listing{style: Windows, folders: map[string][]string{
		`D:\`:       {"Media", "meetings", "Maps", "$RECYCLE.BIN"},
		`D:\Media`:  {"Movies", "Mixes", "TV"},
		`D:\Shows`:  many,
		`\\nas\tv\`: {"Anime", "Archive"},
	}}, Timings: Timings{Stat: time.Second}}))
	unix := foldersOf(NewStore(Config{Disk: listing{style: Unix, folders: map[string][]string{
		"/srv": {"media", "Media2", ".snapshots"},
	}}, Timings: Timings{Stat: time.Second}}))
	for _, c := range []struct {
		remote Folders
		typed  string
		want   []string
	}{
		{windows, `D:/Me`, []string{"D:/Media", "D:/meetings"}},
		{windows, `d:\me`, []string{`d:\Media`, `d:\meetings`}},
		{windows, `D:\Media/m`, []string{`D:\Media/Mixes`, `D:\Media/Movies`}},
		{windows, `\\nas\tv\A`, []string{`\\nas\tv\Anime`, `\\nas\tv\Archive`}},
		{windows, `D:\Gone\x`, nil},
		{windows, `D:`, nil},
		{windows, `D:/Shows/Show `, append(append([]string{}, prefixed("D:/Shows/", many[:2])...), prefixed("D:/Shows/", natural(many)[2:25])...)},
		{unix, "/srv/me", []string{"/srv/media", "/srv/Media2"}},
		{unix, "/srv/.s", []string{"/srv/.snapshots"}},
	} {
		got, err := c.remote.Suggest(t.Context(), node, c.typed)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("Suggest(%q) = %q, want %q", c.typed, got, c.want)
		}
	}
}

func natural(names []string) []string {
	out := slices.Clone(names)
	slices.SortFunc(out, naturalOrder)
	return out
}

func prefixed(prefix string, names []string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		out = append(out, prefix+n)
	}
	return out
}

func TestMakeFolderMakesOneNamedFolder(t *testing.T) {
	d := newTestDisk(t)
	remote := foldersOf(newStore(d))
	parent := t.TempDir()

	got, err := remote.MakeFolder(t.Context(), node, parent, "Movies")
	if want := filepath.Join(parent, "Movies"); err != nil || got != want {
		t.Fatalf("MakeFolder = %q, %v; want %q", got, err, want)
	}
	if fi, err := os.Stat(got); err != nil || !fi.IsDir() {
		t.Fatalf("no folder at %s: %v", got, err)
	}
	if _, err := remote.MakeFolder(t.Context(), node, parent, "Movies"); !errors.Is(err, fs.ErrExist) {
		t.Errorf("making it again = %v, want it exists", err)
	}
	for _, name := range []string{"", "..", "a/b"} {
		if _, err := remote.MakeFolder(t.Context(), node, parent, name); !errors.Is(err, ErrInvalid) {
			t.Errorf("MakeFolder(%q) = %v, want invalid", name, err)
		}
	}
	if _, err := remote.Browse(t.Context(), node, "Movies", false, 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("Browse of a relative path = %v, want invalid", err)
	}
	_, err = remote.MakeFolder(t.Context(), node, filepath.Join(parent, "gone"), "Movies")
	if fe := folderErr(t, err); fe.Kind != FolderNotFound {
		t.Errorf("MakeFolder in a missing parent = %v, want not found", fe.Kind)
	}
}

func TestCheckReasons(t *testing.T) {
	d := newTestDisk(t)
	downloads := dir(t, t.TempDir(), "downloads")
	d.downloads = []string{dir(t, downloads, "incoming")}
	base := t.TempDir()
	d.volumes[base] = Volume{ID: "fs-1", Kind: Local, Total: 100, Free: 40}
	movies, tv := storage.NewUUID(), storage.NewUUID()
	moviesAt := dir(t, base, "movies")
	readOnly := dir(t, base, "read-only")
	d.flag(d.readOnly, readOnly)
	others := []Other{{movies, moviesAt}}
	remote := foldersOf(newStore(d))
	for _, c := range []struct {
		name   string
		path   string
		reason Reason
		root   storage.UUID
	}{
		{"relative", "media/tv", ReasonNotAbsolute, storage.UUID{}},
		{"missing", filepath.Join(base, "gone"), ReasonNotFound, storage.UUID{}},
		{"a file", write(t, filepath.Join(base, "notes.txt"), "x"), ReasonNotAFolder, storage.UUID{}},
		{"inside a root", dir(t, moviesAt, "new"), ReasonInsideRoot, movies},
		{"a root itself", moviesAt, ReasonInsideRoot, movies},
		{"containing a root", base, ReasonContainsRoot, movies},
		{"inside data", dir(t, d.host.Data, "x"), ReasonInsideData, storage.UUID{}},
		{"containing downloads", downloads, ReasonContainsDownloads, storage.UUID{}},
		{"read-only", readOnly, ReasonUnwritable, storage.UUID{}},
	} {
		got, err := remote.Check(t.Context(), node, c.path, PurposeRoot, others)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got.Refusal == nil || got.Refusal.Reason != c.reason || got.Refusal.Root != c.root {
			t.Errorf("%s: refusal = %+v, want %v naming %v", c.name, got.Refusal, c.reason, c.root)
		}
	}

	tvAt := dir(t, base, "tv")
	write(t, filepath.Join(tvAt, MarkerName), tv.String())
	got, err := remote.Check(t.Context(), node, tvAt+string(filepath.Separator), PurposeRoot, others)
	if err != nil {
		t.Fatal(err)
	}
	if got.Refusal != nil || got.Path != tvAt || got.Marker != tv || got.Volume == nil || got.Volume.ID != "fs-1" {
		t.Errorf("Check of a usable folder = %+v, want usable at %s, marker %s, on fs-1", got, tvAt, tv)
	}
	if es, _ := os.ReadDir(tvAt); len(es) != 1 {
		t.Errorf("Check left %d entries in the folder, want only the marker", len(es))
	}
}

func TestARootMayNotOverlapAHeldSaveFolder(t *testing.T) {
	d := newTestDisk(t)
	base := t.TempDir()
	saveAt := dir(t, base, "seeding", "Film.2024")
	folders := foldersOf(newStore(d))
	check := func(path string) *Refusal {
		t.Helper()
		got, err := folders.Check(t.Context(), node, path, PurposeRoot, nil)
		if err != nil {
			t.Fatal(err)
		}
		return got.Refusal
	}
	if r := check(saveAt); r != nil {
		t.Fatalf("a folder no torrent holds = %+v, want usable", r)
	}

	d.downloads = append(d.downloads, saveAt)
	for _, c := range []struct {
		name, path string
		reason     Reason
	}{
		{"the save folder", saveAt, ReasonInsideDownloads},
		{"inside the save folder", dir(t, saveAt, "Extras"), ReasonInsideDownloads},
		{"containing the save folder", filepath.Join(base, "seeding"), ReasonContainsDownloads},
	} {
		if r := check(c.path); r == nil || r.Reason != c.reason {
			t.Errorf("%s once a torrent holds it: refusal = %+v, want %v", c.name, r, c.reason)
		}
	}
}

func TestCheckForDownloads(t *testing.T) {
	d := newTestDisk(t)
	base := t.TempDir()
	d.volumes[base] = Volume{ID: "fs-1", Kind: Local}
	share := dir(t, base, "share")
	d.volumes[share] = Volume{ID: "nas", Kind: Network}
	held := storage.NewUUID()
	heldAt := marked(t, held)
	d.volumes[heldAt] = Volume{ID: "fs-2", Kind: Local}
	readOnly := dir(t, base, "read-only")
	d.flag(d.readOnly, readOnly)
	s := newStore(d)
	running(t, s, intentOf(rootAt(held, heldAt, false))).next(t)
	sent := storage.NewUUID()
	others := []Other{{sent, dir(t, base, "sent")}}
	folders := foldersOf(s)
	for _, c := range []struct {
		name   string
		path   string
		reason Reason
		root   storage.UUID
	}{
		{"inside a root the Node holds", dir(t, heldAt, "incoming"), ReasonInsideRoot, held},
		{"containing a root the Node holds", filepath.Dir(heldAt), ReasonContainsRoot, held},
		{"on a network share", dir(t, share, "torrents"), ReasonNetworkShare, storage.UUID{}},
		{"read-only", readOnly, ReasonUnwritable, storage.UUID{}},
	} {
		got, err := folders.Check(t.Context(), node, c.path, PurposeDownloads, others)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got.Refusal == nil || got.Refusal.Reason != c.reason || got.Refusal.Root != c.root {
			t.Errorf("%s: refusal = %+v, want %v naming %v", c.name, got.Refusal, c.reason, c.root)
		}
	}
	for name, path := range map[string]string{
		"inside the data folder":      dir(t, d.host.Data, "downloads"),
		"the downloads folder":        d.downloads[0],
		"a root the Controller named": others[0].Path,
	} {
		got, err := folders.Check(t.Context(), node, path, PurposeDownloads, others)
		if err != nil || got.Refusal != nil {
			t.Errorf("%s: Check = %+v, %v, want usable", name, got, err)
		}
	}
}

func TestCheckForBackupsAndTheScratchFolder(t *testing.T) {
	d := newTestDisk(t)
	base := t.TempDir()
	downloads := dir(t, base, "downloads")
	d.downloads = []string{downloads}
	dir(t, d.backups)
	backupsAt := filepath.Dir(d.backups)
	held := storage.NewUUID()
	heldAt := marked(t, held)
	readOnly := dir(t, base, "read-only")
	d.flag(d.readOnly, readOnly)
	s := newStore(d)
	running(t, s, intentOf(rootAt(held, heldAt, false))).next(t)
	folders := foldersOf(s)
	both := []Purpose{PurposeBackups, PurposeConverting}
	for _, c := range []struct {
		name     string
		path     string
		purposes []Purpose
		reason   Reason
		root     storage.UUID
	}{
		{"inside a root the Node holds", dir(t, heldAt, "converting"), both, ReasonInsideRoot, held},
		{"a root the Node holds", heldAt, both, ReasonInsideRoot, held},
		{"containing a root the Node holds", filepath.Dir(heldAt), both, ReasonContainsRoot, held},
		{"inside a download folder", dir(t, downloads, "converting"), both, ReasonInsideDownloads, storage.UUID{}},
		{"containing a download folder", base, both, ReasonContainsDownloads, storage.UUID{}},
		{"read-only", readOnly, both, ReasonUnwritable, storage.UUID{}},
		{"inside the Backups folder", dir(t, d.backups, "converting"), []Purpose{PurposeConverting}, ReasonInsideBackups, storage.UUID{}},
		{"the Backups folder", d.backups, []Purpose{PurposeConverting}, ReasonInsideBackups, storage.UUID{}},
		{"containing the Backups folder", backupsAt, []Purpose{PurposeConverting}, ReasonContainsBackups, storage.UUID{}},
		{"the Backups folder", d.backups, []Purpose{PurposeBackups}, 0, storage.UUID{}},
		{"inside the data folder", dir(t, d.host.Data, "converting"), both, 0, storage.UUID{}},
		{"beside the download folder", dir(t, base, "converting"), both, 0, storage.UUID{}},
	} {
		for _, purpose := range c.purposes {
			got, err := folders.Check(t.Context(), node, c.path, purpose, nil)
			if err != nil {
				t.Fatalf("%s %s: %v", purpose, c.name, err)
			}
			var reason Reason
			var root storage.UUID
			if got.Refusal != nil {
				reason, root = got.Refusal.Reason, got.Refusal.Root
			}
			if reason != c.reason || root != c.root {
				t.Errorf("%s %s: refusal = %+v, want reason %d naming %v", purpose, c.name, got.Refusal, c.reason, c.root)
			}
		}
	}
}

func TestCheckForAClientFolder(t *testing.T) {
	d := newTestDisk(t)
	base := t.TempDir()
	share := dir(t, base, "share")
	d.volumes[share] = Volume{ID: "nas", Kind: Network}
	held := storage.NewUUID()
	heldAt := marked(t, held)
	readOnly := dir(t, base, "read-only")
	d.flag(d.readOnly, readOnly)
	s := newStore(d)
	running(t, s, intentOf(rootAt(held, heldAt, false))).next(t)
	folders := foldersOf(s)
	for _, c := range []struct {
		name   string
		path   string
		reason Reason
		root   storage.UUID
	}{
		{"missing", filepath.Join(base, "gone"), ReasonNotFound, storage.UUID{}},
		{"inside a root the Node holds", dir(t, heldAt, "torrents"), ReasonInsideRoot, held},
		{"containing a root the Node holds", filepath.Dir(heldAt), ReasonContainsRoot, held},
	} {
		got, err := folders.Check(t.Context(), node, c.path, PurposeClientFolder, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if got.Refusal == nil || got.Refusal.Reason != c.reason || got.Refusal.Root != c.root {
			t.Errorf("%s: refusal = %+v, want %v naming %v", c.name, got.Refusal, c.reason, c.root)
		}
	}
	for name, path := range map[string]string{
		"on a network share": dir(t, share, "torrents"),
		"read-only":          readOnly,
	} {
		got, err := folders.Check(t.Context(), node, path, PurposeClientFolder, nil)
		if err != nil || got.Refusal != nil {
			t.Errorf("%s: Check = %+v, %v, want usable", name, got, err)
		}
		if es, _ := os.ReadDir(path); len(es) != 0 {
			t.Errorf("%s: Check left %d entries in the folder, want it never written", name, len(es))
		}
	}
}

func TestAClientFolderTheNodeDeletesFromMustBeWritable(t *testing.T) {
	d := newTestDisk(t)
	base := t.TempDir()
	writable := dir(t, base, "writable")
	readOnly := dir(t, base, "read-only")
	d.flag(d.readOnly, readOnly)
	s := newStore(d)
	running(t, s, intentOf()).next(t)
	if got, err := s.JudgeClientFolder(t.Context(), readOnly, true); err != nil || got.Refusal == nil || got.Refusal.Reason != ReasonUnwritable {
		t.Errorf("read-only, write = %+v, %v, want %v", got, err, ReasonUnwritable)
	}
	for name, c := range map[string]struct {
		path  string
		write bool
	}{"writable": {writable, true}, "read-only, no write": {readOnly, false}} {
		if got, err := s.JudgeClientFolder(t.Context(), c.path, c.write); err != nil || got.Refusal != nil {
			t.Errorf("%s: JudgeClientFolder = %+v, %v, want usable", name, got, err)
		}
		if es, _ := os.ReadDir(c.path); len(es) != 0 {
			t.Errorf("%s: left %d entries in the folder, want none", name, len(es))
		}
	}
}

func TestVerifyFindsMissingFilesInBatches(t *testing.T) {
	d := newTestDisk(t)
	folder := t.TempDir()
	files := make([]Recorded, 0, 1201)
	for i := range 1201 {
		rel := fmt.Sprintf("Show/S01E%04d.mkv", i)
		files = append(files, Recorded{Sits: mustRel(t, rel), Size: 4})
		if i != 7 && i != 1100 {
			write(t, filepath.Join(folder, filepath.FromSlash(rel)), "film")
		}
	}
	write(t, filepath.Join(folder, "Show", "S01E0600.mkv"), "a longer film")
	s := newStore(d)
	var progress []int
	missing, err := remoteOf(s).Verify(t.Context(), node, folder, files, func(n int) { progress = append(progress, n) })
	if err != nil {
		t.Fatal(err)
	}
	want := []MissingFile{{7, FileMissing}, {600, SizeDiffers}, {1100, FileMissing}}
	if !slices.Equal(missing, want) {
		t.Errorf("missing = %v, want %v", missing, want)
	}
	if !slices.Equal(progress, []int{500, 1000, 1201}) {
		t.Errorf("progress = %v, want [500 1000 1201]", progress)
	}
	req := &storagev1.VerifyRequest{At: &storagev1.VerifyRequest_Path{Path: folder}}
	for range 501 {
		req.Files = append(req.Files, &storagev1.Recorded{Path: "a.mkv"})
	}
	if _, err := s.Verify(t.Context(), req); rpc.CodeOf(err) != rpc.CodeInvalidArgument {
		t.Errorf("a batch of 501 = %v, want invalid argument", err)
	}
}

func TestVerifyFindsMovingFilesAtEitherPlace(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "moved", "next.mkv"), "film")
	write(t, filepath.Join(folder, "short", "next.mkv"), "fil")
	write(t, filepath.Join(folder, "stayed", "sits.mkv"), "fil")
	write(t, filepath.Join(folder, "stayed", "next.mkv"), "film")
	var files []Recorded
	for _, dir := range []string{"moved", "short", "stayed", "gone"} {
		files = append(files, Recorded{Sits: mustRel(t, dir+"/sits.mkv"), Next: mustRel(t, dir+"/next.mkv"), Size: 4})
	}
	missing, err := remoteOf(newStore(newTestDisk(t))).Verify(t.Context(), node, folder, files, func(int) {})
	if err != nil {
		t.Fatal(err)
	}
	want := []MissingFile{{1, SizeDiffers}, {2, SizeDiffers}, {3, FileMissing}}
	if !slices.Equal(missing, want) {
		t.Errorf("missing = %v, want %v", missing, want)
	}
}

type placing struct {
	disk   *testDisk
	store  *Store
	holder *holder
	remote Remote
	at     At
	folder string
	hash   bencode.InfoHash
}

func newPlacing(t *testing.T, draining bool) placing {
	t.Helper()
	d := newTestDisk(t)
	id := storage.NewUUID()
	p := placing{disk: d, at: At{Node: node, Root: id}, folder: marked(t, id), hash: bencode.InfoHash{1}}
	p.store = NewStore(Config{Disk: d, Payloads: payloads{p.hash: write(t, filepath.Join(t.TempDir(), "heat.mkv"), "film")}, Timings: Timings{Stat: 10 * time.Second},
		RemoveRetry: 100 * time.Millisecond, RemoveBound: 10 * time.Second})
	p.holder = running(t, p.store, intentOf(rootAt(id, p.folder, false)))
	p.holder.next(t)
	if draining {
		p.holder.send(role.Snapshot[*storagev1.Intent]{Intent: intentOf(rootAt(id, p.folder, false)), Standing: role.Live, Draining: true})
		p.holder.next(t)
	}
	p.remote = remoteOf(p.store)
	return p
}

func (p placing) payload() Payload { return Payload{InfoHash: p.hash} }

func TestPlaceConvergesOnRepeat(t *testing.T) {
	for _, c := range []struct {
		name              string
		linkErr, cloneErr error
		first, again      Step
	}{
		{"link", nil, nil, Link, Link},
		{"clone", ErrCrossDevice, nil, Clone, Copy},
		{"copy", ErrCrossDevice, errors.ErrUnsupported, Copy, Copy},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := newPlacing(t, false)
				p.disk.linkErr, p.disk.cloneErr = c.linkErr, c.cloneErr
				for i, want := range []Step{c.first, c.again} {
					placed, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
					if err != nil || placed.Size != 4 || placed.Step != want {
						t.Fatalf("Place %d = %+v, %v; want 4 bytes by %s", i+1, placed, err, want)
					}
				}
				placed := filepath.Join(p.folder, HoldingDir, "0190.mkv")
				if b, err := os.ReadFile(placed); err != nil || string(b) != "film" {
					t.Errorf("the placed file holds %q, %v", b, err)
				}
				if _, err := os.Stat(placed + ".part"); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("a .part file stayed: %v", err)
				}
			})
		})
	}
}

func TestPlaceLeavesAnotherFileAtTheTarget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		write(t, filepath.Join(p.folder, HoldingDir, "taken.mkv"), "another film")
		if _, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/taken.mkv"), true); !errors.Is(err, ErrOccupied) {
			t.Errorf("Place onto another file = %v, want ErrOccupied", err)
		}
		if b, err := os.ReadFile(filepath.Join(p.folder, HoldingDir, "taken.mkv")); err != nil || string(b) != "another film" {
			t.Errorf("the file Place found there holds %q, %v; want it untouched", b, err)
		}
	})
}

func TestALinkRefusedOnOneVolumeStopsTheLadder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, refusal := range []error{syscall.EACCES, syscall.EROFS, ErrNoSpace} {
			p := newPlacing(t, false)
			p.disk.linkErr = refusal
			to := filepath.Join(p.folder, HoldingDir, "0190.mkv")
			_, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
			if err == nil || !strings.Contains(err.Error(), refusal.Error()) {
				t.Errorf("Place whose link fails with %v = %v, want that error", refusal, err)
			}
			if n := p.disk.count("clone", to) + p.disk.count("create", to+".part"); n != 0 {
				t.Errorf("link failed with %v: %d clones or copies tried, want none", refusal, n)
			}
			if _, err := os.Stat(to); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("link failed with %v: a file is at the target: %v", refusal, err)
			}
		}
	})
}

func TestAnUnsupportedCloneCopiesOnlyWithAllowCopy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		p.disk.linkErr, p.disk.cloneErr = ErrCrossDevice, errors.ErrUnsupported
		rel, to := mustRel(t, HoldingDir+"/0190.mkv"), filepath.Join(p.folder, HoldingDir, "0190.mkv")
		_, err := p.remote.Place(t.Context(), p.at, p.payload(), rel, false)
		if nc, ok := errors.AsType[*NeedsCopyError](err); !ok || nc.Size != 4 {
			t.Fatalf("Place without allowCopy = %v, want NeedsCopy of 4 bytes", err)
		}
		if n := p.disk.count("create", to+".part"); n != 0 {
			t.Errorf("Place without allowCopy wrote %d copies, want none", n)
		}
		if _, err := os.Stat(to); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("Place without allowCopy left a file at the target: %v", err)
		}
		placed, err := p.remote.Place(t.Context(), p.at, p.payload(), rel, true)
		if err != nil || placed.Step != Copy {
			t.Fatalf("Place with allowCopy = %+v, %v; want a copy", placed, err)
		}
		if p.disk.count("create", to+".part") != 1 || p.disk.count("rename", to) != 1 || p.disk.count("create", to) != 0 {
			t.Errorf("the copy wrote %d .part files and renamed %d onto the target, writing %d there directly; want one .part renamed",
				p.disk.count("create", to+".part"), p.disk.count("rename", to), p.disk.count("create", to))
		}
	})
}

func TestACloneOnAFullVolumeNeedsSpace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		p.disk.linkErr, p.disk.cloneErr = ErrCrossDevice, ErrNoSpace
		_, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
		if _, ok := errors.AsType[*NeedsSpaceError](err); !ok {
			t.Fatalf("Place whose clone fills the volume = %v, want NeedsSpace", err)
		}
		if n := p.disk.count("create", filepath.Join(p.folder, HoldingDir, "0190.mkv.part")); n != 0 {
			t.Errorf("a full clone fell through to %d copies, want none", n)
		}
	})
}

func TestMoveRemoveAndListActOnTheRoot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		holding := mustRel(t, HoldingDir+"/0190.mkv")
		placed, err := p.remote.Place(t.Context(), p.at, p.payload(), holding, true)
		if err != nil {
			t.Fatal(err)
		}
		names, err := p.remote.List(t.Context(), p.at, Holding)
		if err != nil || !slices.Equal(names, []string{"0190.mkv"}) {
			t.Errorf("List holding = %v, %v; want [0190.mkv]", names, err)
		}
		if names, err := p.remote.List(t.Context(), p.at, Staging); err != nil || len(names) != 0 {
			t.Errorf("List of a staging folder never made = %v, %v; want none", names, err)
		}
		final := mustRel(t, "Heat (1995)/Heat (1995).mkv")
		for range 2 {
			if moved, err := p.remote.Move(t.Context(), p.at, holding, final, false, media.DefaultVideos); err != nil || moved.Size != 4 || moved.Seen.ID.IsZero() || !moved.Seen.Same(placed.Seen) {
				t.Fatalf("Move = %+v, %v; want the placed file %+v, 4 bytes", moved, err, placed)
			}
		}
		if err := p.remote.Remove(t.Context(), p.at, final); err != nil {
			t.Fatal(err)
		}
		if err := p.remote.Remove(t.Context(), p.at, final); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("removing it again = %v, want fs.ErrNotExist", err)
		}
	})
}

func TestRemoveAllRemovesAStagingFolderOnRepeat(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		write(t, filepath.Join(p.folder, StagingDir, "0190", "0.part"), "film")
		write(t, filepath.Join(p.folder, StagingDir, "0190", "1.part"), "film")
		for range 2 {
			if err := p.remote.RemoveAll(t.Context(), p.at, mustRel(t, StagingDir+"/0190")); err != nil {
				t.Fatal(err)
			}
		}
		if names, err := p.remote.List(t.Context(), p.at, Staging); err != nil || len(names) != 0 {
			t.Errorf("List staging after RemoveAll = %v, %v; want none", names, err)
		}
	})
}

func TestAPlacementIntoAFolderThatStoppedTakingWritesIsNotReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		p.disk.linkErr = ErrCrossDevice
		holding := dir(t, p.folder, HoldingDir)
		p.disk.mu.Lock()
		p.disk.readOnly[p.folder], p.disk.readOnly[holding] = true, true
		p.disk.mu.Unlock()
		_, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
		if nr := notReady(t, err); nr.State != Unwritable {
			t.Errorf("Place into a read-only root = %+v, want unwritable", nr)
		}
	})
}

func TestPlaceRefusesWhileDraining(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, true)
		_, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
		if nr := notReady(t, err); !nr.Draining {
			t.Errorf("Place while draining = %+v, want draining", nr)
		}
		if _, err := p.store.Local(t.Context(), p.at.Root, mustRel(t, StagingDir+"/0190.part")); err == nil {
			t.Error("staging for a Transfer while draining was allowed")
		}
		write(t, filepath.Join(p.folder, HoldingDir, "0180.mkv"), "film")
		if _, err := p.remote.Move(t.Context(), p.at, mustRel(t, HoldingDir+"/0180.mkv"), mustRel(t, "Heat/Heat.mkv"), false, media.DefaultVideos); err != nil {
			t.Errorf("Move while draining = %v, want the existing file moved", err)
		}
	})
}

func TestAWriteReReadsTheMarker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := newPlacing(t, false)
		if err := os.Remove(filepath.Join(p.folder, MarkerName)); err != nil {
			t.Fatal(err)
		}
		_, err := p.remote.Place(t.Context(), p.at, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
		if nr := notReady(t, err); nr.State != Unmounted {
			t.Errorf("Place into a folder that lost its marker = %+v, want unmounted", nr)
		}
		if _, err := os.Stat(filepath.Join(p.folder, HoldingDir)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("bytes landed in a folder without its marker: %v", err)
		}
		checkStates(t, p.holder.next(t), map[storage.UUID]RootState{p.at.Root: Unmounted})

		_, err = p.remote.Place(t.Context(), At{Node: node, Root: storage.NewUUID()}, p.payload(), mustRel(t, HoldingDir+"/0190.mkv"), true)
		if nr := notReady(t, err); !nr.Unknown {
			t.Errorf("Place into a root not in the intent = %+v, want unknown", nr)
		}
	})
}
