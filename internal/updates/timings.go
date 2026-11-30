package updates

import (
	"fmt"
	"time"
)

// Timings are the update run's config-only limits.
type Timings struct {
	// Quiesce is how long Finishing jobs waits before it puts the rest back.
	Quiesce time.Duration `yaml:"quiesce"`
	// Trial is how long the start-up check waits for the Node to be ready.
	Trial         time.Duration `yaml:"trial"`
	TrialAttempts int           `yaml:"trial_attempts"`
	WindowsRetry  time.Duration `yaml:"windows_retry"`
	// FetchStreams is how many Workers fetch from the Controller at once.
	FetchStreams int `yaml:"fetch_streams"`
	// CheckFailures is how many checks in a row fail before Health says so.
	CheckFailures int `yaml:"check_failures"`
	// AskAgain is how often a behind Worker asks the Controller again after
	// it had no set to give.
	AskAgain time.Duration `yaml:"ask_again"`
}

func DefaultTimings() Timings {
	return Timings{
		Quiesce:       10 * time.Minute,
		Trial:         2 * time.Minute,
		TrialAttempts: 2,
		WindowsRetry:  30 * time.Second,
		FetchStreams:  4,
		CheckFailures: 2,
		AskAgain:      5 * time.Minute,
	}
}

func (t Timings) Check(fail func(key string, err error)) {
	for _, d := range []struct {
		key string
		d   time.Duration
	}{
		{"quiesce", t.Quiesce}, {"trial", t.Trial}, {"windows_retry", t.WindowsRetry}, {"ask_again", t.AskAgain},
	} {
		if d.d <= 0 {
			fail("timings.updates."+d.key, fmt.Errorf("%s isn't longer than 0s", d.d))
		}
	}
	for _, n := range []struct {
		key string
		n   int
	}{
		{"trial_attempts", t.TrialAttempts}, {"fetch_streams", t.FetchStreams}, {"check_failures", t.CheckFailures},
	} {
		if n.n < 1 {
			fail("timings.updates."+n.key, fmt.Errorf("%d isn't 1 or more", n.n))
		}
	}
}
