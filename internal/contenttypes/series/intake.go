package series

import "github.com/jatassi/slipstream/internal/intake"

func (*Series) IntakeV1() intake.V1Part { return intake.NoParts{}.IntakeV1() }
