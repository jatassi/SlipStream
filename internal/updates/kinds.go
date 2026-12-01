package updates

import (
	"errors"
	"path/filepath"
	"strings"

	"github.com/jatassi/slipstream/internal/install"
)

// Replaces is what an install kind's update replaces.
type Replaces uint8

const (
	Nothing Replaces = iota
	Files
	Bundle
	AppImageFile
)

// Mode is how the process runs the Node.
type Mode uint8

const (
	ModeRun Mode = iota
	ModeApp
)

type KindRow struct {
	Replaces Replaces
	Root     func(l install.Layout, dataDir string) (string, error)
	Restart  func(l install.Layout, mode Mode, sup Supervisor) Successor
}

var kinds = map[install.Kind]KindRow{
	install.MSI:      {Replaces: Files, Root: besideExecutable, Restart: supervisedExecutable},
	install.ZIP:      {Replaces: Files, Root: besideExecutable, Restart: supervisedExecutable},
	install.App:      {Replaces: Bundle, Root: bundleRoot, Restart: bundleRestart},
	install.Deb:      {Replaces: Files, Root: packageCopy, Restart: unixExecutable},
	install.RPM:      {Replaces: Files, Root: packageCopy, Restart: unixExecutable},
	install.Tarball:  {Replaces: Files, Root: besideExecutable, Restart: unixExecutable},
	install.AppImage: {Replaces: AppImageFile, Root: appImage, Restart: appImageRestart},
	install.Docker:   {Replaces: Nothing},
	install.Dev:      {Replaces: Nothing},
}

func besideExecutable(l install.Layout, _ string) (string, error) {
	return filepath.Dir(l.Executable), nil
}

// packageCopy is the copy of the deb or rpm's program files that the
// launcher runs and an update replaces.
func packageCopy(_ install.Layout, dataDir string) (string, error) {
	return filepath.Join(dataDir, "bin"), nil
}

// bundleRoot is SlipStream.app, three folders above
// Contents/MacOS/slipstream.
func bundleRoot(l install.Layout, _ string) (string, error) {
	root := filepath.Dir(filepath.Dir(filepath.Dir(l.Executable)))
	if !strings.HasSuffix(root, ".app") {
		return "", errors.New(l.Executable + " isn't inside an app bundle")
	}
	return root, nil
}

func appImage(l install.Layout, _ string) (string, error) {
	path := l.Getenv("APPIMAGE")
	if path == "" {
		return "", errors.New("APPIMAGE isn't set")
	}
	return path, nil
}

func supervisedExecutable(l install.Layout, _ Mode, _ Supervisor) Successor {
	return Successor{Path: l.Executable, How: Supervised}
}

// bundleRestart starts the app through the trampoline inside the bundle
// that was exchanged in, so LaunchServices tracks it.
func bundleRestart(l install.Layout, mode Mode, _ Supervisor) Successor {
	if mode == ModeApp {
		return Successor{Path: filepath.Join(filepath.Dir(l.Executable), "slipstream-app"), How: Supervised}
	}
	return Successor{Path: l.Executable, How: Supervised}
}

func unixExecutable(l install.Layout, _ Mode, sup Supervisor) Successor {
	return Successor{Path: l.Executable, How: restarterUnder(sup)}
}

func appImageRestart(l install.Layout, _ Mode, sup Supervisor) Successor {
	return Successor{Path: l.Getenv("APPIMAGE"), How: restarterUnder(sup)}
}

// restarterUnder is an exec in place under systemd, whose Restart=on-failure
// restarts a failed attempt, and a supervising parent in the foreground.
func restarterUnder(sup Supervisor) Restarter {
	if sup == Systemd {
		return Exec
	}
	return Supervised
}
