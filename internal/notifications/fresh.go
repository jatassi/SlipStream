//nolint:unused // FR fills and calls these in wave 3.
package notifications

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/storage"
)

// world is what ends a Member connection's pause, read once per pass and
// per status read.
type world struct {
	mailSetUp bool
	// mailSaved is zero for never.
	mailSaved   time.Time
	memberLocal bool
	// emails are the addresses of the owners of loaded Emails paused for
	// mail_recipient.
	emails map[identity.AccountID]string
}

// lifts is, per pause reason, what ends the pause.
var lifts = map[providers.ReasonCode]func(c Connection, l Line, w world) bool{}

// fresh is whether l starts afresh: it is behind c's revision, or c is a
// Member's connection, paused, and its reason lifts.
func fresh(c Connection, l Line, _ world) bool { return l.Revision < c.Revision }

func (s *Service) worldIn(context.Context, storage.Reader[file], []identity.AccountID) (world, error) {
	return world{}, nil
}

// Freshened is the one wake for a change elsewhere that may end a pause:
// mail saved, the local network allowed, an Account's address changed.
func (s *Service) Freshened(context.Context) error { return nil }
