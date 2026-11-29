package updates

import (
	"context"

	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
)

// Started records Update installed for a version that started without a
// run, such as a Docker pull or a package upgrade: state.json's accepted
// is below self and no lifecycle record is open. It then raises accepted,
// so the version is recorded once. A first start, with no accepted yet,
// only accepts itself.
func (u *Updates) Started(ctx context.Context) error {
	if u.cfg.Self.Development() {
		return nil
	}
	s, err := u.cfg.State.Read()
	if err != nil || !s.Accepted.Less(u.cfg.Self.Version) {
		return err
	}
	if s.Accepted.Compare(semver.Version{}) == 0 {
		return u.cfg.State.accept(u.cfg.Self.Version)
	}
	if _, open, err := u.cfg.Dir.Read(); err != nil || open {
		return err
	}
	if err := u.write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return InstalledRow.Record(ctx, tx, u.cfg.History, InstalledFacts{From: s.Accepted.String(), To: u.cfg.Self.Version.String(), At: u.cfg.Clock()})
	}); err != nil {
		return err
	}
	return u.cfg.State.accept(u.cfg.Self.Version)
}
