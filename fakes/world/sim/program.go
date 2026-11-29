package sim

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/updates"
)

// Program is a tarball's program folder for one sim Node, whose slipstream
// file holds the version it is instead of a binary. Each start of the
// Node runs as the version the file holds, so a swap and the next start's
// resume run their real code.
type Program struct {
	t   *testing.T
	dir string
	on  atomic.Bool
}

// NewProgram is a program folder holding version, such as 2.5.0.
func NewProgram(t *testing.T, version string) *Program {
	t.Helper()
	p := &Program{t: t, dir: shortTempDir(t)}
	if err := os.WriteFile(p.Exe(), []byte(version), 0o700); err != nil {
		t.Fatal(err)
	}
	return p
}

func (p *Program) Exe() string { return filepath.Join(p.dir, "slipstream") }

// Option runs the Node named name from the folder under systemd, so a swap
// restarts it in place, from its first start after Use.
func (p *Program) Option(name string) Option {
	return Edit(func(n string, e *node.Env) {
		if n != name || !p.on.Load() {
			return
		}
		v := p.Version()
		e.Install = install.Tarball
		e.Layout = install.Layout{GOOS: runtime.GOOS, Executable: p.Exe()}
		e.Supervisor = updates.Systemd
		e.Build = buildinfo.Stamp{Version: "v" + v, Fingerprint: buildinfo.CleanFingerprint}
		e.Version = "v" + v
	})
}

// Use has the Node's next start run from the folder. A world sets up on
// the sim's own build, as the process world does before an update
// Scenario installs its first version.
func (p *Program) Use() { p.on.Store(true) }

// Version is what the slipstream file holds now.
func (p *Program) Version() string {
	p.t.Helper()
	b, err := os.ReadFile(p.Exe())
	if err != nil {
		p.t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

// Beside is every name in the folder but the slipstream file: staging
// folders and files set aside.
func (p *Program) Beside() []string {
	p.t.Helper()
	entries, err := os.ReadDir(p.dir)
	if err != nil {
		p.t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		if e.Name() != "slipstream" {
			out = append(out, e.Name())
		}
	}
	return out
}
