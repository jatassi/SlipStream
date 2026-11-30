// Package exitcode holds the process exit codes, a contract with the tray
// launcher, the service manager and the health trial. It imports nothing, so
// the release tool can render a unit's restart rule without the Node.
package exitcode

// 2 is left to Go's runtime, which exits 2 on an unrecovered panic.
const (
	OK     = 0
	Failed = 1
	Usage  = 3
	InUse  = 4
	// LibraryRefused is a library.db newer than this binary, holding a
	// schema set it lacks, or unreadable.
	LibraryRefused = 5
	// RecordRefused is a node key, pairing record or lifecycle record
	// refused: an unreadable or malformed node.key or pairing.json, or a
	// lifecycle.json whose format or operation this binary doesn't know.
	RecordRefused = 6
	// BackupFailed is the Backup before a migration failing, so nothing
	// migrated and the previous binary still opens library.db.
	BackupFailed = 7
	// TrialFailed is a start that failed inside an update's trial. It is
	// outside NoRestart, so the service manager starts the new binary
	// again, and that start begins the next attempt or rolls back.
	TrialFailed = 8
)

// NoRestart are the codes a restart cannot fix, so a service manager must
// not restart on them.
var NoRestart = []int{Usage, InUse, LibraryRefused, RecordRefused, BackupFailed}
