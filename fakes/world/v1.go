package world

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/internal/nodeenv"
	"github.com/jatassi/slipstream/fakes/smtp"
	"github.com/jatassi/slipstream/fakes/v1db"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/intake/noding"
)

// v1Home is the folder inside the world that the Node named name takes as
// its per-user home, or "" for a Node the Scenario puts no v1 on.
func (r *Run) v1Home(name string) string {
	if r.scenario.V1 == nil || r.scenario.V1.Node != name {
		return ""
	}
	return filepath.Join(r.scratchDir, "v1-home")
}

// v1File is where the v1 database goes: the Scenario's path inside the
// v1 home, or where v1 keeps it by default on this OS, as the Node reads
// its environment.
func (r *Run) v1File() (string, error) {
	v := r.scenario.V1
	home := r.v1Home(v.Node)
	if v.Path != "" {
		return filepath.Join(home, filepath.FromSlash(v.Path)), nil
	}
	places := noding.V1Places(install.Layout{GOOS: runtime.GOOS, Environ: nodeenv.Environ(r.caFile, home)})
	if len(places) == 0 {
		return "", fmt.Errorf("scenario %s: SlipStream v1 has no default place on %s", r.scenario.Name, runtime.GOOS)
	}
	return places[0], nil
}

// writeV1 builds the Scenario's v1 database inside the v1 home, over the
// v1 roots under the media dir, with its Email connection at the v1
// Node's fakes/smtp front and its download client at the front of its
// kind's fake.
func (r *Run) writeV1(ctx context.Context, _ *unwind) error {
	v := r.scenario.V1
	if v == nil {
		return nil
	}
	file, err := r.v1File()
	if err != nil {
		return err
	}
	mail, _ := r.table.Find(fault.Target(smtp.Fake.Name), v.Node)
	var client fake.Address
	if c := v.DownloadClient; c != nil {
		client, _ = r.table.Find(fault.Target(c.Kind), v.Node)
	}
	if err := v1db.Build(ctx, r.v1Home(v.Node), file, v.Description(r.scenario, r.mediaDir(), mail.AddrPort, client.AddrPort), v1db.Host()); err != nil {
		return err
	}
	r.log.Info("v1 database written", "node", v.Node, "file", file)
	return nil
}
