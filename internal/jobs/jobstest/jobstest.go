// Package jobstest builds the start gate's update hold for tests that
// run a feature without a Node.
package jobstest

import (
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/live"
)

// Hold is an update hold nothing holds yet, over a hub of its own.
func Hold() *jobs.UpdateHold {
	return jobs.NewUpdateHold(live.NewHub([]live.Event{jobs.ChangedEvent}))
}
