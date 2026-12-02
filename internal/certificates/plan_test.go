package certificates_test

import (
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/certificates"
)

var (
	t0      = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	le      = certificates.Settings{Name: "slipstream.example.com", Source: certificates.LetsEncrypt, RenewShare: 33}
	leDir   = certificates.Directory{URL: "https://acme.example/dir", Terms: "https://acme.example/terms/2"}
	ready   = certificates.NameCheck{Ready: true, Relay: "relay-fra"}
	accepts = func(s certificates.Settings) certificates.Settings {
		s.Terms = &certificates.Terms{Directory: leDir.URL, URL: leDir.Terms}
		return s
	}
)

// served is a 45-day certificate for le issued at start.
func served(s certificates.Settings, start time.Time) *certificates.Served {
	return &certificates.Served{Name: s.Name, From: s.ID(), NotBefore: start, NotAfter: start.Add(45 * 24 * time.Hour), CertID: "aki.serial"}
}

func TestPlan(t *testing.T) {
	acme := accepts(le)
	files := le
	files.Source, files.CertFile, files.KeyFile = certificates.Files, "/etc/ssl/slip.pem", "/etc/ssl/slip.key"
	other := acme
	other.Source, other.Directory = certificates.OtherCA, &url.URL{Scheme: "https", Host: "ca.example", Path: "/dir"}
	renamed := acme
	renamed.Name = "other.example.com"
	failed := func(retry time.Time) certificates.Attempt {
		return certificates.Attempt{Kind: certificates.Failed, Cause: certificates.Cause{Kind: certificates.CauseUnreachable}, RetryAt: retry}
	}
	fresh := served(acme, t0.Add(-24*time.Hour))
	withWindow := *fresh
	withWindow.Window = &certificates.Window{Start: t0.Add(-time.Minute), End: t0.Add(time.Hour)}
	facts := certificates.Facts{Now: t0, Name: ready, Directory: &leDir}

	for _, tc := range []struct {
		name string
		rec  certificates.Record
		set  certificates.Settings
		f    certificates.Facts
		want certificates.Step
	}{
		{"no name", certificates.Record{}, certificates.Settings{Source: certificates.LetsEncrypt}, facts, certificates.Nothing{}},
		{"failed, before its retry", certificates.Record{Attempt: failed(t0.Add(time.Minute))}, acme, facts, certificates.Wait{Until: t0.Add(time.Minute), Why: certificates.WaitRetry}},
		{"failed until the settings change", certificates.Record{Attempt: failed(time.Time{})}, acme, facts, certificates.Wait{Why: certificates.WaitSettings}},
		{"failed, its retry passed", certificates.Record{Attempt: failed(t0)}, acme, facts, certificates.Order{}},
		{"files", certificates.Record{Served: served(files, t0)}, files, certificates.Facts{Now: t0}, certificates.ReadFiles{}},
		{"terms not accepted", certificates.Record{}, le, facts, certificates.Wait{Why: certificates.WaitTerms}},
		{"terms changed", certificates.Record{}, acme, certificates.Facts{Now: t0, Name: ready, Directory: &certificates.Directory{URL: leDir.URL, Terms: leDir.Terms + "-new"}}, certificates.Wait{Why: certificates.WaitTerms}},
		{"a directory without terms", certificates.Record{}, le, certificates.Facts{Now: t0, Name: ready, Directory: &certificates.Directory{URL: leDir.URL}}, certificates.Order{}},
		{"name not ready", certificates.Record{}, acme, certificates.Facts{Now: t0, Name: certificates.NameCheck{Reason: certificates.NotOnlyRelay}, Directory: &leDir}, certificates.Wait{Why: certificates.WaitName}},
		{"nothing served", certificates.Record{}, acme, facts, certificates.Order{}},
		{"served expired", certificates.Record{Served: served(acme, t0.Add(-45*24*time.Hour))}, acme, facts, certificates.Order{}},
		{"served for another name", certificates.Record{Served: served(renamed, t0)}, acme, facts, certificates.Order{}},
		{"served from another source", certificates.Record{Served: served(acme, t0)}, other, certificates.Facts{Now: t0, Name: ready, Directory: &leDir}, certificates.Order{}},
		{"stored ARI window started", certificates.Record{Served: &withWindow}, acme, facts, certificates.Order{Replaces: "aki.serial"}},
		{"fresh ARI window started", certificates.Record{Served: fresh}, acme, certificates.Facts{Now: t0, Name: ready, Directory: &leDir, Window: withWindow.Window}, certificates.Order{Replaces: "aki.serial"}},
		{"less than the share left", certificates.Record{Served: served(acme, t0.Add(-31*24*time.Hour))}, acme, facts, certificates.Order{Replaces: "aki.serial"}},
		{"more than the share left", certificates.Record{Served: served(acme, t0.Add(-30*24*time.Hour))}, acme, facts, certificates.Nothing{}},
		{"fresh", certificates.Record{Served: fresh}, acme, facts, certificates.Nothing{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := certificates.Plan(tc.rec, tc.set, tc.f); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Plan = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestApply(t *testing.T) {
	old := served(le, t0.Add(-40*24*time.Hour))
	next := *served(le, t0)
	window := certificates.Window{Start: t0, End: t0.Add(time.Hour), ReadAt: t0}
	cause := certificates.Cause{Kind: certificates.CauseUnreachable, Host: "relay-fra", Port: 443}
	from := map[string]certificates.Attempt{
		"idle":  {},
		"terms": {Kind: certificates.AwaitingTerms, TermsURL: "https://acme.example/terms/1"},
		"failed": {Kind: certificates.Failed, Cause: certificates.Cause{Kind: certificates.CauseDirectory},
			RetryAt: t0.Add(-time.Minute), FailedAt: t0.Add(-time.Hour)},
	}
	failedNow := certificates.Attempt{Kind: certificates.Failed, Cause: cause, RetryAt: t0.Add(15 * time.Minute), FailedAt: t0}
	termsNow := certificates.Attempt{Kind: certificates.AwaitingTerms, TermsURL: "https://acme.example/terms/2"}
	outcomes := map[string]certificates.Outcome{
		"issued":   certificates.Issued{Served: next},
		"failed":   certificates.FailedOut{Cause: cause, RetryAt: t0.Add(15 * time.Minute)},
		"terms":    certificates.NeedTerms{URL: "https://acme.example/terms/2"},
		"window":   certificates.WindowRead{Window: window},
		"settings": certificates.SettingsChanged{},
		"same":     certificates.Unchanged{},
	}
	withWindow := *old
	withWindow.Window = &window
	for _, tc := range []struct {
		from, outcome string
		attempt       certificates.Attempt
		served        *certificates.Served
	}{
		{"idle", "issued", certificates.Attempt{}, &next},
		{"idle", "failed", failedNow, old},
		{"idle", "terms", termsNow, old},
		{"idle", "window", certificates.Attempt{}, &withWindow},
		{"idle", "settings", certificates.Attempt{}, old},
		{"idle", "same", certificates.Attempt{}, old},
		{"terms", "issued", certificates.Attempt{}, &next},
		{"terms", "failed", failedNow, old},
		{"terms", "terms", termsNow, old},
		{"terms", "window", from["terms"], &withWindow},
		{"terms", "settings", from["terms"], old},
		{"terms", "same", from["terms"], old},
		{"failed", "issued", certificates.Attempt{}, &next},
		{"failed", "failed", failedNow, old},
		{"failed", "terms", termsNow, old},
		{"failed", "window", from["failed"], &withWindow},
		{"failed", "settings", certificates.Attempt{}, old},
		{"failed", "same", from["failed"], old},
	} {
		t.Run(tc.from+" "+tc.outcome, func(t *testing.T) {
			rec := certificates.Record{Served: old, Attempt: from[tc.from]}
			once := certificates.Apply(rec, outcomes[tc.outcome], t0)
			if want := (certificates.Record{Served: tc.served, Attempt: tc.attempt}); !reflect.DeepEqual(once, want) {
				t.Fatalf("Apply = %+v, want %+v", once, want)
			}
			if twice := certificates.Apply(once, outcomes[tc.outcome], t0); !reflect.DeepEqual(twice, once) {
				t.Fatalf("Apply twice = %+v, once %+v", twice, once)
			}
		})
	}
}
