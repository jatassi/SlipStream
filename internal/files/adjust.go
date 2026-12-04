package files

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Downloaded is a live, unmade file of a Work with the cells it fills.
// Items are the Work's Items it holds, in tree order. LandedAt is its first files_imported.at, Replaced whether that landing
// replaced files, and Original the Work's original language, "" when
// unknown.
type Downloaded struct {
	Work     works.WorkID
	Edition  targets.Edition
	File     File
	Items    []works.ItemID
	Fills    []targets.TargetID
	LandedAt time.Time
	Replaced bool
	Original release.Language
}

// Downloaded is each live, unmade file of the Works, with the cells it
// fills.
func (f *Files) Downloaded(_ context.Context, _ storage.Reader[file], _ works.Among[works.WorkID]) (map[works.WorkID][]Downloaded, error) {
	return map[works.WorkID][]Downloaded{}, nil
}

// RepointDerived moves every derived_from_file_id naming from to to, the
// swap's step 3.
func (f *Files) RepointDerived(_ context.Context, _ *storage.Tx[file], _, _ ID) error {
	panic("not built: FL")
}
