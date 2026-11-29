package updates

import (
	"testing"

	"github.com/jatassi/slipstream/internal/buildinfo"
)

func TestAdopt(t *testing.T) {
	stamp := func(version, commit string) buildinfo.Stamp {
		return buildinfo.Stamp{Version: version, Commit: commit, Fingerprint: buildinfo.CleanFingerprint, Target: "linux-amd64"}
	}
	seed := stamp("v2.5.1", "b2")
	rebuilt := stamp("v2.5.1", "b3")
	newer, same, older := stamp("v2.6.0", "c1"), stamp("v2.5.1", "b2"), stamp("v2.5.0", "a1")
	untagged := stamp("8f3c2a91d0e4", "8f3c2a91d0e4")
	for _, tc := range []struct {
		name    string
		seed    buildinfo.Stamp
		adopted string
		copied  *buildinfo.Stamp
		record  RecordKind
		want    Adoption
	}{
		{"the first start", seed, "", nil, RecordNone, AdoptSeed},
		{"the first start during an update", seed, "", nil, RecordUpdating, AdoptSeed},
		{"the seed adopted, the copy updated since", seed, StampText(seed), &newer, RecordNone, KeepCopy},
		{"the seed adopted, the copy rolled back since", seed, StampText(seed), &older, RecordNone, KeepCopy},
		{"the seed adopted, during an update", seed, StampText(seed), &newer, RecordUpdating, KeepCopy},
		{"an upgrade", seed, StampText(older), &older, RecordNone, AdoptSeed},
		{"an upgrade to the copy's version", seed, StampText(older), &same, RecordNone, AdoptSeed},
		{"a rebuild of the same version", rebuilt, StampText(seed), &same, RecordNone, AdoptSeed},
		{"an upgrade during an update", seed, StampText(older), &older, RecordUpdating, KeepDuringUpdate},
		{"an upgrade during a rollback", seed, StampText(older), &newer, RecordRolledBack, KeepDuringUpdate},
		{"an upgrade during a restore", seed, StampText(older), &older, RecordOther, AdoptSeed},
		{"a seed older than the copy", older, StampText(stamp("v2.4.0", "z9")), &seed, RecordNone, KeepOlderSeed},
		{"a seed older than the copy during a restore", older, "", &seed, RecordOther, KeepOlderSeed},
		{"an untagged seed", untagged, StampText(seed), &seed, RecordNone, AdoptSeed},
		{"an untagged copy", seed, StampText(older), &untagged, RecordNone, AdoptSeed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Adopt(AdoptFacts{Seed: tc.seed, Adopted: tc.adopted, Copy: tc.copied, Record: tc.record})
			if got != tc.want {
				t.Errorf("Adopt = %d, want %d", got, tc.want)
			}
		})
	}
}
