package certificates

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
)

const (
	TaskID  tasks.TaskID  = "certificate-renewal"
	unitKey tasks.UnitKey = "certificate"
)

// Task is Certificate renewal: one unit that orders, renews or reads the
// certificate, shown while the UI and portal goes through the Relay Node.
func (c *Certificates) Task() tasks.Task {
	return tasks.Task{
		ID:      TaskID,
		Name:    "Certificate renewal",
		About:   "Gets the certificate for the UI and portal through the Relay Node, and renews it before it expires.",
		Group:   tasks.GroupOf(role.Relaying.Group()),
		Cadence: tasks.Every{Interval: Cadence, AtStart: true},
		Noun:    setting.Noun{One: "certificate", Many: "certificates"},
		Units: func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: unitKey, Label: "Certificate for the UI and portal", Place: tasks.OnController()}}, nil
		},
		Run:              c.runUnit,
		Shown:            c.cfg.Shown,
		WhileReconciling: tasks.Runs,
	}
}

func (c *Certificates) runUnit(ctx context.Context, _ tasks.Unit, _ *tasks.Progress) error {
	c.running.Store(true)
	defer c.running.Store(false)
	rec, err := c.load(ctx)
	if err != nil {
		return err
	}
	set, err := c.settings(ctx)
	if err != nil {
		return err
	}
	now := c.now()
	if step, ok := held(rec, set, now); ok {
		return waitWords(step)
	}
	facts, iss, err := c.facts(ctx, rec, set)
	var dirErr *directoryError
	if errors.As(err, &dirErr) {
		return c.end(ctx, set, nil, failure(dirErr, facts, now))
	}
	if err != nil {
		return err
	}
	step := Plan(rec, set, facts)
	return c.end(ctx, set, step, c.perform(ctx, step, iss, rec, set, facts))
}

// facts reads what Plan needs from outside: the name's reach and, for an
// ACME source, the directory and the served certificate's ARI window.
func (c *Certificates) facts(ctx context.Context, rec Record, set Settings) (Facts, *issuer, error) {
	f := Facts{Now: c.now()}
	if set.Source == Files {
		return f, nil, nil
	}
	name, err := c.cfg.NameReady(ctx, set.Name)
	if err != nil {
		return f, nil, err
	}
	f.Name = name
	iss, err := c.issuerFor(ctx, set)
	if err != nil {
		return f, nil, err
	}
	f.Directory = &iss.dir
	if rec.Served == nil || rec.Served.From != set.ID() {
		return f, iss, nil
	}
	if f.Window, err = iss.window(ctx, rec.Served, f.Now); err != nil {
		return f, nil, &directoryError{err}
	}
	return f, iss, nil
}

// perform does the step through the source's effect and says how it went.
func (c *Certificates) perform(ctx context.Context, step Step, iss *issuer, rec Record, set Settings, f Facts) Outcome {
	switch s := step.(type) {
	case ReadFiles:
		return readFiles(set, f.Now)
	case Order:
		if err := c.register(ctx, iss, set); err != nil {
			return failure(err, f, c.now())
		}
		sv, err := iss.order(ctx, set, s.Replaces)
		if err != nil {
			c.cfg.Log.Warn("certificate order failed", "name", set.Name, "err", err)
			return failure(err, f, c.now())
		}
		return Issued{Served: sv}
	case Wait:
		if s.Why == WaitTerms {
			return NeedTerms{URL: f.Directory.Terms}
		}
	}
	if f.Window != nil && rec.Served != nil {
		return WindowRead{Window: *f.Window}
	}
	return Unchanged{}
}

// end commits the outcome and gives the run its result on the Tasks page.
func (c *Certificates) end(ctx context.Context, set Settings, step Step, o Outcome) error {
	if err := c.commit(ctx, o); err != nil {
		return err
	}
	switch o := o.(type) {
	case FailedOut:
		return errors.New(failedWords(o.Cause, set))
	case NeedTerms:
		return tasks.SkipOwned("Skipped until you accept the CA's terms in Remote access.")
	}
	if w, ok := step.(Wait); ok && w.Why == WaitName {
		return tasks.SkipOwned("Skipped until the name's DNS records name only the Relay Node.")
	}
	return nil
}

func waitWords(step Step) error {
	w, ok := step.(Wait)
	if !ok {
		return nil
	}
	if w.Why == WaitSettings {
		return tasks.SkipOwned("Skipped until you choose another certificate source in Remote access.")
	}
	return tasks.SkipOwned("Skipped because the last try failed. SlipStream tries again after a quarter of an hour.")
}
