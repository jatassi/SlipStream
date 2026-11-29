package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/setting"
)

type Install string

const (
	InstallAutomatic Install = "automatic"
	InstallTell      Install = "tell"
)

type Versions string

const (
	VersionsStable Versions = "stable"
	VersionsBeta   Versions = "beta"
)

var (
	InstallSetting = setting.Choice[Install]{Key: "updates.install", Label: "Install updates", Default: InstallAutomatic, Options: []setting.Option[Install]{
		{Value: InstallAutomatic, Label: "Automatically in the Maintenance window"}, {Value: InstallTell, Label: "Only tell me"},
	}}
	VersionsSetting = setting.Choice[Versions]{Key: "updates.versions", Label: "Versions to install", Default: VersionsStable, Options: []setting.Option[Versions]{
		{Value: VersionsStable, Label: "Stable versions only"}, {Value: VersionsBeta, Label: "Stable and beta versions"},
	}}
	WaitSetting = setting.Duration{
		Key: "updates.wait", Label: "Wait before installing a new version", Default: 24 * time.Hour, Min: 0, Max: 30 * 24 * time.Hour, Step: time.Hour,
		Description: "Counted from when the version was published. Update now ignores it.",
	}
	CheckCadence = setting.Duration{
		Key: "tasks.update-check.cadence", Label: "Check for updates every", Default: 24 * time.Hour, Min: time.Hour, Max: 7 * 24 * time.Hour, Step: time.Hour,
		Floor: "GitHub allows 60 checks an hour from one network.",
	}
	InstallDays = setting.Duration{Key: "tasks.update-install.cadence", Label: "Install updates every", Default: 24 * time.Hour, Min: 24 * time.Hour, Max: 7 * 24 * time.Hour, Step: 24 * time.Hour}
)

type Settings struct {
	Install  Install
	Versions Versions
	Wait     time.Duration
}

func (u *Updates) Settings() setting.Panel { return nil }
