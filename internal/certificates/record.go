package certificates

import (
	"crypto"
	"time"
)

// Record is the one stored state, certificates_state.
type Record struct {
	// Served is nil until a certificate is issued or read.
	Served  *Served
	Attempt Attempt
}

type Served struct {
	Name string
	From SourceID
	// Chain is DER, leaf first.
	Chain     [][]byte
	Key       crypto.Signer
	NotBefore time.Time
	NotAfter  time.Time
	// CertID is the ARI id, empty for files.
	CertID string
	// Window is nil when the directory lists no renewalInfo.
	Window *Window
	// Files is the digest of the files read, nil for an ACME source.
	Files *[32]byte
}

// Window is the renewal window ARI suggested, and when it was read.
type Window struct{ Start, End, ReadAt time.Time }

type AttemptKind uint8

const (
	Idle AttemptKind = iota
	AwaitingTerms
	Failed
)

type Attempt struct {
	Kind AttemptKind
	// Cause is why a Failed attempt failed.
	Cause Cause
	// RetryAt is when a Failed attempt runs again. Zero waits until the
	// settings change.
	RetryAt time.Time
	// TermsURL is the terms an AwaitingTerms attempt waits on.
	TermsURL string
	FailedAt time.Time
}

// Cause is typed, so Health and the dialog each choose their sentence.
type Cause struct {
	Kind CauseKind
	Host string
	Port uint16
	// Record is the CAA record that refused the CA.
	Record string
	// Detail is the CA's problem detail, for the log only.
	Detail string
}

type CauseKind uint8

const (
	CauseUnreachable CauseKind = iota + 1
	CauseCAA
	CauseRateLimited
	CauseRefused
	CauseNoTLSALPN
	CauseDirectory
	CauseFiles
	CauseExpired
)

// Stage is what Health, the API, the dialog and the Tasks page read of
// the record.
type Stage uint8

const (
	None Stage = iota
	PendingTerms
	WaitingForName
	Ordering
	Valid
	Renewing
	FailedStage
	Expired
)

// NameCheck is whether the name reaches the Relay Node, so a CA can
// validate it.
type NameCheck struct {
	Ready  bool
	Reason NameReason
	// Record is the CAA record behind a CAA reason.
	Record string
}

type NameReason uint8

const (
	RelayAway NameReason = iota + 1
	NoListener
	NoForward
	NotOnlyRelay
	CAA
	Cloudflare
)
