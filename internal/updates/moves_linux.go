package updates

import (
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
)

func swapIn(m lifecycle.Move, _ semver.Version, _ time.Duration, before func(string) error) error {
	return swapInFile(m, before)
}

func putBack(m lifecycle.Move, _ semver.Version, _ time.Duration, before func(string) error) error {
	return putBackFile(m, before)
}
