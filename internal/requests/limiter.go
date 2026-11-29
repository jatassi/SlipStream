package requests

import (
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
)

// limiter counts each Account's Member calls that reach the catalog over
// a sliding minute, in Controller memory. It holds at most limiterCap
// Accounts, forgetting the stalest, as identity's failure limiter does.
type limiter struct {
	mu    sync.Mutex
	seen  map[identity.AccountID][]time.Time
	clock func() time.Time
}

const limiterCap = 65536

func newLimiter(clock func() time.Time) *limiter {
	return &limiter{seen: map[identity.AccountID][]time.Time{}, clock: clock}
}

// take counts one call, or answers *TooOftenError with the wait until the
// oldest call in the window leaves it. An Admin is never counted.
func (l *limiter) take(by identity.Account, perMinute int) error {
	p := by.Profile()
	if p.Admin {
		return nil
	}
	now := l.clock()
	l.mu.Lock()
	defer l.mu.Unlock()
	calls, known := l.seen[p.ID]
	for len(calls) > 0 && !calls[0].After(now.Add(-time.Minute)) {
		calls = calls[1:]
	}
	if len(calls) >= perMinute {
		return &TooOftenError{Wait: calls[len(calls)-perMinute].Add(time.Minute).Sub(now)}
	}
	if !known && len(l.seen) >= limiterCap {
		l.forgetStalest()
	}
	l.seen[p.ID] = append(calls, now)
	return nil
}

func (l *limiter) forgetStalest() {
	var stalest identity.AccountID
	var at time.Time
	for id, calls := range l.seen {
		if newest := calls[len(calls)-1]; at.IsZero() || newest.Before(at) {
			stalest, at = id, newest
		}
	}
	delete(l.seen, stalest)
}

// TooOftenError is a Member call over the searches a minute allows. Wait
// is until the oldest call in the window leaves it.
type TooOftenError struct{ Wait time.Duration }

func (e *TooOftenError) Error() string { return "more Member searches than a minute allows" }
