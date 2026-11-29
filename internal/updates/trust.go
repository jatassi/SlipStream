package updates

import (
	"errors"

	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// Local is config's top-level updates block.
type Local struct {
	// ExtraKey is one more minisign public key whose signature a Node
	// accepts, beside the keys built into it.
	ExtraKey string `yaml:"extra_key"`
}

// Trust holds the embedded keys and the local extra key.
type Trust struct{}

func NewTrust(string) (Trust, error) { return Trust{}, errNotBuilt }

type Want struct {
	// Tag is a feed release's.
	Tag string
	// Version is a Worker's: the Controller's version.
	Version semver.Version
	// Platform zero is any, for the Controller's check.
	Platform Platform
	Exempt   Exemption
	Accepted semver.Version
}

// Exemption is which callers may go below accepted.
type Exemption uint8

const (
	NoExemption Exemption = iota
	AdminRollback
	ControllersVersion
)

type Verified struct {
	By manifest.KeyID
	// Extra is verified by the local extra key, whose cues are honored.
	Extra bool
}

// Admit is the one trust rule: manifest.Verify with every key, then a
// refusal of a version below Want.Accepted unless exempt, and of anything
// below Floor.
func (t Trust) Admit(manifest.Set, Want) (manifest.Manifest, Verified, error) {
	return manifest.Manifest{}, Verified{}, errNotBuilt
}

var ErrDowngrade = errors.New("version below one this Node already ran")
