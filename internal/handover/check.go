package handover

import (
	"context"
	"time"
)

// Checks answers Check on the target. The root binds every func.
type Checks struct {
	// Free is the data dir's free bytes.
	Free func(ctx context.Context) (int64, error)
	// Record is this disk's lifecycle op name.
	Record func() (string, error)
	// Certificate is (*certificates.Certificates).CheckFiles.
	Certificate func(ctx context.Context, cert, key, name string) error
	// Mail is mail.ReadSettings, then a dial per its Security.
	Mail func(ctx context.Context) (host string, port uint16, reached, set bool, err error)
	// Zone is node.zone.
	Zone func() *time.Location
}
