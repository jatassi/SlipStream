package updates

import (
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/semver"
)

// Self is this binary.
type Self struct {
	Version semver.Version
	release bool
}

func SelfOf(s buildinfo.Stamp, ok bool) Self {
	if !ok {
		return Self{}
	}
	v, release := semver.Release(s.Version)
	return Self{Version: v, release: release}
}

func (s Self) Development() bool { return !s.release }

// Floor is the first release with this spec: the oldest version a
// rollback or a follow-down may reach. The release PR sets it to the first
// tag.
var Floor semver.Version
