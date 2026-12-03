package mediaservers

import (
	"testing"

	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/secret"
)

// SealCredential seals c for server id's row, as Save stores it.
func SealCredential(sealer *secret.Sealer, id link.ServerID, c link.Credential) (secret.Sealed, error) {
	return sealCredential(sealer, id, c)
}

// MeasurePlexPrefsWrite sets whether PublishRelay writes to Plex until t
// ends.
func MeasurePlexPrefsWrite(t *testing.T, measured bool) {
	was := prefsWriteMeasured
	prefsWriteMeasured = func() bool { return measured }
	t.Cleanup(func() { prefsWriteMeasured = was })
}
