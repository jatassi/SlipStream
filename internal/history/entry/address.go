package entry

import (
	"time"

	"github.com/jatassi/slipstream/internal/identity"
)

// Address is who a recorded entry is for beyond the Admins, how long its
// notice waits, and which waiting notice it replaces. The zero Address is
// what Record passes.
type Address struct {
	// Readers are in the owner's order, with no duplicates.
	Readers []identity.AccountID
	Wait    time.Duration
	Fold    Fold
}

// Fold names the waiting notice an entry replaces, "" for none. Owners
// build it; only notifications compares it.
type Fold string

// Reader is the Account a message is worded for.
type Reader struct {
	Account identity.AccountID
	// OpenIn is set only for an Email send.
	OpenIn []OpenIn
}

// OpenIn is one "Open in {App}" button.
type OpenIn struct {
	App string
	// URL is absolute.
	URL string
}
