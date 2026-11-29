package updates

import "github.com/jatassi/slipstream/internal/health"

func (u *Updates) HealthSource() health.Source { return health.Source{} }
