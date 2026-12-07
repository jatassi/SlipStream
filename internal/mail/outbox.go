package mail

import (
	"context"
	"log/slog"
	"sync"
)

// Outbox sends the messages nobody waits for, after the response. Each
// Post sends on its own goroutine and logs any outcome but Sent.
type Outbox struct {
	send   Sender
	log    *slog.Logger
	ctx    context.Context
	cancel context.CancelFunc

	mu      sync.Mutex
	closed  bool
	flights sync.WaitGroup
}

func NewOutbox(s Sender, log *slog.Logger) *Outbox {
	ctx, cancel := context.WithCancel(context.Background())
	return &Outbox{send: s, log: log, ctx: ctx, cancel: cancel}
}

func (o *Outbox) Post(m Message) {
	o.Go(func(ctx context.Context) {
		out, err := o.send.Send(ctx, m)
		switch {
		case err != nil:
			o.log.Error("mail not sent", "to", m.To.Email, "subject", m.Subject, "err", err.Error())
		case out.Kind != Sent:
			o.log.Warn("mail not sent", "to", m.To.Email, "subject", m.Subject, "outcome", string(out.Kind), "reply", out.Reply)
		}
	}, "to", m.To.Email, "subject", m.Subject)
}

// Go runs f on its own goroutine for as long as the Outbox lives, so Close
// waits for it and cancels its ctx. Once closing it runs nothing and logs
// about, which names what wasn't sent.
func (o *Outbox) Go(f func(ctx context.Context), about ...any) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		o.log.Warn("mail not sent", append(about, "reason", "shutting down")...)
		return
	}
	o.flights.Go(func() { f(o.ctx) })
}

// Close takes no more messages and waits for those in flight. When ctx
// ends first it cancels them, waits for them to return and answers ctx's
// error.
func (o *Outbox) Close(ctx context.Context) error {
	o.mu.Lock()
	o.closed = true
	o.mu.Unlock()
	done := make(chan struct{})
	go func() {
		o.flights.Wait()
		close(done)
	}()
	defer o.cancel()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		o.cancel()
		<-done
		return ctx.Err() //nolint:wrapcheck // the caller's own deadline
	}
}
