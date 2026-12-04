package requests

import "time"

type Timings struct {
	// Settle is how long the loop gathers change events before a pass.
	Settle time.Duration `yaml:"settle"`
	// SuggestCache is how long a Member search keeps the catalog's
	// candidates for one query and Content Type. Config only: it paces
	// calls to the catalog.
	SuggestCache time.Duration `yaml:"suggest_cache"`
}

func DefaultTimings() Timings {
	return Timings{Settle: 2 * time.Second, SuggestCache: 10 * time.Minute}
}
