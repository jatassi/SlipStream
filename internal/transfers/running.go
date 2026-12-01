package transfers

import (
	"context"
	"slices"

	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/storage"
)

// Running is every Transfer its receiver copies now, which an update
// waits on. The rest wait in line and keep their place, and one whose
// files are all verified waits only for its purpose to place them.
func (t *Transfers) Running(ctx context.Context, rd storage.Reader[storage.Library]) ([]jobs.Job, error) {
	s, err := t.take(ctx, rd, t.cfg.Board())
	if err != nil {
		return nil, err
	}
	var out []jobs.Job
	for _, tr := range s.transfers {
		copying := slices.ContainsFunc(tr.Files, func(f File) bool { return !f.Verified })
		if copying && s.receiving(tr, s.dest(tr)).GetActive() {
			out = append(out, jobs.Job{Kind: "transfer", Label: tr.Files[0].Name})
		}
	}
	return out, nil
}
