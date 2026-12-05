//go:build online

package trash_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/jatassi/slipstream/conformance/internal/shape"
	conformance "github.com/jatassi/slipstream/conformance/trash"
	"github.com/jatassi/slipstream/internal/trash"
)

// TestGitHubConforms reads TRaSH Guides' master from GitHub as SlipStream
// does, unauthenticated, so it needs no secret.
func TestGitHubConforms(t *testing.T) {
	var bodies []shape.Body
	tgt := conformance.Target{Endpoints: trash.DefaultEndpoints(), Client: &http.Client{Timeout: time.Minute}}
	if *shape.Update {
		tgt.Record = func(key string, body []byte) { bodies = append(bodies, shape.Body{Key: key, JSON: body}) }
	}
	conformance.Run(t, tgt)
	if *shape.Update && !t.Failed() {
		if err := shape.Write("shape.json", bodies); err != nil {
			t.Fatal(err)
		}
	}
}
