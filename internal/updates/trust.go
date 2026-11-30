package updates

import (
	"errors"
	"fmt"
	"slices"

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
type Trust struct {
	keys  []manifest.Key
	extra *manifest.Key
}

func NewTrust(extra string) (Trust, error) {
	var t Trust
	for _, line := range releaseKeys {
		k, err := manifest.ParseKey(line)
		if err != nil {
			return Trust{}, fmt.Errorf("read a built-in release key: %w", err)
		}
		t.keys = append(t.keys, k)
	}
	if extra == "" {
		return t, nil
	}
	k, err := manifest.ParseKey(extra)
	if err != nil {
		return Trust{}, fmt.Errorf("read updates.extra_key: %w", err)
	}
	t.extra = &k
	return t, nil
}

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
func (t Trust) Admit(s manifest.Set, w Want) (manifest.Manifest, Verified, error) {
	keys := t.keys
	if t.extra != nil {
		keys = append(slices.Clip(keys), *t.extra)
	}
	want := manifest.Want{Tag: w.Tag, OS: w.Platform.OS, Arch: w.Platform.Arch}
	if w.Version.Compare(semver.Version{}) != 0 {
		want.Version = w.Version.String()
	}
	m, by, err := manifest.Verify(s, keys, want)
	if err != nil {
		return manifest.Manifest{}, Verified{}, err
	}
	v, err := semver.Parse(m.Version)
	if err != nil {
		return manifest.Manifest{}, Verified{}, fmt.Errorf("%w: %w", manifest.ErrMalformed, err)
	}
	if v.Less(Floor) || (w.Exempt == NoExemption && v.Less(w.Accepted)) {
		return manifest.Manifest{}, Verified{}, fmt.Errorf("%s: %w", v, ErrDowngrade)
	}
	return m, Verified{By: by, Extra: t.extra != nil && by == t.extra.ID}, nil
}

var ErrDowngrade = errors.New("version below one this Node already ran")
