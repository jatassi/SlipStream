package manifest_test

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/internal/updates/manifest"
)

const sum = "8f434346648f6b96df89dda901c5176b10a6d83961dd3c1ac88b59b2dc327aa4"

func valid() manifest.Manifest {
	return manifest.Manifest{
		Format:    1,
		Version:   "2.5.1",
		Channel:   manifest.Stable,
		Published: time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC),
		Platforms: []manifest.Platform{
			{OS: "windows", Arch: "amd64", Files: []manifest.File{
				{Name: "slipstream.exe", Asset: "slipstream-2.5.1-windows-amd64-slipstream.exe", Size: 10, SHA256: sum, Exec: true},
				{Name: "ffmpeg.exe", Asset: "slipstream-2.5.1-windows-amd64-ffmpeg.exe", Size: 10, SHA256: sum, Exec: true},
			}},
			{OS: "darwin", Arch: "arm64",
				Files:  []manifest.File{{Name: "slipstream", Asset: "slipstream-2.5.1-darwin-arm64-slipstream", Size: 10, SHA256: sum, Exec: true}},
				Wholes: []manifest.Whole{{Kind: manifest.App, Asset: "slipstream-2.5.1-darwin-arm64-slipstream.app.zip", Size: 10, SHA256: sum}},
			},
		},
	}
}

type signer struct {
	key manifest.Key
	sec minisign.PrivateKey
}

func newSigner(t *testing.T) signer {
	t.Helper()
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	text, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	key, err := manifest.ParseKey(string(text))
	if err != nil {
		t.Fatal(err)
	}
	return signer{key: key, sec: sec}
}

func (s signer) sign(t *testing.T, b []byte) []byte {
	t.Helper()
	sig, err := manifest.Sign(b, s.sec)
	if err != nil {
		t.Fatal(err)
	}
	return sig
}

func encode(t *testing.T, m manifest.Manifest) []byte {
	t.Helper()
	b, err := manifest.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestVerifyRefusesEachFault walks the rule Verify states: a signature by
// a known key, a format this binary reads, the release the caller wants,
// and file lines that hash, size and name the program folder's files.
func TestVerifyRefusesEachFault(t *testing.T) {
	t.Parallel()
	embedded, extra, stranger := newSigner(t), newSigner(t), newSigner(t)
	keys := []manifest.Key{embedded.key, extra.key}
	want := manifest.Want{Tag: "v2.5.1", OS: "windows", Arch: "amd64"}

	signed := func(m manifest.Manifest, by ...signer) func(*testing.T) manifest.Set {
		return func(t *testing.T) manifest.Set {
			b := encode(t, m)
			s := manifest.Set{Manifest: b}
			for _, k := range by {
				s.Signatures = append(s.Signatures, k.sign(t, b))
			}
			return s
		}
	}
	with := func(edit func(*manifest.Manifest)) manifest.Manifest {
		m := valid()
		edit(&m)
		return m
	}
	file := func(edit func(*manifest.File)) manifest.Manifest {
		return with(func(m *manifest.Manifest) { edit(&m.Platforms[0].Files[1]) })
	}

	tests := []struct {
		name string
		set  func(*testing.T) manifest.Set
		want manifest.Want
		err  error
		by   signer
	}{
		{name: "valid by an embedded key", set: signed(valid(), embedded), want: want, by: embedded},
		{name: "valid by the extra key", set: signed(valid(), extra), want: want, by: extra},
		{name: "no signature", set: signed(valid()), want: want, err: manifest.ErrUnsigned},
		{name: "an unknown key only", set: signed(valid(), stranger), want: want, err: manifest.ErrUnsigned},
		{name: "a signature over other bytes", set: func(t *testing.T) manifest.Set {
			other := with(func(m *manifest.Manifest) { m.Notes = "other" })
			return manifest.Set{Manifest: encode(t, valid()), Signatures: [][]byte{embedded.sign(t, encode(t, other))}}
		}, want: want, err: manifest.ErrUnsigned},
		{name: "two signatures, one by an unknown key", set: signed(valid(), stranger, extra), want: want, by: extra},
		{name: "wrong tag", set: signed(valid(), embedded), want: manifest.Want{Tag: "v2.5.2"}, err: manifest.ErrBadVersion},
		{name: "wrong version", set: signed(valid(), embedded), want: manifest.Want{Version: "2.5.0"}, err: manifest.ErrBadVersion},
		{name: "no platform", set: signed(valid(), embedded), want: manifest.Want{OS: "linux", Arch: "arm64"}, err: manifest.ErrNoPlatform},
		{name: "format 2", set: signed(with(func(m *manifest.Manifest) { m.Format = 2 }), embedded), want: want, err: manifest.ErrFormat},
		{name: "an unknown field", set: func(t *testing.T) manifest.Set {
			b := bytes.Replace(encode(t, valid()), []byte(`"format": 1,`), []byte(`"format": 1, "mirrors": ["x"],`), 1)
			return manifest.Set{Manifest: b, Signatures: [][]byte{embedded.sign(t, b)}}
		}, want: want, by: embedded},
		{name: "a name with ../", set: signed(file(func(f *manifest.File) {
			f.Name, f.Asset = "../ffmpeg.exe", manifest.AssetName("2.5.1", "windows", "amd64", "../ffmpeg.exe")
		}), embedded), want: want, err: manifest.ErrMalformed},
		{name: "an absolute name", set: signed(file(func(f *manifest.File) {
			f.Name, f.Asset = "/ffmpeg.exe", manifest.AssetName("2.5.1", "windows", "amd64", "/ffmpeg.exe")
		}), embedded), want: want, err: manifest.ErrMalformed},
		{name: "a volume name", set: signed(file(func(f *manifest.File) {
			f.Name, f.Asset = "C:ffmpeg.exe", manifest.AssetName("2.5.1", "windows", "amd64", "C:ffmpeg.exe")
		}), embedded), want: want, err: manifest.ErrMalformed},
		{name: "a name with a backslash", set: signed(file(func(f *manifest.File) {
			f.Name, f.Asset = `tools\ffmpeg.exe`, manifest.AssetName("2.5.1", "windows", "amd64", `tools\ffmpeg.exe`)
		}), embedded), want: want, err: manifest.ErrMalformed},
		{name: "an uppercase hash", set: signed(file(func(f *manifest.File) { f.SHA256 = strings.ToUpper(sum) }), embedded), want: want, err: manifest.ErrMalformed},
		{name: "a short hash", set: signed(file(func(f *manifest.File) { f.SHA256 = sum[:63] }), embedded), want: want, err: manifest.ErrMalformed},
		{name: "a zero size", set: signed(file(func(f *manifest.File) { f.Size = 0 }), embedded), want: want, err: manifest.ErrMalformed},
		{name: "an asset that isn't the name's", set: signed(file(func(f *manifest.File) { f.Asset = "ffmpeg.exe" }), embedded), want: want, err: manifest.ErrMalformed},
		{name: "a whole's uppercase asset", set: signed(with(func(m *manifest.Manifest) {
			m.Platforms[1].Wholes[0].Asset = "slipstream-2.5.1-darwin-arm64-SlipStream.app.zip"
		}), embedded), want: want, err: manifest.ErrMalformed},
		{name: "a whole's short hash", set: signed(with(func(m *manifest.Manifest) {
			m.Platforms[1].Wholes[0].SHA256 = sum[:10]
		}), embedded), want: want, err: manifest.ErrMalformed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m, by, err := manifest.Verify(tt.set(t), keys, tt.want)
			if !errors.Is(err, tt.err) || (tt.err == nil) != (err == nil) {
				t.Fatalf("Verify = %v, want %v", err, tt.err)
			}
			if tt.err != nil {
				return
			}
			if by != tt.by.key.ID {
				t.Fatalf("verified by %x, want %x", by, tt.by.key.ID)
			}
			if m.Version != "2.5.1" || len(m.Platforms) != 2 {
				t.Fatalf("Verify answered %+v", m)
			}
		})
	}
}

// releases holds manifest.json, its signatures and the public keys of
// each release, as published.
const releases = "testdata/releases"

// TestEveryReleasedManifestDecodes verifies each published manifest with
// this build's Verify, so every release a Node can be offered still reads.
func TestEveryReleasedManifestDecodes(t *testing.T) {
	t.Parallel()
	dirs, err := os.ReadDir(releases)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) == 0 {
		t.Fatalf("%s holds no release manifest", releases)
	}
	for _, d := range dirs {
		t.Run(d.Name(), func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(releases, d.Name())
			set, keys := readRelease(t, dir)
			m, by, err := manifest.Verify(set, keys, manifest.Want{})
			if err != nil {
				t.Fatalf("Verify = %v", err)
			}
			if _, err := os.Stat(filepath.Join(dir, manifest.SignatureName(by))); err != nil {
				t.Fatalf("verified by %x, whose signature file isn't published: %v", by, err)
			}
			if len(m.Platforms) == 0 {
				t.Fatal("the manifest lists no platform")
			}
		})
	}
}

func readRelease(t *testing.T, dir string) (manifest.Set, []manifest.Key) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	set := manifest.Set{Manifest: b}
	sigs, err := filepath.Glob(filepath.Join(dir, "*.minisig"))
	if err != nil || len(sigs) == 0 {
		t.Fatalf("%s holds no signature: %v", dir, err)
	}
	for _, p := range sigs {
		sig, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		set.Signatures = append(set.Signatures, sig)
	}
	return set, readKeys(t, filepath.Join(dir, "keys.txt"))
}

func readKeys(t *testing.T, path string) []manifest.Key {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	var keys []manifest.Key
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		if lines.Text() == "" {
			continue
		}
		k, err := manifest.ParseKey(lines.Text())
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k)
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	return keys
}
