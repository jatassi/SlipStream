package movie

import "github.com/jatassi/slipstream/internal/intake"

func (*Movie) IntakeV1() intake.V1Part { return intake.NoParts{}.IntakeV1() }
