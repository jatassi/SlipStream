package certificates

import "time"

// Facts are read once per run, before Plan.
type Facts struct {
	Now  time.Time
	Name NameCheck
	// Directory is the ACME source's directory, nil for files.
	Directory *Directory
	// Window is a fresh ARI read for the served certificate, nil when the
	// directory lists no renewalInfo.
	Window *Window
}

// Directory is what Plan reads of an ACME directory.
type Directory struct {
	URL string
	// Terms is the termsOfService URL, empty when the CA lists none.
	Terms string
	// Profile is tlsserver when the directory lists it, else empty.
	Profile string
}

type Step interface{ step() }

type (
	Nothing   struct{}
	ReadFiles struct{}
	Order     struct{ Replaces string }
	Wait      struct {
		Until time.Time
		Why   WaitReason
	}
)

type WaitReason uint8

const (
	WaitRetry WaitReason = iota + 1
	WaitSettings
	WaitTerms
	WaitName
)

func (Nothing) step()   {}
func (ReadFiles) step() {}
func (Order) step()     {}
func (Wait) step()      {}

// Plan is the decision table; the first row that holds wins:
//
//	settings have no name                            → Nothing
//	Failed and now < RetryAt                         → Wait{RetryAt}
//	Failed with zero RetryAt                         → Wait{until the settings change}
//	source Files                                     → ReadFiles
//	ACME and the directory's terms aren't accepted   → Wait{Terms}
//	the name doesn't reach the Relay Node            → Wait{Name}
//	nothing served for the name, expired, or another source → Order{}
//	ARI window started, or less than RenewShare left → Order{Replaces: CertID}
//	otherwise                                        → Nothing
func Plan(r Record, s Settings, f Facts) Step {
	if w, ok := held(r, s, f.Now); ok {
		return w
	}
	sv := r.Served
	switch {
	case s.Source == Files:
		return ReadFiles{}
	case f.Directory.Terms != "" && !s.accepted(*f.Directory):
		return Wait{Why: WaitTerms}
	case !f.Name.Ready:
		return Wait{Why: WaitName}
	case !sv.validFor(s.Name, f.Now) || sv.From != s.ID():
		return Order{}
	case renewalDue(*sv, s.RenewShare, f):
		return Order{Replaces: sv.CertID}
	}
	return Nothing{}
}

// held is Plan's first rows, which read neither the CA nor the files, so
// a run they answer reaches nothing outside.
func held(r Record, s Settings, now time.Time) (Step, bool) {
	switch {
	case s.Name == "":
		return Nothing{}, true
	case r.Attempt.Kind == Failed && now.Before(r.Attempt.RetryAt):
		return Wait{Until: r.Attempt.RetryAt, Why: WaitRetry}, true
	case r.Attempt.Kind == Failed && r.Attempt.RetryAt.IsZero():
		return Wait{Why: WaitSettings}, true
	}
	return nil, false
}

func renewalDue(sv Served, share int, f Facts) bool {
	w := sv.Window
	if f.Window != nil {
		w = f.Window
	}
	if w != nil && !f.Now.Before(w.Start) {
		return true
	}
	left := sv.NotAfter.Sub(f.Now)
	life := sv.NotAfter.Sub(sv.NotBefore)
	return left*100 < life*time.Duration(share)
}

type Outcome interface{ outcome() }

type (
	Issued    struct{ Served Served }
	FailedOut struct {
		Cause   Cause
		RetryAt time.Time
	}
	NeedTerms  struct{ URL string }
	WindowRead struct{ Window Window }
	// SettingsChanged is the Admin changing the name or the source, which
	// ends a failure that waits for it.
	SettingsChanged struct{}
	Unchanged       struct{}
)

func (Issued) outcome()          {}
func (FailedOut) outcome()       {}
func (NeedTerms) outcome()       {}
func (WindowRead) outcome()      {}
func (SettingsChanged) outcome() {}
func (Unchanged) outcome()       {}

// Apply is the transition table over Attempt, and the only writer of
// Served. Applying an outcome twice equals applying it once:
//
//	from \ outcome   Issued     FailedOut  NeedTerms      WindowRead/Unchanged  SettingsChanged
//	Idle             Idle+new   Failed     AwaitingTerms  Idle                  Idle
//	AwaitingTerms    Idle+new   Failed     AwaitingTerms  AwaitingTerms         AwaitingTerms
//	Failed           Idle+new   Failed     AwaitingTerms  Failed                Idle
//
// WindowRead also keeps the window on the served certificate.
func Apply(r Record, o Outcome, now time.Time) Record {
	switch o := o.(type) {
	case Issued:
		sv := o.Served
		return Record{Served: &sv}
	case FailedOut:
		r.Attempt = Attempt{Kind: Failed, Cause: o.Cause, RetryAt: o.RetryAt, FailedAt: now}
	case NeedTerms:
		r.Attempt = Attempt{Kind: AwaitingTerms, TermsURL: o.URL}
	case WindowRead:
		if r.Served != nil {
			sv := *r.Served
			w := o.Window
			sv.Window = &w
			r.Served = &sv
		}
	case SettingsChanged:
		if r.Attempt.Kind == Failed {
			r.Attempt = Attempt{}
		}
	}
	return r
}

// failureSpacing keeps failed validations to four an hour, under Let's
// Encrypt's five failed tries an hour for a name.
const failureSpacing = time.Hour / 4

// retryAt is when a failed attempt runs again: a quarter hour on, or the
// CA's Retry-After when that is later. A CA without tls-alpn-01 waits
// until the settings change.
func retryAt(c Cause, now, retryAfter time.Time) time.Time {
	if c.Kind == CauseNoTLSALPN {
		return time.Time{}
	}
	return later(now.Add(failureSpacing), retryAfter)
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}

// StageOf is the one reading of the record that Health, the API, the
// dialog and the Tasks page share. running is a run of the task in
// progress.
func StageOf(r Record, s Settings, f NameCheck, running bool, now time.Time) Stage {
	sv := r.Served
	valid := sv.validFor(s.Name, now)
	switch {
	case s.Name == "":
		return None
	case sv != nil && sv.Name == s.Name && !valid:
		return Expired
	case r.Attempt.Kind == Failed:
		return FailedStage
	case r.Attempt.Kind == AwaitingTerms && (s.Terms == nil || s.Terms.URL != r.Attempt.TermsURL):
		return PendingTerms
	case valid && (running || sv.From != s.ID()):
		return Renewing
	case valid:
		return Valid
	case s.Source != Files && !f.Ready:
		return WaitingForName
	}
	return Ordering
}
