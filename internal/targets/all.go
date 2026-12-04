package targets

import (
	"context"

	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets/internal/db"
)

// All reads every Target in r.
func All(ctx context.Context, r storage.Reader[file]) ([]Target, error) {
	return listTargets(ctx, db.New(r))
}

// AllFormats reads every Custom Format in r, by name.
func AllFormats(ctx context.Context, r storage.Reader[file]) ([]StoredFormat, error) {
	return listFormats(ctx, db.New(r))
}

// AllProfiles reads every Profile in r, by name.
func AllProfiles(ctx context.Context, r storage.Reader[file]) ([]Profile, error) {
	return listProfiles(ctx, db.New(r))
}

// StarterIn is the starter Target in r, nil once it is deleted.
func StarterIn(ctx context.Context, r storage.Reader[file]) (*TargetID, error) {
	row, err := db.New(r).GetStarter(ctx)
	if err != nil {
		return nil, err
	}
	return row.TargetID, nil
}
