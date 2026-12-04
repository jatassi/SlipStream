package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/cmd/release/internal/native"
	"github.com/jatassi/slipstream/cmd/release/internal/pack"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

func init() {
	register("manifest", "write the release's manifest.json, a signature by each key in "+releaseKeysEnv+" and each program file as an asset into -o, from every target's packages in -packages, preferring the copy of the same name in -signed", runManifest)
}

// releaseKeysEnv holds the release keys: unencrypted minisign secret key
// files, whole and one after another.
const releaseKeysEnv = "SLIPSTREAM_RELEASE_KEYS"

const untrustedComment = "untrusted comment:"

func runManifest(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("manifest", flag.ContinueOnError)
	packages := flags.String("packages", "", "directory with one folder per target, each holding what release package wrote (required)")
	signed := flags.String("signed", "", "directory of signed packages, each used in place of the package of the same name")
	tag := flags.String("tag", "", "the release tag, vX.Y.Z (required)")
	out := flags.String("o", "", "output directory (required)")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *packages == "" || *tag == "" || *out == "" {
		return errors.New("-packages, -tag and -o are required")
	}
	v, err := pack.ParseTag(*tag)
	if err != nil {
		return err
	}
	keys, err := releaseKeys(os.Getenv(releaseKeysEnv))
	if err != nil {
		return err
	}
	root, err := repoRoot(ctx)
	if err != nil {
		return err
	}
	in, err := native.LoadInputs(filepath.Join(root, native.InputsPath))
	if err != nil {
		return err
	}
	written, err := writeReleaseManifest(releaseManifest{
		Packages: *packages, Signed: *signed, Out: *out, Version: v, Published: time.Now().UTC().Truncate(time.Second),
		Notes: releaseNotes(*tag, v, in), Inputs: in, Keys: keys,
	})
	if err != nil {
		return err
	}
	for _, name := range written {
		fmt.Println(filepath.Join(*out, name))
	}
	return nil
}

func releaseKeys(text string) ([]minisign.PrivateKey, error) {
	var keys []minisign.PrivateKey
	// aead.dev/minisign writes a key file with no final newline, so the
	// next file's comment can start on the key's line.
	for line := range strings.Lines(strings.ReplaceAll(text, untrustedComment, "\n"+untrustedComment)) {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, untrustedComment) {
			continue
		}
		var k minisign.PrivateKey
		if err := k.UnmarshalText([]byte(line)); err != nil {
			return nil, fmt.Errorf("read a key in %s: %w", releaseKeysEnv, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

type releaseManifest struct {
	Packages  string
	Signed    string
	Out       string
	Version   pack.Version
	Published time.Time
	Notes     string
	Inputs    native.Inputs
	Keys      []minisign.PrivateKey
}

type programSource struct {
	kind   install.Kind
	suffix string
	folder func(pack.Version) string
}

var programSources = map[string]programSource{
	"windows": {install.ZIP, ".zip", func(pack.Version) string { return install.ProductName + "/" }},
	"darwin":  {install.App, ".app.zip", func(pack.Version) string { return install.ProductName + ".app/Contents/MacOS/" }},
	"linux":   {install.Tarball, ".tar.gz", func(v pack.Version) string { return install.Executable + "-" + v.String() + "/" }},
}

// wholeSources are the packages an install replaces whole, each published
// as one more asset. A target without the package has no Whole of it.
var wholeSources = []struct {
	kind   install.Kind
	suffix string
	whole  manifest.WholeKind
	name   string
}{
	{install.App, ".app.zip", manifest.App, "slipstream.app.zip"},
	{install.AppImage, ".AppImage", manifest.AppImage, "slipstream.appimage"},
}

// writeReleaseManifest writes the assets, then manifest.json and its
// signatures, into r.Out, and answers every name it wrote there.
func writeReleaseManifest(r releaseManifest) ([]string, error) {
	if len(r.Keys) == 0 {
		return nil, fmt.Errorf("%s holds no minisign secret key, and a release manifest is signed by every release key", releaseKeysEnv)
	}
	lists, err := filepath.Glob(filepath.Join(r.Packages, "*", pack.ManifestName))
	if err != nil {
		return nil, fmt.Errorf("find the packages: %w", err)
	}
	if len(lists) == 0 {
		return nil, fmt.Errorf("%s holds no folder with a %s", r.Packages, pack.ManifestName)
	}
	if err := makeOutput(r.Out); err != nil {
		return nil, err
	}
	channel := manifest.Stable
	if r.Version.Prerelease() {
		channel = manifest.Beta
	}
	m := manifest.Manifest{Format: manifest.Format, Version: r.Version.String(), Channel: channel, Published: r.Published, Notes: r.Notes}
	var written []string
	for _, list := range lists {
		p, assets, err := r.platform(filepath.Dir(list))
		if err != nil {
			return nil, err
		}
		written = append(written, assets...)
		m.Platforms = append(m.Platforms, p)
	}
	data, err := manifest.Encode(m)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(r.Out, "manifest.json"), data, 0o644); err != nil {
		return nil, fmt.Errorf("write manifest.json: %w", err)
	}
	written = append(written, "manifest.json")
	for _, k := range r.Keys {
		name, err := r.sign(data, k)
		if err != nil {
			return nil, err
		}
		written = append(written, name)
	}
	return written, nil
}

func (r releaseManifest) sign(data []byte, k minisign.PrivateKey) (string, error) {
	sig, err := manifest.Sign(data, k)
	if err != nil {
		return "", err
	}
	pub, ok := k.Public().(minisign.PublicKey)
	if !ok {
		return "", errors.New("a release key has no minisign public key")
	}
	key, err := manifest.ParseKey(pub.String())
	if err != nil {
		return "", err
	}
	name := manifest.SignatureName(key.ID)
	if err := os.WriteFile(filepath.Join(r.Out, name), sig, 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", name, err)
	}
	return name, nil
}

// platform is the manifest line of the target whose packages are in dir,
// with the assets it wrote.
func (r releaseManifest) platform(dir string) (manifest.Platform, []string, error) {
	pm, err := pack.ReadManifest(dir)
	if err != nil {
		return manifest.Platform{}, nil, err
	}
	if pm.Version != r.Version.String() {
		return manifest.Platform{}, nil, fmt.Errorf("%s holds packages of %s, and the release is %s", dir, pm.Version, r.Version)
	}
	t, err := r.Inputs.Target(pm.Target)
	if err != nil {
		return manifest.Platform{}, nil, err
	}
	src, ok := programSources[t.GOOS]
	if !ok {
		return manifest.Platform{}, nil, fmt.Errorf("no package holds the program files of %s", t.Name)
	}
	archive, err := r.packageFile(dir, pm, src.kind, src.suffix)
	if err != nil {
		return manifest.Platform{}, nil, err
	}
	files, written, err := r.programs(archive, src.folder(r.Version), t)
	if err != nil {
		return manifest.Platform{}, nil, err
	}
	p := manifest.Platform{OS: t.GOOS, Arch: t.GOARCH, Files: files}
	for _, w := range wholeSources {
		if len(pm.Packages[w.kind]) == 0 {
			continue
		}
		file, err := r.packageFile(dir, pm, w.kind, w.suffix)
		if err != nil {
			return manifest.Platform{}, nil, err
		}
		asset := manifest.AssetName(r.Version.String(), t.GOOS, t.GOARCH, w.name)
		f, err := os.Open(file)
		if err != nil {
			return manifest.Platform{}, nil, fmt.Errorf("read %s: %w", filepath.Base(file), err)
		}
		size, sum, err := r.writeAsset(asset, f)
		_ = f.Close()
		if err != nil {
			return manifest.Platform{}, nil, err
		}
		written = append(written, asset)
		p.Wholes = append(p.Wholes, manifest.Whole{Kind: w.whole, Asset: asset, Size: size, SHA256: sum})
	}
	return p, written, nil
}

// packageFile is the path of the kind's package whose name ends in
// suffix: its signed copy when -signed holds one.
func (r releaseManifest) packageFile(dir string, pm pack.Manifest, k install.Kind, suffix string) (string, error) {
	i := slices.IndexFunc(pm.Packages[k], func(name string) bool { return strings.HasSuffix(name, suffix) })
	if i < 0 {
		return "", fmt.Errorf("%s lists no %s package ending in %s", filepath.Join(dir, pack.ManifestName), k, suffix)
	}
	name := pm.Packages[k][i]
	if r.Signed != "" {
		signed := filepath.Join(r.Signed, filepath.Base(name))
		if _, err := os.Stat(signed); err == nil {
			return signed, nil
		}
	}
	return filepath.Join(dir, filepath.FromSlash(name)), nil
}

// programs writes each program file of t that archive holds in folder as
// an asset, and answers their manifest lines in programNames' order.
func (r releaseManifest) programs(archive, folder string, t native.Target) ([]manifest.File, []string, error) {
	names := programNames(r.Inputs, t)
	found := map[string]manifest.File{}
	var written []string
	err := eachEntry(archive, func(entry string, body io.Reader) error {
		name, ok := strings.CutPrefix(entry, folder)
		if !ok || !slices.Contains(names, name) {
			return nil
		}
		asset := manifest.AssetName(r.Version.String(), t.GOOS, t.GOARCH, name)
		size, sum, err := r.writeAsset(asset, body)
		if err != nil {
			return err
		}
		written = append(written, asset)
		found[name] = manifest.File{Name: name, Asset: asset, Size: size, SHA256: sum, Exec: true}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	files := make([]manifest.File, 0, len(names))
	for _, name := range names {
		f, ok := found[name]
		if !ok {
			return nil, nil, fmt.Errorf("%s holds no %s%s", filepath.Base(archive), folder, name)
		}
		files = append(files, f)
	}
	return files, written, nil
}

// programNames are the programs release package puts in t's program
// folder. A tool's extra files are left out: an asset name holds no
// subfolder, and macOS, the one target with extra files, updates from its
// Whole.
func programNames(in native.Inputs, t native.Target) []string {
	names := []string{native.Program(t, install.Executable)}
	if t.GOOS == "windows" || t.GOOS == "darwin" {
		names = append(names, native.Program(t, install.Trampoline))
	}
	for _, tool := range in.Tools {
		if !tool.Bundled(t.Name) {
			continue
		}
		for _, p := range tool.Programs {
			names = append(names, native.Program(t, p))
		}
	}
	return names
}

func (r releaseManifest) writeAsset(asset string, body io.Reader) (size int64, sum string, err error) {
	f, err := os.Create(filepath.Join(r.Out, asset))
	if err != nil {
		return 0, "", fmt.Errorf("write %s: %w", asset, err)
	}
	h := sha256.New()
	size, err = io.Copy(io.MultiWriter(f, h), body)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return 0, "", fmt.Errorf("write %s: %w", asset, err)
	}
	return size, hex.EncodeToString(h.Sum(nil)), nil
}

// eachEntry calls visit with every regular file of a ZIP or a gzipped
// tarball, by its slash path inside the archive.
func eachEntry(archive string, visit func(name string, body io.Reader) error) error {
	if strings.HasSuffix(archive, ".tar.gz") {
		return eachTarEntry(archive, visit)
	}
	z, err := zip.OpenReader(archive)
	if err != nil {
		return fmt.Errorf("open %s: %w", filepath.Base(archive), err)
	}
	defer func() { _ = z.Close() }()
	for _, f := range z.File {
		if !f.Mode().IsRegular() {
			continue
		}
		body, err := f.Open()
		if err != nil {
			return fmt.Errorf("read %s from %s: %w", f.Name, filepath.Base(archive), err)
		}
		err = visit(f.Name, body)
		_ = body.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func eachTarEntry(archive string, visit func(name string, body io.Reader) error) error {
	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("open %s: %w", filepath.Base(archive), err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("read %s: %w", filepath.Base(archive), err)
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read %s: %w", filepath.Base(archive), err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if err := visit(hdr.Name, tr); err != nil {
			return err
		}
	}
}
