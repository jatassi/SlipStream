package node

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
)

// launch is launch run, the deb and rpm unit's command. The package owns
// the seed in install.SystemDir, which the slipstream user can't write, so
// the Node runs a copy in the data dir that updates replace. The copy
// adopts the seed when a package upgrade changed it, then runs in this
// process, so systemd supervises the copy.
func launch(args []string, types contenttype.Set) int {
	if len(args) == 0 || args[0] != "run" {
		return usage(errors.New("launch takes run"))
	}
	env, err := nodeEnv("launch", args[1:], types)
	if err != nil {
		return usage(err)
	}
	if env.Install != install.Deb && env.Install != install.RPM {
		return usage(fmt.Errorf("launch is for a deb or rpm install, and this is a %s install", env.Install))
	}
	dir := copyDir(env.DataDir.Path())
	if err := adopt(env, dir); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "slipstream launch: %v\n", err)
		return ExitFailed
	}
	exe := filepath.Join(dir, install.Executable)
	err = execInPlace(exe, append([]string{exe}, args...), os.Environ())
	_, _ = fmt.Fprintf(os.Stderr, "slipstream launch: %v\n", err)
	return ExitFailed
}

// copyDir is where the deb and rpm launcher keeps the program it runs.
func copyDir(dataDir string) string { return filepath.Join(dataDir, "bin") }

func adopt(env Env, dir string) error {
	seed, err := buildinfo.ReadFile(install.SystemExecutable)
	if err != nil {
		return err
	}
	adopted, err := updates.ReadAdopted(dir)
	if err != nil {
		return err
	}
	copied, err := copyStamp(filepath.Join(dir, install.Executable))
	if err != nil {
		return err
	}
	record, err := recordKind(env.DataDir.lifecycle(0))
	if err != nil {
		return err
	}
	switch updates.Adopt(updates.AdoptFacts{Seed: seed, Adopted: adopted, Copy: copied, Record: record}) {
	case updates.AdoptSeed:
		return updates.CopySeed(install.SystemDir, dir, env.Install)
	case updates.KeepOlderSeed:
		running := versionOf(*copied)
		_, _ = fmt.Fprintf(os.Stderr, "The packaged version %s is older than the running version %s. SlipStream keeps %s.\n", versionOf(seed), running, running)
		return updates.RecordAdopted(dir, seed)
	case updates.KeepDuringUpdate:
		_, _ = fmt.Fprintln(os.Stderr, "The package manager installed a new version during an update. SlipStream uses it from the next start.")
	case updates.KeepCopy:
	}
	return nil
}

func copyStamp(exe string) (*buildinfo.Stamp, error) {
	s, err := buildinfo.ReadFile(exe)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// recordKind is what the data dir's record says about the program files.
// A record this binary can't read was written by a newer one, so the
// launcher treats it as an update and leaves the copy alone.
func recordKind(d lifecycle.Dir) (updates.RecordKind, error) {
	op, ok, err := d.Read()
	if _, refused := errors.AsType[*lifecycle.RefusedError](err); refused {
		return updates.RecordUpdating, nil
	}
	if err != nil || !ok {
		return updates.RecordNone, err
	}
	switch op := op.(type) {
	case *lifecycle.Update, *lifecycle.Handover:
		return updates.RecordUpdating, nil
	case *lifecycle.Restore:
		if op.RolledBack != nil {
			return updates.RecordRolledBack, nil
		}
	}
	return updates.RecordOther, nil
}

// versionOf is a stamp's version as a person reads it, for a stamp Adopt
// ordered, so it parses.
func versionOf(s buildinfo.Stamp) string {
	v, _ := semver.Parse(s.Version)
	return v.String()
}

// runCopy runs a command given to the seed with the copy the service runs,
// so host commands match the service's version. It reports false when this
// isn't the seed, or the copy doesn't exist yet or is out of this user's
// reach, and the seed runs the command itself.
func runCopy(args []string) (int, bool) {
	l, err := processLayout(os.Environ())
	if err != nil || l.Executable != install.SystemExecutable {
		return 0, false
	}
	dataDir, err := install.Deb.DefaultDataDir(l)
	if err != nil {
		return 0, false
	}
	exe := filepath.Join(copyDir(dataDir), install.Executable)
	if _, err := os.Stat(exe); err != nil {
		return 0, false
	}
	err = execInPlace(exe, append([]string{exe}, args...), os.Environ())
	_, _ = fmt.Fprintf(os.Stderr, "slipstream: %v\n", err)
	return ExitFailed, true
}
