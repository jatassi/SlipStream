package relaying

import (
	"context"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/relaying/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// TestTrafficKeepsThirtyOneUTCDays applies each relay result at a
// Controller clock east of UTC, then reads back the bytes kept per UTC
// day: days add up, the 31st day back is pruned, a day is the result's
// own UTC day whatever the Controller's zone, and a malformed result is
// refused.
func TestTrafficKeepsThirtyOneUTCDays(t *testing.T) {
	// 00:30 on 2 December in UTC+2 is still 1 December in UTC.
	now := time.Date(2026, 12, 2, 0, 30, 0, 0, time.FixedZone("UTC+2", 2*60*60))
	lib := storagetest.Library(t, nodes.Schema(), Schema())
	fra := role.NodeID{UUID: storage.NewUUID()}
	err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
		return nodestest.Insert(ctx, tx, fra, "relay-fra")
	})
	if err != nil {
		t.Fatal(err)
	}
	c := NewControl(ControlConfig{Library: lib, Now: func() time.Time { return now }})
	for _, r := range []struct {
		day     string
		in, out int64
		refused bool
	}{
		{day: "2026-12-01", in: 100, out: 1000},
		{day: "2026-12-01", in: 5, out: 50},
		{day: "2026-11-01", in: 7, out: 70},
		{day: "2026-10-31", in: 9, out: 90},
		{day: "1 December", in: 1, out: 1, refused: true},
		{day: "2026-11-30", in: -1, out: 1, refused: true},
	} {
		err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[file]) error {
			return c.Apply(ctx, tx, fra, &relayingv1.Result{Day: r.day, In: r.in, Out: r.out})
		})
		if (err != nil) != r.refused {
			t.Errorf("apply %d and %d bytes on %q: %v, want refused %v", r.in, r.out, r.day, err, r.refused)
		}
	}
	for _, tc := range []struct {
		since   string
		in, out int64
	}{
		{"2026-12-01", 105, 1050},
		{"2026-11-01", 112, 1120},
		{"0001-01-01", 112, 1120},
	} {
		err := lib.Read(t.Context(), func(ctx context.Context, rd storage.Reader[file]) error {
			sum, err := db.New(rd).SumTraffic(ctx, db.SumTrafficParams{NodeID: fra, Since: tc.since})
			if sum.InBytes != tc.in || sum.OutBytes != tc.out {
				t.Errorf("bytes kept since %s = %d in, %d out; want %d, %d", tc.since, sum.InBytes, sum.OutBytes, tc.in, tc.out)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
