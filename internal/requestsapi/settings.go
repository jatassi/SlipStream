package requestsapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/settingapi"
)

func getRequestSettings(n Owner) func(context.Context, identity.Admin, *struct{}) (*settingsOutput, error) {
	return func(ctx context.Context, _ identity.Admin, _ *struct{}) (*settingsOutput, error) {
		return settingsOf(ctx, owned(n).Panel())
	}
}

func updateRequestSettings(n Owner) func(context.Context, identity.Admin, *settingsInput) (*settingsOutput, error) {
	return func(ctx context.Context, _ identity.Admin, in *settingsInput) (*settingsOutput, error) {
		p := owned(n).Panel()
		if err := p.Apply(ctx, setting.Patch(in.Body.Values)); err != nil {
			return nil, answer(err)
		}
		return settingsOf(ctx, p)
	}
}

func settingsOf(ctx context.Context, p setting.Panel) (*settingsOutput, error) {
	fields, err := p.Fields(ctx)
	if err != nil {
		return nil, err
	}
	return &settingsOutput{Body: requestSettings{Settings: settingapi.FieldsOf(fields)}}, nil
}
