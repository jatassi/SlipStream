package updates

import (
	"embed"

	"github.com/jatassi/slipstream/internal/storage"
)

//go:embed schema/*.sql
var schemaFiles embed.FS

// Schema is updates' library.db schema set. Its rows name Nodes, so it is
// listed after nodes, and last, after requests.
func Schema() storage.Schema[storage.Library] {
	return storage.NewSchema[storage.Library]("updates", schemaFiles)
}
