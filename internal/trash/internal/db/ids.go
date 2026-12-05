package db

import "github.com/jatassi/slipstream/internal/storage"

type TrackingID struct{ storage.UUID }

// Singleton is the id of trash_state's and trash_settings' one row.
type Singleton int64
