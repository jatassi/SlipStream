package files_test

import (
	"context"
	"maps"
	"sync"
	"testing"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storing"
)

type probeRacing struct {
	files.Disk
	once   sync.Once
	during func()
}

func (d *probeRacing) Move(ctx context.Context, root roots.ID, from, to storing.Rel, carry bool) (storing.Placed, error) {
	moved, err := d.Disk.Move(ctx, root, from, to, carry)
	d.once.Do(d.during)
	return moved, err
}

func TestProbeRenameBackDuringQueueMove(t *testing.T) {
	s := shelved(t)
	disk := &probeRacing{Disk: s.held}
	svc := s.on(files.NoGrabs{}, disk)
	var back error
	disk.during = func() { _, back = svc.Change(t.Context(), admin, holding(s.both, s.hd, s.web), deleting) }
	s.change(t, svc, holding(s.both), keeping)
	if back != nil {
		t.Fatal(back)
	}
	if disk := s.onDisk(t); !maps.Equal(disk, map[string]string{"Shelf w1/Shelf w1 - Scarf - HD.mkv": "webdl"}) {
		t.Fatalf("the root holds %v, want the WEB-DL back at the name it filled before", disk)
	}
}
