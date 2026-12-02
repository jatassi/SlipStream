package link

import "context"

// Prefs is a server's settings SlipStream writes, on a kind that has them.
type Prefs interface {
	// SetCustom sets the server's custom server access URLs to urls, the
	// whole list.
	SetCustom(ctx context.Context, urls []string) error
}
