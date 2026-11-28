package requests

import (
	"embed"

	"github.com/jatassi/slipstream/internal/storage"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Schema is requests' library.db schema set. Its rows name Works and
// Accounts, so it is listed after works and identity.
func Schema() storage.Schema[storage.Library] {
	return storage.NewSchema[storage.Library]("requests", schemaFiles)
}
