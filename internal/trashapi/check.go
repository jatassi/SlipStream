package trashapi

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash"
)

type settingsInput struct {
	Body struct {
		Values map[string]json.RawMessage `json:"values" doc:"Each setting's new value by key, all or none; null resets one to its default"`
	}
}

func (h handlers) updateSettings(ctx context.Context, by identity.Admin, in *settingsInput) (*statusOutput, error) {
	if err := open(h.guides).Settings().Apply(ctx, in.Body.Values); err != nil {
		return nil, settingapi.Refused(err)
	}
	return h.status(ctx, by, nil)
}

type checkStarted struct {
	RunID int64 `json:"runId" doc:"The TRaSH Guides check run that started"`
}

type checkStartedOutput struct{ Body checkStarted }

func (h handlers) check(ctx context.Context, by identity.Admin, _ *struct{}) (*checkStartedOutput, error) {
	var who storage.UUID
	if account, ok := by.Account(); ok {
		who = account.Profile().ID.UUID
	}
	id, err := open(h.guides).CheckNow(ctx, who)
	if running, ok := errors.AsType[*tasks.ErrRunning](err); ok {
		return nil, checkRunning.At(running.Since, func(at string) string { return "The TRaSH Guides check has been running since " + at + "." })
	}
	if errors.Is(err, trash.ErrCheckOff) {
		return nil, checkOff.Because("Nothing follows TRaSH Guides, or Changes from TRaSH Guides is Don't check.")
	}
	if err != nil {
		return nil, err
	}
	return &checkStartedOutput{Body: checkStarted{RunID: int64(id)}}, nil
}
