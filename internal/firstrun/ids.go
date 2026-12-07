package firstrun

// One const per step. A later spec adds one here, in its place, and its
// line in internal/node/firstrun.go; New panics unless the two match.
const (
	AddressID      StepID = "address"
	PasskeyID      StepID = "passkey"
	BackupID       StepID = "backup"
	MediaID        StepID = "media"
	LanguageID     StepID = "language"
	RootsID        StepID = "roots"
	DownloadsID    StepID = "downloads"
	TrashID        StepID = "trash"
	TargetsID      StepID = "targets"
	RemoteAccessID StepID = "remote-access"
	SlipStreamV1ID StepID = "slipstream-v1"
)

// IDs is every step, in order.
func IDs() []StepID {
	return []StepID{AddressID, PasskeyID, BackupID, MediaID, LanguageID, RootsID, DownloadsID, TrashID, TargetsID, RemoteAccessID, SlipStreamV1ID}
}
