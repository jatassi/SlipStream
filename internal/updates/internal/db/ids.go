package db

// RunID is an update run's id, the record's.
type RunID string

// Singleton is the id of updates_settings' and updates_state's one row.
type Singleton int64

// KeyID is the hex of the minisign key id that verified a version.
type KeyID string
