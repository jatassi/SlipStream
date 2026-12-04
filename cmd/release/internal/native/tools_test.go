package native

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ulikunitz/xz"
)

func tarXZ(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	xw, err := xz.NewWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	writeTar(t, xw, files)
	if err := xw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func tarGZ(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	writeTar(t, gw, files)
	if err := gw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTar(t *testing.T, w io.Writer, files map[string]string) {
	t.Helper()
	tw := tar.NewWriter(w)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(files[name])), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
}

func zipped(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func serveArchives(t *testing.T, archives map[string][]byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := archives[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

var (
	linuxTarget   = Target{Name: "linux-amd64", GOOS: "linux"}
	windowsTarget = Target{Name: "windows-amd64", GOOS: "windows"}
)

func TestFetchToolExtractsEachArchiveKind(t *testing.T) {
	linux := tarXZ(t, map[string]string{"ffmpeg": "linux ffmpeg", "ffprobe": "linux ffprobe"})
	windows := zipped(t, map[string]string{"ffmpeg.exe": "windows ffmpeg", "ffprobe.exe": "windows ffprobe"})
	gz := tarGZ(t, map[string]string{"./dovi_tool": "linux dovi_tool"})
	base := serveArchives(t, map[string][]byte{"/linux.tar.xz": linux, "/windows.zip": windows, "/dovi.tar.gz": gz})
	cache := t.TempDir()

	for _, tc := range []struct {
		target   Target
		archive  string
		data     []byte
		programs []string
		want     map[string]string
	}{
		{linuxTarget, "/linux.tar.xz", linux, []string{"ffmpeg", "ffprobe"}, map[string]string{"ffmpeg": "linux ffmpeg", "ffprobe": "linux ffprobe"}},
		{windowsTarget, "/windows.zip", windows, []string{"ffmpeg", "ffprobe"}, map[string]string{"ffmpeg.exe": "windows ffmpeg", "ffprobe.exe": "windows ffprobe"}},
		{linuxTarget, "/dovi.tar.gz", gz, []string{"dovi_tool"}, map[string]string{"dovi_tool": "linux dovi_tool"}},
	} {
		p := PinnedTool{ToolArchive{"ffmpeg", tc.target.Name, base + tc.archive}, sha(tc.data)}
		dir, err := FetchTool(context.Background(), cache, p, tc.target, Tool{Programs: tc.programs})
		if err != nil {
			t.Fatal(err)
		}
		if want := filepath.Join(cache, "tool", tc.target.Name, sha(tc.data)); dir != want {
			t.Fatalf("FetchTool dir = %s, want %s", dir, want)
		}
		for name, content := range tc.want {
			got, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || string(got) != content {
				t.Errorf("%s/%s = %q, %v; want %q", tc.target.Name, name, got, err, content)
			}
		}
	}
	// Windows has no execute bit: os.Stat reports 0666 for every writable file.
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(filepath.Join(cache, "tool", "linux-amd64", sha(linux), "ffprobe"))
	if err != nil || info.Mode().Perm()&0o100 == 0 {
		t.Errorf("ffprobe mode = %v, %v; want executable", info.Mode(), err)
	}
}

func TestFetchToolPlacesAProgramAndItsExtraFilesFromInsideA7z(t *testing.T) {
	archive, err := os.ReadFile(filepath.Join("testdata", "tool.7z"))
	if err != nil {
		t.Fatal(err)
	}
	base := serveArchives(t, map[string][]byte{"/tool.7z": archive})
	tool := Tool{
		Name: "kit", Programs: []string{"tool"},
		Program: map[string]string{windowsTarget.Name: "kit/bin/tool.exe"},
		Extra:   map[string][]string{windowsTarget.Name: {"libs/core.dll"}},
	}
	p := PinnedTool{ToolArchive{"kit", windowsTarget.Name, base + "/tool.7z"}, sha(archive)}

	dir, err := FetchTool(context.Background(), t.TempDir(), p, windowsTarget, tool)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			content, _ := os.ReadFile(path)
			rel, _ := filepath.Rel(dir, path)
			got[filepath.ToSlash(rel)] = string(content)
		}
		return nil
	})
	if want := map[string]string{"tool.exe": "windows tool", "libs/core.dll": "windows core"}; !maps.Equal(got, want) {
		t.Fatalf("fetched tool holds %q, want %q", got, want)
	}

	tool.Extra[windowsTarget.Name] = []string{"libs/missing.dll"}
	if _, err := FetchTool(context.Background(), t.TempDir(), p, windowsTarget, tool); err == nil || err.Error() != p.URL+" holds no kit/bin/libs/missing.dll" {
		t.Fatalf("FetchTool of a missing extra file: %v", err)
	}
}

func TestFormatOfReadsTheSuffix(t *testing.T) {
	for url, want := range map[string]Format{
		"https://example.test/a.tar.xz": FormatTarXZ,
		"https://example.test/a.tar.gz": FormatTarGZ,
		"https://example.test/a.zip":    FormatZip,
		"https://example.test/a.7z":     Format7z,
		"https://example.test/a.dmg":    FormatDMG,
	} {
		if got, err := FormatOf(url); err != nil || got != want {
			t.Errorf("FormatOf(%s) = %q, %v; want %q", url, got, err, want)
		}
	}
	if _, err := FormatOf("https://example.test/a.AppImage"); err == nil {
		t.Error("FormatOf accepted an AppImage")
	}
}

func TestParseInputsRefusesAToolThatNamesNoWayToEachTarget(t *testing.T) {
	for _, tc := range []struct{ tool, want string }{
		{`"archives": {"darwin-arm64": "https://example.test/m.dmg"}, "program": {"darwin-arm64": "m"}`,
			"target linux-amd64 needs either an archive or a system package, not both or neither"},
		{`"archives": {"linux-amd64": "https://example.test/m.tar.xz", "darwin-arm64": "https://example.test/m.dmg"}, "program": {"darwin-arm64": "m"}, "system": {"linux-amd64": "m"}`,
			"target linux-amd64 needs either an archive or a system package, not both or neither"},
		{`"archives": {"darwin-arm64": "https://example.test/m.dmg"}, "system": {"linux-amd64": "m"}`,
			"the disk image for darwin-arm64 needs a program path"},
		{`"archives": {"darwin-arm64": "https://example.test/m.tar.xz"}, "extra": {"linux-amd64": ["lib"]}, "system": {"linux-amd64": "m"}`,
			"names files inside an archive for linux-amd64, which has none"},
		{`"archives": {"darwin-arm64": "https://example.test/m.tar.xz"}, "extra": {"darwin-arm64": ["../lib"]}, "system": {"linux-amd64": "m"}`,
			`"../lib" is not a path inside an archive`},
		{`"archives": {"darwin-arm64": "https://example.test/m.AppImage"}, "system": {"linux-amd64": "m"}`,
			"https://example.test/m.AppImage is neither a .tar.xz, a .tar.gz, a .zip, a .7z nor a .dmg archive"},
	} {
		entry := `{"name": "m", "version": "1", "license": "MIT", "source": "s", "programs": ["m"], ` + tc.tool + `}`
		inputs := strings.Replace(fixtureInputs, `"tools": [`, `"tools": [`+entry+",", 1)
		if _, err := ParseInputs([]byte(inputs)); err == nil || err.Error() != "native inputs: tool m: "+tc.want {
			t.Errorf("ParseInputs of %s: %v, want %s", tc.tool, err, tc.want)
		}
	}
}

func TestFetchToolRefusesAWrongArchive(t *testing.T) {
	archive := tarXZ(t, map[string]string{"ffmpeg": "ffmpeg"})
	base := serveArchives(t, map[string][]byte{"/ffmpeg.tar.xz": archive})
	cache := t.TempDir()
	url := base + "/ffmpeg.tar.xz"
	wrong := strings.Repeat("0", 64)

	for _, tc := range []struct {
		pinned PinnedTool
		want   string
	}{
		{PinnedTool{ToolArchive{"ffmpeg", "linux-amd64", url}, wrong},
			url + " has SHA-256 " + sha(archive) + ", native/lock.json pins " + wrong},
		{PinnedTool{ToolArchive{"ffmpeg", "linux-amd64", url}, sha(archive)},
			url + " holds no ffprobe at its root"},
	} {
		_, err := FetchTool(context.Background(), cache, tc.pinned, linuxTarget, Tool{Programs: []string{"ffmpeg", "ffprobe"}})
		if err == nil || err.Error() != tc.want {
			t.Errorf("FetchTool err = %v, want %s", err, tc.want)
		}
	}
	entries, err := os.ReadDir(filepath.Join(cache, "tool", "linux-amd64"))
	if err != nil || len(entries) != 0 {
		t.Fatalf("cache holds %v (%v) after refused fetches, want nothing", entries, err)
	}
}

func TestPinToolsHashesEachArchive(t *testing.T) {
	linux := tarXZ(t, map[string]string{"ffmpeg": "ffmpeg"})
	base := serveArchives(t, map[string][]byte{"/linux.tar.xz": linux})
	archive := ToolArchive{"ffmpeg", "linux-amd64", base + "/linux.tar.xz"}

	got, err := PinTools(context.Background(), []ToolArchive{archive})
	if err != nil {
		t.Fatal(err)
	}
	if want := []PinnedTool{{archive, sha(linux)}}; !slices.Equal(got, want) {
		t.Fatalf("PinTools = %+v, want %+v", got, want)
	}
}

func TestToolArchivesListEveryToolForEveryTargetThatBundlesIt(t *testing.T) {
	in, _ := fixture(t)
	want := []ToolArchive{
		{"ffmpeg", "linux-amd64", "https://example.test/ffmpeg-linux.tar.xz"},
		{"ffmpeg", "darwin-arm64", "https://example.test/ffmpeg-mac.tar.xz"},
		{"mkvtoolnix", "darwin-arm64", "https://example.test/mkvtoolnix.dmg"},
	}
	if got := in.ToolArchives(); !slices.Equal(got, want) {
		t.Fatalf("ToolArchives = %+v, want %+v", got, want)
	}
}

func TestFetchFileChecksItsDigestAndCaches(t *testing.T) {
	served := map[string][]byte{"/runtime-x86_64": []byte("runtime")}
	base := serveArchives(t, served)
	cache := t.TempDir()
	d := Download{URL: base + "/runtime-x86_64", SHA256: sha([]byte("runtime"))}
	file, err := FetchFile(context.Background(), cache, d)
	if want := filepath.Join(cache, "file", d.SHA256, "runtime-x86_64"); err != nil || file != want {
		t.Fatalf("FetchFile = %s, %v; want %s", file, err, want)
	}
	delete(served, "/runtime-x86_64")
	if again, err := FetchFile(context.Background(), cache, d); err != nil || again != file {
		t.Fatalf("cached FetchFile = %s, %v; want %s", again, err, file)
	}
	wrong := Download{URL: d.URL + "-new", SHA256: d.SHA256}
	served["/runtime-x86_64-new"] = []byte("other")
	if _, err := FetchFile(context.Background(), t.TempDir(), wrong); err == nil || err.Error() != wrong.URL+" has SHA-256 "+sha([]byte("other"))+", native/inputs.json pins "+d.SHA256 {
		t.Fatalf("FetchFile of a changed file: %v", err)
	}
}
