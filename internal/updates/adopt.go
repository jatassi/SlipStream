package updates

import (
	"github.com/jatassi/slipstream/internal/buildinfo"
	"github.com/jatassi/slipstream/internal/install"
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

// Adopt is the deb and rpm launcher's table.
func Adopt(AdoptFacts) Adoption { return AdoptSeed }

// CopySeed copies every program file from the seed's folder into the copy
// through .adopt/, renames each in, writes the deb or rpm marker beside
// the copy, then writes bin/adopted last.
func CopySeed(string, string, install.Kind) error { return errNotBuilt }
