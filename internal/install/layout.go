package install

import (
	"fmt"
	"path"
	"strings"
)

var linuxDataName = strings.ToLower(DataName)

// Layout is the process facts a Kind's paths derive from, gathered once at
// the process boundary, so every OS's rules run on any host.
type Layout struct {
	GOOS string
	// Executable is the program path the running binary belongs to: what
	// an update swaps and a restart starts.
	Executable string
	// Running is the symlink-resolved path of the running binary itself:
	// Executable, or the copy an update keeps beside it.
	Running string
	Environ []string
}

// Getenv is the last value of name in l's environment, or "".
func (l Layout) Getenv(name string) string {
	var v string
	for _, kv := range l.Environ {
		if value, ok := strings.CutPrefix(kv, name+"="); ok {
			v = value
		}
	}
	return v
}

// Under is elems joined under the folder the environment variable name
// holds, which must be an absolute path in l's OS.
func (l Layout) Under(name string, elems ...string) (string, error) {
	dir := l.Getenv(name)
	if !l.isAbs(dir) {
		return "", fmt.Errorf("%s is %q, not an absolute path", name, dir)
	}
	return l.Join(append([]string{dir}, elems...)...), nil
}

func (l Layout) toSlash(p string) string {
	if l.GOOS == "windows" {
		return strings.ReplaceAll(p, `\`, "/")
	}
	return p
}

func (l Layout) fromSlash(p string) string {
	if l.GOOS == "windows" {
		return strings.ReplaceAll(p, "/", `\`)
	}
	return p
}

// Join joins elems with l's OS separator, taking either separator in
// them on Windows.
func (l Layout) Join(elems ...string) string {
	slashed := make([]string, len(elems))
	for i, e := range elems {
		slashed[i] = l.toSlash(e)
	}
	return l.fromSlash(path.Join(slashed...))
}

func (l Layout) dir(p string) string { return l.fromSlash(path.Dir(l.toSlash(p))) }

func (l Layout) base(p string) string { return path.Base(l.toSlash(p)) }

func (l Layout) isAbs(p string) bool {
	if l.GOOS != "windows" {
		return strings.HasPrefix(p, "/")
	}
	p = l.toSlash(p)
	return strings.HasPrefix(p, "//") || (len(p) >= 3 && p[1] == ':' && p[2] == '/')
}
