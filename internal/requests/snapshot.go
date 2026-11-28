package requests

import (
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/works"
)

// Row is one Request as every read sees it.
type Row struct {
	stored
	Requester *Person
	Reading   Out
	// Progress is summed over Reading.Downloads, as last recorded.
	Progress  *grabs.Progress
	GonePicks []Pick
	// Items are the live Items its picks name.
	Items []works.ItemID
}

type View uint8

const (
	ViewPending View = iota
	ViewInProgress
	ViewAvailable
	ViewDenied
)

type Counts struct{ Pending, InProgress, Available, Denied, Delayed int }
