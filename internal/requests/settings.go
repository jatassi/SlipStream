package requests

import (
	"time"

	"github.com/jatassi/slipstream/internal/setting"
)

const day = 24 * time.Hour

var (
	Open         = setting.Switch{Key: "requests.open", Label: "Take Requests", Default: true}
	DelayedAfter = setting.Duration{Key: "requests.delayedAfter", Label: "Mark a Request Delayed after", Default: 3 * day, Min: day, Max: 30 * day, Step: day}
	LongestGap   = setting.Duration{Key: "requests.longestGap", Label: "Search for a requested file at least every", Default: day, Min: time.Hour, Max: 7 * day, Step: time.Hour}
	Searches     = setting.Count{Key: "requests.searches", Label: "Member searches a minute", Default: 60, Min: 1, Max: 600, Unit: setting.Noun{One: "search", Many: "searches"}}
)

// Panel is the Requests section of Settings, over requests_settings and
// requests_default_limit.
func (s *Requests) Panel() setting.Panel { return nil }

// GapTooLongError refuses a patch that leaves longestGap at or above
// delayedAfter, naming the key the patch moved.
type GapTooLongError struct {
	Key          string
	Gap, Delayed time.Duration
}

func (e *GapTooLongError) Error() string {
	return "the longest gap between searches is " + e.Gap.String() + ", which isn't shorter than the Delayed time of " + e.Delayed.String()
}
