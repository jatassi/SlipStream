package updates

import (
	"testing"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
)

func TestRollbackOffer(t *testing.T) {
	prev := &Previous{Version: semver.MustParse("2.5.0"), RunID: "run-1", BackupID: "update.tar.zst.age"}
	passed := &db.NewestRunRow{ID: "run-1", Outcome: "passed"}
	elsewhere := &db.NewestRunRow{ID: "run-9", Outcome: "passed"}
	rolledBack := &db.NewestRunRow{ID: "run-2", Outcome: "rolled_back"}
	listed := &backups.Entry{}
	for _, r := range []struct {
		name    string
		facts   offerFacts
		offered bool
		reason  RollbackReason
	}{
		{name: "previous, Backup listed, files cached", facts: offerFacts{Previous: prev, Newest: passed, Backup: listed, Files: true}, offered: true},
		{name: "a later update rolled back automatically", facts: offerFacts{Previous: prev, Newest: rolledBack, Backup: listed, Files: true}, offered: true},
		{name: "no run and no previous", facts: offerFacts{}, reason: NoPrevious},
		{name: "a manual rollback spent previous", facts: offerFacts{Newest: rolledBack, Backup: listed, Files: true}, reason: NoPrevious},
		{name: "the Backup isn't listed", facts: offerFacts{Previous: prev, Newest: passed, Files: true}, reason: BackupDeleted},
		{name: "the files aren't cached", facts: offerFacts{Previous: prev, Newest: passed, Backup: listed}, reason: FilesMissing},
		{name: "Docker", facts: offerFacts{Docker: true, Previous: prev, Newest: passed, Backup: listed, Files: true}, reason: OnDocker},
		{name: "a development build", facts: offerFacts{Development: true, Docker: true, Previous: prev, Newest: passed, Backup: listed, Files: true}, reason: OnDevelopment},
		{name: "the Controller changed, no previous here", facts: offerFacts{Newest: elsewhere}, reason: ControllerChanged},
		{name: "the Controller changed, an older previous here", facts: offerFacts{Previous: prev, Newest: elsewhere, Backup: listed, Files: true}, reason: ControllerChanged},
	} {
		t.Run(r.name, func(t *testing.T) {
			got := offerOf(r.facts)
			if got.Offered != r.offered || got.Reason != r.reason {
				t.Fatalf("offered %v reason %d, want offered %v reason %d", got.Offered, got.Reason, r.offered, r.reason)
			}
			if r.offered && got.Version.Compare(prev.Version) != 0 {
				t.Fatalf("offers %s, want %s", got.Version, prev.Version)
			}
		})
	}
}
