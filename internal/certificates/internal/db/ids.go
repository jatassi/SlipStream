package db

// Singleton is the id of certificates_state's one row.
type Singleton int64

// SourceID is the digest of the source settings that made the served
// certificate.
type SourceID []byte
