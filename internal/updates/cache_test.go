package updates

import (
	"archive/zip"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestUnzipBundleKeepsSymlinksAndModes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a symlink needs a privilege Windows grants few users")
	}
	zipPath := filepath.Join(t.TempDir(), "slipstream.app.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range []struct {
		name, body string
		mode       fs.FileMode
	}{
		{"SlipStream.app/Contents/MacOS/slipstream", "program", 0o755},
		{"SlipStream.app/Contents/Info.plist", "plist", 0o644},
		{"SlipStream.app/Contents/Frameworks/Current", "A", fs.ModeSymlink | 0o777},
	} {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		h.SetMode(e.mode)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(e.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(zw.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(t.TempDir(), "SlipStream.app")
	if err := unzipBundle(zipPath, dir); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(dir, "Contents", "MacOS", "slipstream")); err != nil || info.Mode().Perm() != 0o755 {
		t.Errorf("the program unpacked as %v (%v), want mode 0755", info, err)
	}
	if target, err := os.Readlink(filepath.Join(dir, "Contents", "Frameworks", "Current")); err != nil || target != "A" {
		t.Errorf("the link unpacked pointing at %q (%v), want a symlink to A", target, err)
	}
}
