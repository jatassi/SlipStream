package certificates

import (
	"net/url"
	"time"

	"github.com/jatassi/slipstream/internal/secret"
)

// Source is where the certificate comes from.
type Source uint8

const (
	LetsEncrypt Source = iota + 1
	OtherCA
	Files
)

type Settings struct {
	// Name is the DNS name the certificate covers, empty until the DNS step.
	Name   string
	Source Source
	// Directory is the ACME directory of OtherCA.
	Directory *url.URL
	// EAB is OtherCA's External Account Binding, nil when it needs none.
	EAB *EAB
	// CertFile and KeyFile are the Files source's absolute paths.
	CertFile string
	KeyFile  string
	// RenewShare is the percent of the lifetime left that starts a renewal.
	RenewShare int
	// WarnWithin is how long before a file certificate expires Health warns.
	WarnWithin time.Duration
	// Terms are the last terms the Admin accepted, nil before any.
	Terms *Terms
}

type EAB struct {
	KeyID string
	// Key is the HMAC key.
	Key secret.Sealed
}

type Terms struct {
	Directory string
	URL       string
}

// SourceID is a digest of what makes a certificate: the source, its
// directory or file paths, and the name.
type SourceID [32]byte
