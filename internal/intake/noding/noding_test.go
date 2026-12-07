package noding_test

import (
	"bytes"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/intake/noding"
	intakev1 "github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
	_ "modernc.org/sqlite"
)

func TestV1PlacesFollowV1sRuleOnEveryOS(t *testing.T) {
	for _, c := range []struct {
		goos    string
		environ []string
		want    []string
	}{
		{"windows", []string{`LOCALAPPDATA=C:\Users\jack\AppData\Local`, `HOME=C:\Users\jack`}, []string{`C:\Users\jack\AppData\Local\SlipStream\slipstream.db`}},
		{"windows", []string{`LOCALAPPDATA=`}, nil},
		{"darwin", []string{"HOME=/Users/jack"}, []string{"/Users/jack/Library/Application Support/SlipStream/slipstream.db"}},
		{"linux", []string{"HOME=/home/jack"}, []string{"/home/jack/.local/share/slipstream/slipstream.db", "/home/jack/.config/slipstream/slipstream.db"}},
		{"linux", []string{"HOME=/home/jack", "XDG_CONFIG_HOME=/srv/config"}, []string{"/home/jack/.local/share/slipstream/slipstream.db", "/srv/config/slipstream/slipstream.db"}},
		{"linux", []string{"XDG_CONFIG_HOME=/srv/config"}, []string{"/srv/config/slipstream/slipstream.db"}},
		{"linux", nil, nil},
		{"freebsd", []string{"HOME=/home/jack"}, nil},
	} {
		if got := noding.V1Places(install.Layout{GOOS: c.goos, Environ: c.environ}); !slices.Equal(got, c.want) {
			t.Errorf("V1Places on %s with %q = %q, want %q", c.goos, c.environ, got, c.want)
		}
	}
}

// v1File writes a SlipStream v1 database of more than one chunk at path.
func v1File(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(t.Context(), "CREATE TABLE movies (id INTEGER PRIMARY KEY, poster BLOB NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := db.ExecContext(t.Context(), "INSERT INTO movies (poster) VALUES (randomblob(?))", noding.Chunk/2); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheControllerPullsWhatTheNodeTook(t *testing.T) {
	home := t.TempDir()
	layout := install.Layout{GOOS: runtime.GOOS, Environ: []string{"HOME=" + home, "LOCALAPPDATA=" + home}}
	found := noding.V1Places(layout)[0]
	v1File(t, found)
	taken := filepath.Join(t.TempDir(), "taken")
	if err := os.MkdirAll(taken, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(taken, "left-from-before.db"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	svc, err := noding.New(taken, layout, "jack", storage.DefaultTimings())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(taken, "left-from-before.db")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the snapshot left from before is still there: %v", err)
	}

	f, err := svc.Find(t.Context(), &intakev1.FindRequest{})
	if err != nil || !slices.Equal(f.GetPaths(), []string{found}) || f.GetAccount() != "jack" {
		t.Fatalf("Find = %v, %v; want %s as jack", f, err, found)
	}
	run := storage.NewUUID().String()
	took, err := svc.Take(t.Context(), &intakev1.TakeRequest{RunId: run, Path: found})
	if err != nil {
		t.Fatal(err)
	}
	var pulled bytes.Buffer
	for chunks := 0; int64(pulled.Len()) < took.GetSize(); chunks++ {
		r, err := svc.Read(t.Context(), &intakev1.ReadRequest{RunId: run, Offset: int64(pulled.Len())})
		if err != nil || r.GetSize() != took.GetSize() || len(r.GetData()) > noding.Chunk || chunks > 3 {
			t.Fatalf("Read at %d = %d bytes of %d, %v; want at most a chunk of %d", pulled.Len(), len(r.GetData()), r.GetSize(), err, took.GetSize())
		}
		pulled.Write(r.GetData())
	}
	copied := filepath.Join(t.TempDir(), "run.db")
	if err := os.WriteFile(copied, pulled.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(copied)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM movies").Scan(&n); err != nil || n != 3 {
		t.Errorf("the pulled snapshot holds %d movies, %v; want 3", n, err)
	}

	for range 2 {
		if _, err := svc.Drop(t.Context(), &intakev1.DropRequest{RunId: run}); err != nil {
			t.Fatalf("Drop = %v", err)
		}
	}
	if _, err := svc.Read(t.Context(), &intakev1.ReadRequest{RunId: run}); rpc.CodeOf(err) != rpc.CodeNotFound {
		t.Errorf("Read after Drop = %v, want not found", err)
	}
}

func TestTakeRefusesAFileItCantSnapshot(t *testing.T) {
	svc, err := noding.New(t.TempDir(), install.Layout{GOOS: runtime.GOOS}, "jack", storage.DefaultTimings())
	if err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(t.TempDir(), "notes.db")
	if err := os.WriteFile(notes, bytes.Repeat([]byte("not a database "), 10), 0o600); err != nil {
		t.Fatal(err)
	}
	run := storage.NewUUID().String()
	_, err = svc.Take(t.Context(), &intakev1.TakeRequest{RunId: run, Path: notes})
	if d, ok := rpc.DetailOf[*intakev1.TakeRefused](err); !ok || d.GetReason() != intakev1.TakeRefusal_TAKE_REFUSAL_NOT_A_DATABASE {
		t.Errorf("Take of a text file = %v, want refused as not a database", err)
	}
	_, err = svc.Take(t.Context(), &intakev1.TakeRequest{RunId: run, Path: filepath.Join(t.TempDir(), "gone.db")})
	if rpc.CodeOf(err) != rpc.CodeNotFound {
		t.Errorf("Take of a missing file = %v, want not found", err)
	}
	_, err = svc.Take(t.Context(), &intakev1.TakeRequest{RunId: "../../library", Path: notes})
	if rpc.CodeOf(err) != rpc.CodeInvalidArgument {
		t.Errorf("Take under a run id that isn't one = %v, want invalid", err)
	}
}
