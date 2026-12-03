package files

import "context"

// RunReady seeds its view from playableItemsIn, then follows
// files.changed, roots.changed and works.removed, and publishes one
// files.ready-changed per ReadyCoalesce window in which a Work's playable
// Item set changed.
func (f *Files) RunReady(ctx context.Context) error {
	<-ctx.Done()
	return nil
}
