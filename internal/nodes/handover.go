package nodes

import (
	"context"
	"errors"
	"fmt"

	"github.com/jatassi/slipstream/internal/nodes/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
)

// Stamp is the last Controller change this library recorded.
type Stamp struct {
	HandoverID string
	// Outcome is "changed", "failed", or "" with no change recorded.
	Outcome string
}

// HandoverFacts is what the Handover Write records on nas's library.
type HandoverFacts struct {
	ID string
	// Generation is the verified notice's.
	Generation uint64
	Self       ID
	Redirector ID
	// Following is the entries home committed.
	Following []ID
	By        string
	// TimeZone is the Time zone home answered, nil without one.
	TimeZone *string
}

var ErrGeneration = errors.New("the notice's generation isn't the next one")

// ReadStamp is nodes_generation's generation and last stamp.
func ReadStamp(ctx context.Context, r storage.Reader[file]) (generation uint64, s Stamp, err error) {
	row, err := db.New(r).GetGeneration(ctx)
	if err != nil {
		return 0, Stamp{}, fmt.Errorf("read the Controller generation: %w", err)
	}
	return uint64(row.Generation), stampOf(row), nil //nolint:gosec // the CHECK keeps it at 0 or more
}

func stampOf(row db.NodesGeneration) Stamp {
	if row.HandoverID == nil {
		return Stamp{}
	}
	return Stamp{HandoverID: *row.HandoverID, Outcome: *row.HandoverOutcome}
}

// HandoverWrite is the nodes part of the Handover Write, once per ID. A stamp
// naming ID returns wrote false. Generation must be the stored one plus 1.
// It raises the generation, stamps (ID, changed), sets the pending announce
// (By, Redirector), fills nodes_following from Following, withdraws unused
// Join Codes, deletes Self's address and dial rows, and sets the time zone
// when answered.
func HandoverWrite(ctx context.Context, tx *storage.Tx[file], f HandoverFacts) (wrote bool, err error) {
	q := db.New(tx)
	row, err := q.GetGeneration(ctx)
	if err != nil {
		return false, fmt.Errorf("read the Controller generation: %w", err)
	}
	if stampOf(row).HandoverID == f.ID {
		return false, nil
	}
	if f.Generation != uint64(row.Generation)+1 { //nolint:gosec // the CHECK keeps it at 0 or more
		return false, ErrGeneration
	}
	gen := int64(f.Generation) //nolint:gosec // one more than a stored int64
	err = q.SetHandoverChanged(ctx, db.SetHandoverChangedParams{
		Generation: gen, HandoverID: &f.ID, AnnounceBy: f.By, AnnounceFrom: f.Redirector,
	})
	if err != nil {
		return false, fmt.Errorf("stamp the Controller change: %w", err)
	}
	for _, n := range f.Following {
		if err := q.InsertFollowing(ctx, db.InsertFollowingParams{NodeID: n, RedirectorID: f.Redirector, Generation: gen}); err != nil {
			return false, fmt.Errorf("record node %s as following: %w", n, err)
		}
	}
	if err := q.DeleteUnusedJoinCodes(ctx); err != nil {
		return false, fmt.Errorf("withdraw the unused Join Codes: %w", err)
	}
	if err := q.DeleteAddresses(ctx, f.Self); err != nil {
		return false, fmt.Errorf("delete this Node's addresses: %w", err)
	}
	if err := q.DeleteDials(ctx, f.Self); err != nil {
		return false, fmt.Errorf("delete the addresses the Controller used to reach this Node: %w", err)
	}
	if f.TimeZone != nil {
		if err := q.SetTimeZone(ctx, *f.TimeZone); err != nil {
			return false, fmt.Errorf("set the Time zone: %w", err)
		}
	}
	return true, nil
}

// ReleaseWrite stamps (id, failed) once; wrote false when the stamp names id.
func ReleaseWrite(ctx context.Context, tx *storage.Tx[file], id string) (wrote bool, err error) {
	q := db.New(tx)
	row, err := q.GetGeneration(ctx)
	if err != nil {
		return false, fmt.Errorf("read the Controller generation: %w", err)
	}
	if stampOf(row).HandoverID == id {
		return false, nil
	}
	if err := q.SetHandoverFailed(ctx, &id); err != nil {
		return false, fmt.Errorf("stamp the failed Controller change: %w", err)
	}
	return true, nil
}

// Announce is the pending "Controller changed" announce; ok false when none.
func Announce(ctx context.Context, r storage.Reader[file]) (by string, from ID, ok bool, err error) {
	row, err := db.New(r).GetGeneration(ctx)
	if err != nil {
		return "", ID{}, false, fmt.Errorf("read the pending announce: %w", err)
	}
	if row.AnnounceFrom.IsZero() {
		return "", ID{}, false, nil
	}
	return row.AnnounceBy, row.AnnounceFrom, true, nil
}

// ClearAnnounce drops the pending announce once it is recorded.
func ClearAnnounce(ctx context.Context, tx *storage.Tx[file]) error {
	if err := db.New(tx).ClearAnnounce(ctx); err != nil {
		return fmt.Errorf("clear the pending announce: %w", err)
	}
	return nil
}
