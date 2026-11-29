package updates

import "context"

// Announce records Update failed once after the catalog seals.
func (u *Updates) Announce(context.Context) error { return errNotBuilt }
