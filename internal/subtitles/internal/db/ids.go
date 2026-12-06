package db

import "github.com/jatassi/slipstream/internal/storage"

// Singleton is the id of a one-row table, fixed at 1 by a CHECK.
type Singleton int64

type ReportID struct{ storage.UUID }
