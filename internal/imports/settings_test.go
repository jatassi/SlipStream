package imports_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/works"
)

func TestImportingSavedInACallersWriteIsWhatAnImportReads(t *testing.T) {
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), works.Schema(), targets.Schema(), roots.Schema(),
		downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), conversions.Schema(), transfers.LibrarySchema(), imports.Schema())
	save := func(p map[string]string) error {
		patch := setting.Patch{}
		for k, v := range p {
			patch[k] = json.RawMessage(v)
		}
		return lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return imports.SaveImportingIn(ctx, tx, patch)
		})
	}
	if err := save(map[string]string{imports.SmallestVideo.Key: `104857600`, imports.VideoExtensions.Key: `["mkv",".AVI"]`}); err != nil {
		t.Fatal(err)
	}
	err := save(map[string]string{imports.SmallestVideo.Key: `1`, imports.VideoExtensions.Key: `[]`})
	if _, ok := errors.AsType[*setting.RangeError](err); !ok {
		t.Errorf("saving no extensions = %v, want a *RangeError", err)
	}
	var rules imports.Rules
	err = lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		rules, err = imports.RulesIn(ctx, r)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if rules.Smallest != 104857600 || !rules.Videos.Video("a.avi") || rules.Videos.Video("a.mp4") {
		t.Errorf("the Importing settings read %+v, want 100 MB and only mkv and avi", rules)
	}
}
