package updatesapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
)

// open is the Controller's Updates. Routes mounts only on a Controller's
// half.
func open(n Owner) *updates.Updates {
	u, ok := n.Updates()
	if !ok {
		panic("updatesapi: an operation ran on a Node that is no Controller")
	}
	return u
}

// answer maps the run's refusals to their problems.
func answer(err error) error {
	for _, c := range []struct {
		err  error
		code *api.Code
	}{
		{updates.ErrNoUpdate, noUpdate},
		{updates.ErrRunning, updateRunning},
		{updates.ErrNotUpdating, notUpdating},
		{updates.ErrDocker, dockerInstall},
		{updates.ErrTooLateToCancel, tooLateToCancel},
		{updates.ErrDevelopment, developmentBuild},
		{lifecycle.ErrBusy, api.LifecycleBusy},
	} {
		if errors.Is(err, c.err) {
			return c.code
		}
	}
	return err
}

func previewUpdate(n Owner) func(context.Context, identity.Admin, *struct{}) (*previewOutput, error) {
	return func(ctx context.Context, _ identity.Admin, _ *struct{}) (*previewOutput, error) {
		p, err := open(n).Preview(ctx)
		if err != nil {
			return nil, answer(err)
		}
		out := preview{Version: p.Version.String(), Stops: jobsOf(p.Stops), Streams: make([]stream, len(p.Streams)), DockerWorkers: dockerWorkersOf(p.DockerWorkers)}
		for i, s := range p.Streams {
			out.Streams[i] = stream{Node: string(s.Node), Playing: s.Playing}
		}
		return &previewOutput{Body: out}, nil
	}
}

func installUpdate(n Owner) func(context.Context, identity.Admin, *installInput) (*struct{}, error) {
	return func(ctx context.Context, admin identity.Admin, in *installInput) (*struct{}, error) {
		v, err := semver.Parse(in.Body.Version)
		if err != nil {
			return nil, noUpdate
		}
		account, _ := admin.Account()
		if err := open(n).Install(ctx, account, v); err != nil {
			return nil, answer(err)
		}
		return &struct{}{}, nil
	}
}
