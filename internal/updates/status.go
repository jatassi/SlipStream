package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
)

// Status is the update for StatusReply.Update and the tray.
type Status struct {
	// Run is the update record while one stands.
	Run *lifecycle.Update
	// Available is the version Update now installs, on a Controller.
	Available *semver.Version
}

// RecordStatus is d's update record as status reports it, on any Node.
func RecordStatus(d lifecycle.Dir) (Status, error) {
	op, _, err := d.Read()
	if err != nil {
		return Status{}, err
	}
	rec, _ := op.(*lifecycle.Update)
	return Status{Run: rec}, nil
}

func (u *Updates) Status(ctx context.Context) (Status, error) {
	s, err := RecordStatus(u.cfg.Dir)
	if err != nil {
		return s, err
	}
	err = u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		c, ok, err := u.candidateIn(ctx, r, Admin)
		if ok {
			s.Available = &c.Version
		}
		return err
	})
	return s, err
}
