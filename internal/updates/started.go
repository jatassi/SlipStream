package updates

import "context"

// Started records Update installed for a version that started without a
// run.
func (u *Updates) Started(context.Context) error { return errNotBuilt }
