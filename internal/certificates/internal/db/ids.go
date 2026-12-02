package db

import "fmt"

// Singleton is the id of certificates_state's one row.
type Singleton int64

// SourceID is the digest of the source settings that made the served
// certificate, nil with none served.
type SourceID []byte

func (s *SourceID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*s = nil
	case []byte:
		*s = append(SourceID(nil), v...)
	default:
		return fmt.Errorf("SourceID: cannot scan %T", src)
	}
	return nil
}
