package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/cmd/release/internal/native"
	"github.com/jatassi/slipstream/cmd/release/internal/pack"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

var manifestInputs = native.Inputs{
	Targets: []native.Target{
		{Name: "windows-amd64", GOOS: "windows", GOARCH: "amd64"},
		{Name: "darwin-arm64", GOOS: "darwin", GOARCH: "arm64"},
		{Name: "linux-amd64", GOOS: "linux", GOARCH: "amd64"},
		{Name: "linux-arm64", GOOS: "linux", GOARCH: "arm64"},
	},
	Tools: []native.Tool{{Name: "ffmpeg", Programs: []string{"ffmpeg", "ffprobe"}}},
}

// wantPrograms is each target's program folder, which every package of
// the target holds beside LICENSE and the marker.
var wantPrograms = map[string][]string{
	"windows-amd64": {"slipstream.exe", "slipstream-app.exe", "ffmpeg.exe", "ffprobe.exe"},
	"darwin-arm64":  {"slipstream", "slipstream-app", "ffmpeg", "ffprobe"},
	"linux-amd64":   {"slipstream", "ffmpeg", "ffprobe"},
	"linux-arm64":   {"slipstream", "ffmpeg", "ffprobe"},
}

// wantWholes is each target's Whole kinds: none on linux-arm64, which has
// no AppImage.
var wantWholes = map[string][]manifest.WholeKind{
	"windows-amd64": nil,
	"darwin-arm64":  {manifest.App},
	"linux-amd64":   {manifest.AppImage},
	"linux-arm64":   nil,
}

func programBody(target, name string, signed bool) []byte {
	if signed {
		return []byte("signed " + target + " " + name)
	}
	return []byte(target + " " + name)
}

func TestReleaseManifestHashesTheSignedPrograms(t *testing.T) {
	cases := []struct {
		name    string
		tag     string
		keys    int
		signed  bool
		channel manifest.Channel
	}{
		{name: "a stable release with signed Windows packages, by two keys", tag: "v2.5.1", keys: 2, signed: true, channel: manifest.Stable},
		{name: "a beta whose Windows packages weren't signed", tag: "v2.6.0-beta.1", keys: 1, signed: false, channel: manifest.Beta},
		{name: "no release key", tag: "v2.5.1", keys: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			v, err := pack.ParseTag(c.tag)
			if err != nil {
				t.Fatal(err)
			}
			packages, signed, out := t.TempDir(), t.TempDir(), t.TempDir()
			writeTestPackages(t, packages, signed, v)
			if !c.signed {
				signed = ""
			}
			privs, keys := testReleaseKeys(t, c.keys)
			published := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
			written, err := writeReleaseManifest(releaseManifest{
				Packages: packages, Signed: signed, Out: out, Version: v, Published: published, Notes: "notes", Inputs: manifestInputs, Keys: privs,
			})
			if c.keys == 0 {
				if err == nil {
					t.Fatal("wrote a manifest with no release key")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			checkReleaseManifest(t, out, written, keys, c.tag, c.channel, c.signed)
		})
	}
}

func testReleaseKeys(t *testing.T, n int) ([]minisign.PrivateKey, []manifest.Key) {
	t.Helper()
	var privs []minisign.PrivateKey
	var keys []manifest.Key
	for range n {
		pub, priv, err := minisign.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		k, err := manifest.ParseKey(pub.String())
		if err != nil {
			t.Fatal(err)
		}
		privs, keys = append(privs, priv), append(keys, k)
	}
	return privs, keys
}

func checkReleaseManifest(t *testing.T, out string, written []string, keys []manifest.Key, tag string, channel manifest.Channel, signed bool) {
	t.Helper()
	body, err := os.ReadFile(filepath.Join(out, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var m manifest.Manifest
	for _, k := range keys {
		sig, err := os.ReadFile(filepath.Join(out, manifest.SignatureName(k.ID)))
		if err != nil {
			t.Fatal(err)
		}
		if m, _, err = manifest.Verify(manifest.Set{Manifest: body, Signatures: [][]byte{sig}}, []manifest.Key{k}, manifest.Want{Tag: tag}); err != nil {
			t.Fatalf("a Node that knows only key %x refuses the manifest: %v", k.ID, err)
		}
	}
	if m.Channel != channel {
		t.Errorf("channel %s, want %s", m.Channel, channel)
	}
	assets := []string{"manifest.json"}
	for _, k := range keys {
		assets = append(assets, manifest.SignatureName(k.ID))
	}
	for target := range wantPrograms {
		assets = append(assets, checkPlatform(t, out, m, target, signed)...)
	}
	slices.Sort(assets)
	slices.Sort(written)
	entries, err := os.ReadDir(out)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		files = append(files, e.Name())
	}
	if !slices.Equal(files, assets) || !slices.Equal(written, assets) {
		t.Errorf("wrote %v and reported %v, want %v", files, written, assets)
	}
}

// checkPlatform checks target's line and answers the assets it names.
func checkPlatform(t *testing.T, out string, m manifest.Manifest, target string, signed bool) []string {
	t.Helper()
	names := wantPrograms[target]
	var assets []string
	goos, arch, _ := strings.Cut(target, "-")
	p, ok := m.Platform(goos, arch)
	if !ok {
		t.Errorf("no line for %s", target)
		return nil
	}
	var got []string
	for _, f := range p.Files {
		got = append(got, f.Name)
		want := programBody(target, f.Name, signed && goos == "windows")
		sum := sha256.Sum256(want)
		if f.SHA256 != hex.EncodeToString(sum[:]) || f.Size != int64(len(want)) {
			t.Errorf("%s %s has %d bytes of SHA-256 %s, want those of %q", target, f.Name, f.Size, f.SHA256, want)
		}
		checkAsset(t, out, f.Asset, f.SHA256)
		assets = append(assets, f.Asset)
	}
	if !slices.Equal(got, names) {
		t.Errorf("%s lists %v, want %v", target, got, names)
	}
	var kinds []manifest.WholeKind
	for _, w := range p.Wholes {
		kinds = append(kinds, w.Kind)
		checkAsset(t, out, w.Asset, w.SHA256)
		assets = append(assets, w.Asset)
	}
	if !slices.Equal(kinds, wantWholes[target]) {
		t.Errorf("%s has Wholes %v, want %v", target, kinds, wantWholes[target])
	}
	return assets
}

func checkAsset(t *testing.T, out, asset, sha string) {
	t.Helper()
	if asset != strings.ToLower(asset) {
		t.Errorf("asset %s isn't lowercase", asset)
	}
	data, err := os.ReadFile(filepath.Join(out, asset))
	if err != nil {
		t.Error(err)
		return
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != sha {
		t.Errorf("asset %s doesn't hash to its line", asset)
	}
}

// writeTestPackages writes what release package writes for each target
// into packages, and the Windows packages SignPath signed into signed.
func writeTestPackages(t *testing.T, packages, signed string, v pack.Version) {
	t.Helper()
	extras := []string{"LICENSE", "NOTICES.txt", install.MarkerName}
	for _, target := range manifestInputs.Targets {
		dir := filepath.Join(packages, target.Name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		files := func(folder string, signed bool) map[string][]byte {
			m := map[string][]byte{}
			for _, name := range wantPrograms[target.Name] {
				m[folder+name] = programBody(target.Name, name, signed)
			}
			for _, name := range extras {
				m[folder+name] = []byte(name)
			}
			return m
		}
		pm := pack.Manifest{Version: v.String(), Target: target.Name, Packages: map[install.Kind][]string{}}
		switch target.GOOS {
		case "windows":
			zipName := "SlipStream-" + v.String() + "-windows-amd64.zip"
			msi := "SlipStream-" + v.String() + "-windows-amd64.msi"
			pm.Packages[install.ZIP], pm.Packages[install.MSI] = []string{zipName}, []string{msi}
			writeTestZip(t, filepath.Join(dir, zipName), files("SlipStream/", false))
			writeTestZip(t, filepath.Join(signed, zipName), files("SlipStream/", true))
			writeTestFile(t, filepath.Join(dir, msi), []byte("msi"))
		case "darwin":
			app := "SlipStream-" + v.String() + "-darwin-arm64.app.zip"
			dmg := "SlipStream-" + v.String() + "-darwin-arm64.dmg"
			pm.Packages[install.App] = []string{dmg, app}
			writeTestZip(t, filepath.Join(dir, app), files("SlipStream.app/Contents/MacOS/", false))
			writeTestFile(t, filepath.Join(dir, dmg), []byte("dmg"))
		case "linux":
			tarball := "slipstream-" + v.String() + "-linux-" + target.GOARCH + ".tar.gz"
			deb := "slipstream_" + v.String() + "_" + target.GOARCH + ".deb"
			pm.Packages[install.Tarball], pm.Packages[install.Deb] = []string{tarball}, []string{deb}
			writeTestTarball(t, filepath.Join(dir, tarball), files("slipstream-"+v.String()+"/", false))
			writeTestFile(t, filepath.Join(dir, deb), []byte("deb"))
			if target.GOARCH == "amd64" {
				appImage := "SlipStream-" + v.String() + "-x86_64.AppImage"
				pm.Packages[install.AppImage] = []string{appImage}
				writeTestFile(t, filepath.Join(dir, appImage), []byte("appimage"))
			}
		}
		if err := pm.Write(dir); err != nil {
			t.Fatal(err)
		}
	}
}

func writeTestFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeTestZip(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(files[name]); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, b.Bytes())
}

func writeTestTarball(t *testing.T, path string, files map[string][]byte) {
	t.Helper()
	var b bytes.Buffer
	gz := gzip.NewWriter(&b)
	tw := tar.NewWriter(gz)
	for name, data := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(data)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, path, b.Bytes())
}

func TestReleaseKeysReadsEachWholeKeyFile(t *testing.T) {
	_, first, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, second, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	goFile := func(k minisign.PrivateKey) string {
		text, err := k.MarshalText()
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	cFile := func(k minisign.PrivateKey) string {
		_, key, _ := strings.Cut(goFile(k), "\n")
		return "untrusted comment: minisign secret key\n" + key + "\n"
	}
	encrypted, err := minisign.EncryptKey("password", first)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		text string
		want []minisign.PrivateKey
	}{
		{"two files written by aead.dev/minisign, joined", goFile(first) + goFile(second), []minisign.PrivateKey{first, second}},
		{"two files written by the minisign CLI, joined", cFile(first) + cFile(second), []minisign.PrivateKey{first, second}},
		{"one file between blank lines", "\n" + cFile(second) + "\n\n", []minisign.PrivateKey{second}},
		{"an encrypted key", string(encrypted), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := releaseKeys(c.text)
			if c.want == nil {
				if err == nil {
					t.Fatalf("read %d keys from an encrypted key file", len(got))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(got, c.want, func(a, b minisign.PrivateKey) bool { return a.Equal(b) }) {
				t.Errorf("read %d keys, want %d in order", len(got), len(c.want))
			}
		})
	}
}
