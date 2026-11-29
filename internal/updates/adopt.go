package updates

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/semver"
)

type RecordKind uint8

const (
	RecordNone RecordKind = iota
	RecordUpdating
	RecordRolledBack
	RecordOther
)

type AdoptFacts struct {
	Seed buildinfo.Stamp
	// Adopted is bin/adopted, "" before the first adopt.
	Adopted string
	// Copy is nil with no copy yet.
	Copy   *buildinfo.Stamp
	Record RecordKind
}

type Adoption uint8

const (
	AdoptSeed Adoption = iota
	KeepCopy
	KeepOlderSeed
	KeepDuringUpdate
)

// Adopt is the deb and rpm launcher's table. A seed whose stamp differs
// from the one last adopted is a package upgrade.
func Adopt(f AdoptFacts) Adoption {
	switch {
	case f.Copy == nil:
		return AdoptSeed
	case StampText(f.Seed) == f.Adopted:
		return KeepCopy
	case f.Record == RecordUpdating || f.Record == RecordRolledBack:
		return KeepDuringUpdate
	case older(f.Seed, *f.Copy):
		return KeepOlderSeed
	default:
		return AdoptSeed
	}
}

func older(seed, copied buildinfo.Stamp) bool {
	s, err := semver.Parse(seed.Version)
	if err != nil {
		return false
	}
	c, err := semver.Parse(copied.Version)
	return err == nil && s.Less(c)
}

// AdoptedFile is the seed stamp the copy last adopted, beside the copy.
const AdoptedFile = "adopted"

// StampText is a stamp as bin/adopted records it.
func StampText(s buildinfo.Stamp) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic("updates: encode a stamp: " + err.Error())
	}
	return string(b)
}

// ReadAdopted is bin/adopted, "" before the first adopt.
func ReadAdopted(copyDir string) (string, error) {
	b, err := os.ReadFile(filepath.Join(copyDir, AdoptedFile)) //nolint:gosec // the copy's own record
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", AdoptedFile, err)
	}
	return string(b), nil
}

// RecordAdopted writes seed as the stamp last adopted.
func RecordAdopted(copyDir string, seed buildinfo.Stamp) error {
	return atomicfile.Write(filepath.Join(copyDir, AdoptedFile), []byte(StampText(seed)))
}

// CopySeed copies every program file from the seed's folder into the copy
// through .adopt/, renames each in, writes the deb or rpm marker beside
// the copy, then writes bin/adopted last, so an adopt stopped part way is
// adopted again at the next start.
func CopySeed(seedDir, copyDir string, kind install.Kind) error {
	staging := filepath.Join(copyDir, ".adopt")
	if err := os.RemoveAll(staging); err != nil {
		return fmt.Errorf("clear %s: %w", staging, err)
	}
	if err := os.MkdirAll(staging, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", staging, err)
	}
	entries, err := os.ReadDir(seedDir)
	if err != nil {
		return fmt.Errorf("list the packaged program: %w", err)
	}
	var names []string
	for _, e := range entries {
		if e.Name() == install.MarkerName {
			continue
		}
		if !e.Type().IsRegular() {
			return fmt.Errorf("the packaged program holds %s, which isn't a file", e.Name())
		}
		if err := copyFile(filepath.Join(seedDir, e.Name()), filepath.Join(staging, e.Name())); err != nil {
			return err
		}
		names = append(names, e.Name())
	}
	seed, err := buildinfo.ReadFile(filepath.Join(staging, install.Executable))
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := os.Rename(filepath.Join(staging, name), filepath.Join(copyDir, name)); err != nil {
			return fmt.Errorf("place %s: %w", name, err)
		}
	}
	marker := install.MarkerPath(install.Layout{GOOS: "linux", Executable: filepath.Join(copyDir, install.Executable)})
	if err := install.Write(marker, kind); err != nil {
		return err
	}
	if err := atomicfile.SyncDir(copyDir); err != nil {
		return err
	}
	if err := RecordAdopted(copyDir, seed); err != nil {
		return err
	}
	if err := os.Remove(staging); err != nil {
		return fmt.Errorf("remove %s: %w", staging, err)
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src) //nolint:gosec // a file of the packaged program
	if err != nil {
		return fmt.Errorf("copy %s: %w", filepath.Base(src), err)
	}
	defer func() { _ = in.Close() }()
	info, err := in.Stat()
	if err != nil {
		return fmt.Errorf("copy %s: %w", filepath.Base(src), err)
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm()) //nolint:gosec // the program's own mode, executable for its programs
	if err != nil {
		return fmt.Errorf("copy %s: %w", filepath.Base(src), err)
	}
	_, err = io.Copy(out, in)
	if err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("copy %s: %w", filepath.Base(src), err)
	}
	return nil
}
