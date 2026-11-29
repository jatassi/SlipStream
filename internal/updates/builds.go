package updates

import (
	"context"
	"fmt"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/nodes"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

// Build is a Node's build from its Hello.
type Build struct {
	// Version is the stamp, with its v.
	Version  string
	Platform Platform
}

// BuildOf is the build a Hello reported. An install kind this version
// doesn't know reads as a development build, which never updates.
func BuildOf(version, goos, arch string, kind linkv1.InstallKind) Build {
	k := install.Dev
	for _, c := range install.Kinds() {
		if c.Proto() == kind {
			k = c
		}
	}
	return Build{Version: version, Platform: Platform{OS: goos, Arch: arch, Kind: k}}
}

func (b Build) release() (semver.Version, bool) {
	if b.Platform.Kind == install.Dev {
		return semver.Version{}, false
	}
	return semver.Release(b.Version)
}

// NodeBuilt stores the build a Node's Hello reported, on each Live change
// (R16). A Node that reached the version it was fetching ends that fetch.
func (u *Updates) NodeBuilt(ctx context.Context, node nodes.ID, b Build) error {
	err := u.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return db.New(tx).NodeBuilt(ctx, db.NodeBuiltParams{
			NodeID: node, Version: b.Version, Os: b.Platform.OS, Arch: b.Platform.Arch,
			InstallKind: b.Platform.Kind.String(), SeenAt: storage.FromTime(u.cfg.Clock()),
		})
	})
	if err != nil {
		return fmt.Errorf("record the build of a Node: %w", err)
	}
	if v, ok := b.release(); ok {
		u.serving.reached(node, v)
	}
	return nil
}

func buildOf(row db.UpdatesNodeBuild) Build {
	var k install.Kind
	_ = k.UnmarshalText([]byte(row.InstallKind))
	return Build{Version: row.Version, Platform: Platform{OS: row.Os, Arch: row.Arch, Kind: k}}
}

func pullOf(v semver.Version) string { return image + ":" + v.String() }

const image = "ghcr.io/jatassi/slipstream"
