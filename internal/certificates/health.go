package certificates

import "github.com/jatassi/slipstream/internal/health"

// HealthSource is the certificate's items in the Remote access category.
func (*Certificates) HealthSource() health.Source { return health.Source{} }
