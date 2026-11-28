package db

import "github.com/jatassi/slipstream/internal/storage"

type RequestID struct{ storage.UUID }

// Singleton is the id of requests_settings' one row.
type Singleton int64
