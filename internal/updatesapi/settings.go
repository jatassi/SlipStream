package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/settingapi"
)

func getUpdateSettings(n Owner) func(context.Context, identity.Admin, *struct{}) (*settingsOutput, error) {
	return func(ctx context.Context, _ identity.Admin, _ *struct{}) (*settingsOutput, error) {
		return settingsOf(ctx, open(n).Settings())
	}
}

func updateUpdateSettings(n Owner) func(context.Context, identity.Admin, *settingsInput) (*settingsOutput, error) {
	return func(ctx context.Context, _ identity.Admin, in *settingsInput) (*settingsOutput, error) {
		p := open(n).Settings()
		if err := p.Apply(ctx, in.Body.Values); err != nil {
			return nil, settingapi.Refused(err)
		}
		return settingsOf(ctx, p)
	}
}

func settingsOf(ctx context.Context, p setting.Panel) (*settingsOutput, error) {
	fields, err := p.Fields(ctx)
	if err != nil {
		return nil, err
	}
	return &settingsOutput{Body: updateSettings{Settings: settingapi.FieldsOf(fields)}}, nil
}
