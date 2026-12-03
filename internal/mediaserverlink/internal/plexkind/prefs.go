package plexkind

import (
	"context"
	"strings"
)

// prefsFacts are the /:/prefs ids SetCustom writes.
type prefsFacts struct {
	// Measured is whether a recorded run confirmed Plex takes the write
	// without a restart and plex.tv lists what it wrote. While it is false
	// SlipStream writes nothing to Plex, and the conformance case skips.
	Measured bool
	// Custom is the comma-separated custom server access URLs.
	Custom string
}

var plexPrefsWrite = prefsFacts{Measured: true, Custom: "customConnections"}

func PrefsWriteMeasured() bool { return plexPrefsWrite.Measured }

// SetCustom checks the server is the one SlipStream saved, then PUTs
// /:/prefs with urls as customConnections.
func (c *conn) SetCustom(ctx context.Context, urls []string) error {
	if c.base != nil {
		return unreachable(c.base)
	}
	s, err := c.c.Server(ctx)
	if err != nil {
		return fail(ctx, err)
	}
	if _, err := c.identity(s.MachineIdentifier, s.FriendlyName, s.Version); err != nil {
		return err
	}
	return fail(ctx, c.c.SetPref(ctx, plexPrefsWrite.Custom, strings.Join(urls, ",")))
}
