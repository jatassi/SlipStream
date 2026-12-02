// Package library owns the certificates library set: the certificate
// settings a Backup carries.
package library

import (
	"embed"

	"github.com/jatassi/slipstream/internal/storage"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Schema is the certificates library set. It shares its name with the
// certificates local set, as the transfers sets do.
func Schema() storage.Schema[storage.Library] {
	return storage.NewSchema[storage.Library]("certificates", schemaFiles)
}
