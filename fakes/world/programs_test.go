package world

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/jatassi/slipstream/internal/install"
)

func TestTheAppBundleLaysOutTheProgramFolder(t *testing.T) {
	r := &Run{runDir: t.TempDir()}
	data, err := r.appBundle([]byte("program"))
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range z.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}
		got[f.Name] = f.Mode().String() + " " + string(body)
	}
	contents := install.ProductName + ".app/Contents/"
	want := map[string]string{
		contents + "MacOS/slipstream":                fs.FileMode(0o755).String() + " program",
		contents + "MacOS/ffmpeg":                    (fs.ModeSymlink | 0o777).String() + " " + filepath.Join(r.runDir, "bin", "ffmpeg"),
		contents + "MacOS/ffprobe":                   (fs.ModeSymlink | 0o777).String() + " " + filepath.Join(r.runDir, "bin", "ffprobe"),
		contents + "MacOS/dovi_tool":                 (fs.ModeSymlink | 0o777).String() + " " + filepath.Join(r.runDir, "bin", "dovi_tool"),
		contents + "Resources/" + install.MarkerName: fs.FileMode(0o644).String() + " " + install.App.String() + "\n",
	}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s is %q, want %q", name, got[name], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("the bundle holds %d entries, want %d", len(got), len(want))
	}
}
