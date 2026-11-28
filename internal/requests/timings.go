package requests

import "time"

type Timings struct {
	// Settle is how long the loop gathers change events before a pass.
	Settle time.Duration `yaml:"settle"`
}

func DefaultTimings() Timings { return Timings{Settle: 2 * time.Second} }
