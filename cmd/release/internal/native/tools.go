package native

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"

	"github.com/bodgit/sevenzip"
	"github.com/ulikunitz/xz"
)

// ToolsEnv lists the path of every tool program the fetched bundle ships,
// separated by the OS path list separator, so whatever builds a binary
// outside cmd/release can place the programs beside it.
const ToolsEnv = "SLIPSTREAM_NATIVE_TOOLS"

// ToolDir is where a fetched tool archive lives under the cache root, named
// by the archive's SHA-256 like a layer.
func ToolDir(cacheRoot string, p PinnedTool) string {
	return filepath.Join(cacheRoot, "tool", p.Target, p.SHA256)
}

// Program is the file name of a tool's program on t.
func Program(t Target, name string) string {
	if t.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// FetchTool makes the tool archive present in the cache and returns its
// directory, the way Fetch does a layer. The directory holds each of the
// tool's programs, as named for t, at its root, and its extra files for t
// beside them.
func FetchTool(ctx context.Context, cacheRoot string, p PinnedTool, t Target, tool Tool) (string, error) {
	dir := ToolDir(cacheRoot, p)
	if _, err := os.Stat(dir); err == nil {
		return dir, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("check the native cache: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", fmt.Errorf("create the native cache: %w", err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".fetching-")
	if err != nil {
		return "", fmt.Errorf("create the native cache: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	archive := filepath.Join(tmp, "archive")
	f, err := os.Create(archive)
	if err != nil {
		return "", fmt.Errorf("create the tool archive: %w", err)
	}
	sum, err := download(ctx, p.URL, f)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return "", err
	}
	if sum != p.SHA256 {
		return "", fmt.Errorf("%s has SHA-256 %s, %s pins %s", p.URL, sum, LockPath, p.SHA256)
	}
	extracted := filepath.Join(tmp, "tool")
	if err := unpackTool(ctx, archive, p.URL, extracted, t, tool); err != nil {
		return "", err
	}
	if err := os.Rename(extracted, dir); err != nil {
		if _, statErr := os.Stat(dir); statErr == nil {
			return dir, nil
		}
		return "", fmt.Errorf("move the tool into the native cache: %w", err)
	}
	return dir, nil
}

// unpackTool puts the tool's programs for t at the root of dir and its
// extra files beside them.
func unpackTool(ctx context.Context, archive, url, dir string, t Target, tool Tool) error {
	format, err := FormatOf(url)
	if err != nil {
		return err
	}
	if program, ok := tool.Program[t.Name]; ok {
		files := map[string]string{program: Program(t, tool.Programs[0])}
		for _, rel := range tool.Extra[t.Name] {
			files[path.Join(path.Dir(program), rel)] = rel
		}
		return placeTool(ctx, format, archive, url, dir, files)
	}
	if err := extractTool(format, archive, dir); err != nil {
		return err
	}
	for _, name := range tool.Programs {
		if _, err := os.Stat(filepath.Join(dir, Program(t, name))); err != nil {
			return fmt.Errorf("%s holds no %s at its root", url, Program(t, name))
		}
	}
	return nil
}

// placeTool copies each file of the archive to its slash path in dir.
func placeTool(ctx context.Context, format Format, archive, url, dir string, files map[string]string) (err error) {
	root := dir + ".archive"
	if format == FormatDMG {
		if err := os.Mkdir(root, 0o755); err != nil {
			return fmt.Errorf("create the disk image's mount point: %w", err)
		}
		detach, err := attachDMG(ctx, archive, root)
		if err != nil {
			return err
		}
		defer func() {
			if detachErr := detach(); err == nil {
				err = detachErr
			}
		}()
	} else if err := extractTool(format, archive, root); err != nil {
		return err
	}
	for from, to := range files {
		r, err := os.Open(filepath.Join(root, filepath.FromSlash(from)))
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%s holds no %s", url, from)
		}
		if err != nil {
			return fmt.Errorf("open %s in the tool archive: %w", from, err)
		}
		err = writeFile(filepath.Join(dir, filepath.FromSlash(to)), r, 0o755)
		if closeErr := r.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// attachDMG mounts the disk image read-only at mountpoint. Only macOS has
// hdiutil, and only a macOS target bundles from a disk image.
func attachDMG(ctx context.Context, image, mountpoint string) (detach func() error, err error) {
	out, err := exec.CommandContext(ctx, "hdiutil", "attach", "-readonly", "-nobrowse", "-noautoopen", "-mountpoint", mountpoint, image).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("hdiutil attach %s: %w: %s", image, err, out)
	}
	return func() error {
		if out, err := exec.CommandContext(context.WithoutCancel(ctx), "hdiutil", "detach", mountpoint).CombinedOutput(); err != nil {
			return fmt.Errorf("hdiutil detach %s: %w: %s", mountpoint, err, out)
		}
		return nil
	}, nil
}

// PinTools hashes each tool archive.
func PinTools(ctx context.Context, archives []ToolArchive) ([]PinnedTool, error) {
	pinned := []PinnedTool{}
	for _, a := range archives {
		sum, err := download(ctx, a.URL, io.Discard)
		if err != nil {
			return nil, err
		}
		pinned = append(pinned, PinnedTool{a, sum})
	}
	return pinned, nil
}

// Format is a tool archive's format, which its URL's suffix names.
type Format string

const (
	FormatTarXZ Format = "tar.xz"
	FormatTarGZ Format = "tar.gz"
	FormatZip   Format = "zip"
	Format7z    Format = "7z"
	FormatDMG   Format = "dmg"
)

func FormatOf(url string) (Format, error) {
	for _, f := range []Format{FormatTarXZ, FormatTarGZ, FormatZip, Format7z, FormatDMG} {
		if strings.HasSuffix(url, "."+string(f)) {
			return f, nil
		}
	}
	return "", fmt.Errorf("%s is neither a .tar.xz, a .tar.gz, a .zip, a .7z nor a .dmg archive", url)
}

func extractTool(f Format, archive, dir string) error {
	switch f {
	case FormatTarXZ:
		return extractTar(archive, dir, func(r io.Reader) (io.Reader, error) { return xz.NewReader(r) })
	case FormatTarGZ:
		return extractTar(archive, dir, func(r io.Reader) (io.Reader, error) { return gzip.NewReader(r) })
	case FormatZip:
		zr, err := zip.OpenReader(archive)
		if err != nil {
			return fmt.Errorf("%s: %w", archive, err)
		}
		defer func() { _ = zr.Close() }()
		return extractFiles(archive, dir, zr.File, func(f *zip.File) string { return f.Name })
	case Format7z:
		zr, err := sevenzip.OpenReader(archive)
		if err != nil {
			return fmt.Errorf("%s: %w", archive, err)
		}
		defer func() { _ = zr.Close() }()
		return extractFiles(archive, dir, zr.File, func(f *sevenzip.File) string { return f.Name })
	case FormatDMG:
	}
	return fmt.Errorf("a %s archive is mounted, not extracted", f)
}

func extractTar(archive, dir string, decompress func(io.Reader) (io.Reader, error)) error {
	f, err := os.Open(archive)
	if err != nil {
		return fmt.Errorf("open the tool archive: %w", err)
	}
	defer func() { _ = f.Close() }()
	dr, err := decompress(bufio.NewReader(f))
	if err != nil {
		return fmt.Errorf("%s: %w", archive, err)
	}
	tr := tar.NewReader(dr)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("%s: %w", archive, err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if err := extractEntry(dir, hdr.Name, tr, hdr.FileInfo().Mode().Perm()); err != nil {
			return err
		}
	}
}

func extractFiles[F interface {
	Mode() fs.FileMode
	Open() (io.ReadCloser, error)
}](archive, dir string, files []F, name func(F) string) error {
	for _, f := range files {
		if !f.Mode().IsRegular() {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return fmt.Errorf("%s: %w", archive, err)
		}
		err = extractEntry(dir, name(f), r, 0o755)
		if closeErr := r.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func extractEntry(dir, name string, r io.Reader, perm fs.FileMode) error {
	rel := filepath.FromSlash(name)
	if !filepath.IsLocal(rel) {
		return fmt.Errorf("tool archive entry %q leaves the archive", name)
	}
	return writeFile(filepath.Join(dir, rel), r, perm)
}
