package updatesapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
)

func previewRollback(n Owner) func(context.Context, identity.Admin, *struct{}) (*rollbackPreviewOutput, error) {
	return func(ctx context.Context, _ identity.Admin, _ *struct{}) (*rollbackPreviewOutput, error) {
		p, err := open(n).RollbackPreview(ctx)
		if err != nil {
			return nil, refusal(err)
		}
		out := rollbackPreview{
			Version: p.Version.String(), Backup: backup{Name: p.Backup.Name.String(), TakenAt: p.Backup.TakenAt},
			Lost: lost{Grabs: p.Lost.Grabs, Imports: p.Lost.Imports}, DockerWorkers: make([]dockerWorker, len(p.DockerWorkers)),
		}
		for i, w := range p.DockerWorkers {
			out.DockerWorkers[i] = dockerWorker{Name: w.Name, Pull: w.Pull}
		}
		return &rollbackPreviewOutput{Body: out}, nil
	}
}

func rollBack(n Owner) func(context.Context, identity.Admin, *rollBackInput) (*struct{}, error) {
	return func(ctx context.Context, admin identity.Admin, in *rollBackInput) (*struct{}, error) {
		v, verr := semver.Parse(in.Body.Version)
		typed, terr := semver.Parse(in.Body.Typed)
		if verr != nil || terr != nil {
			return nil, typedMismatch
		}
		account, _ := admin.Account()
		if err := open(n).RollBack(ctx, account, v, typed); err != nil {
			return nil, refusal(err)
		}
		return &struct{}{}, nil
	}
}

// refusal maps a rollback's refusals to their problems.
func refusal(err error) error {
	if r, ok := errors.AsType[*updates.RollbackUnavailableError](err); ok {
		return rollbackUnavailable.With(api.NewEnum[rollbackReason](rollbackReasons[r.Reason]))
	}
	if errors.Is(err, updates.ErrTypedMismatch) {
		return typedMismatch
	}
	return answer(err)
}
