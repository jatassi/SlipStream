package handover_test

import (
	"fmt"
	"net/netip"
	"reflect"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

func nodeID(t *testing.T, n int) role.NodeID {
	t.Helper()
	u, err := storage.ParseUUID(fmt.Sprintf("00000000-0000-7000-8000-%012d", n))
	if err != nil {
		t.Fatal(err)
	}
	return role.NodeID{UUID: u}
}

func addresses(t *testing.T, s ...string) link.Addresses {
	t.Helper()
	var in []netip.AddrPort
	for _, a := range s {
		in = append(in, netip.MustParseAddrPort(a))
	}
	a, err := link.ParseAddresses(in)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// TestVerdict holds the spec's Preview: the first match wins, refused
// then asks then ready, asks are Workers that can't connect then
// stragglers, each by name, and tells ride every case.
func TestVerdict(t *testing.T) {
	const gib = 1 << 30
	home, nas, seedbox, edge, late, zed, abe := nodeID(t, 1), nodeID(t, 2), nodeID(t, 3), nodeID(t, 4), nodeID(t, 5), nodeID(t, 6), nodeID(t, 7)
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	winter := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	base := func() handover.Facts {
		return handover.Facts{
			Self:         handover.Member{ID: home, Name: "home", Standing: handover.StandingLive, Version: "2.4.0", Address: addresses(t, "192.168.1.10:7443")},
			Target:       handover.Member{ID: nas, Name: "nas", Standing: handover.StandingLive, Version: "2.4.0", Address: addresses(t, "192.168.1.20:7443")},
			Check:        handover.TargetCheck{Free: 10 * gib, Offsets: handover.OffsetsOf(london, winter)},
			LibraryBytes: gib,
			Rate:         handover.Rate{BytesPerSecond: gib / 64, From: handover.RatePair},
			Workers: []handover.Member{
				{ID: seedbox, Name: "seedbox", Standing: handover.StandingLive},
				{ID: edge, Name: "edge", Standing: handover.StandingLive},
				{ID: late, Name: "late", Standing: handover.StandingOffline},
			},
			SelfOffsets: handover.OffsetsOf(london, winter),
		}
	}
	rows := []struct {
		name    string
		facts   func(*handover.Facts)
		refusal *handover.Refusal
		asks    []handover.Ask
		tells   func(*handover.Tells)
		pages   bool
	}{
		{name: "ready", facts: func(*handover.Facts) {}},
		{name: "the Controller itself", facts: func(f *handover.Facts) { f.Target = f.Self },
			refusal: &handover.Refusal{Reason: handover.RefuseNotWorker}},
		{name: "offline before another version", facts: func(f *handover.Facts) {
			f.Target.Standing, f.Target.Version = handover.StandingOffline, "2.3.0"
		}, refusal: &handover.Refusal{Reason: handover.RefuseOffline}},
		{name: "another version", facts: func(f *handover.Facts) { f.Target.Version = "2.3.0" },
			refusal: &handover.Refusal{Reason: handover.RefuseVersion, TargetVersion: "2.3.0", SelfVersion: "2.4.0"}},
		{name: "mismatched", facts: func(f *handover.Facts) { f.Target.Standing = handover.StandingMismatched },
			refusal: &handover.Refusal{Reason: handover.RefuseVersion, TargetVersion: "2.4.0", SelfVersion: "2.4.0"}},
		{name: "home updating before reconciling", facts: func(f *handover.Facts) {
			f.Record, f.Reconciling = "update", handover.Reconciling
		}, refusal: &handover.Refusal{Reason: handover.RefuseUpdating, Busy: "update"}},
		{name: "nas restoring", facts: func(f *handover.Facts) { f.Check.Record = "restore" },
			refusal: &handover.Refusal{Reason: handover.RefuseRestoring, Busy: "restore"}},
		{name: "nas wiping", facts: func(f *handover.Facts) { f.Check.Record = "wipe" },
			refusal: &handover.Refusal{Reason: handover.RefuseWiping, Busy: "wipe"}},
		{name: "nas in another change", facts: func(f *handover.Facts) { f.Check.Record = "handover" },
			refusal: &handover.Refusal{Reason: handover.RefuseChanging, Busy: "handover"}},
		{name: "reconciling", facts: func(f *handover.Facts) { f.Reconciling = handover.Reconciling },
			refusal: &handover.Refusal{Reason: handover.RefuseReconciling}},
		{name: "superseded", facts: func(f *handover.Facts) { f.Reconciling = handover.Superseded },
			refusal: &handover.Refusal{Reason: handover.RefuseSuperseded}},
		{name: "space before asks", facts: func(f *handover.Facts) {
			f.Check.Free, f.CantConnect = 2*gib-1, []role.NodeID{seedbox}
		}, refusal: &handover.Refusal{Reason: handover.RefuseSpace, Need: 2 * gib, Free: 2*gib - 1}},
		{name: "exactly twice the library", facts: func(f *handover.Facts) { f.Check.Free = 2 * gib }},
		{name: "asks", facts: func(f *handover.Facts) {
			f.CantConnect = []role.NodeID{seedbox, edge}
			f.Stragglers = []handover.Straggler{{ID: zed, Redirector: home, Name: "zed"}, {ID: abe, Redirector: home, Name: "abe"}}
		}, asks: []handover.Ask{
			{Kind: handover.AskCantConnect, Node: edge, Name: "edge"},
			{Kind: handover.AskCantConnect, Node: seedbox, Name: "seedbox"},
			{Kind: handover.AskStraggler, Node: abe, Name: "abe"},
			{Kind: handover.AskStraggler, Node: zed, Name: "zed"},
		}},
		{name: "tells", facts: func(f *handover.Facts) {
			f.Check.Mail = handover.MailReach{State: handover.MailFailed, Host: "smtp.example.com", Port: 587}
			f.Check.Certificate = handover.CertificateFilesFailed
			f.Certificate = handover.CertificateSource{OwnFiles: true, Cert: "/etc/ssl/home.pem", Key: "/etc/ssl/home.key"}
			f.AllOnTarget, f.Rollback = true, "2.3.0"
			f.Check.Offsets = handover.OffsetsOf(time.UTC, winter)
		}, tells: func(t *handover.Tells) {
			t.Mail = &handover.MailReach{State: handover.MailFailed, Host: "smtp.example.com", Port: 587}
			t.CertificateFiles, t.OnlyOnTarget, t.Rollback, t.TimeZone = "/etc/ssl/home.pem", true, "2.3.0", true
		}},
		{name: "a set zone asks nothing", facts: func(f *handover.Facts) {
			f.ZoneSet, f.Check.Offsets = true, handover.OffsetsOf(time.UTC, winter)
		}},
		{name: "a reached mail server and good files tell nothing", facts: func(f *handover.Facts) {
			f.Check.Mail = handover.MailReach{State: handover.MailReached}
			f.Check.Certificate = handover.CertificateFilesOK
			f.Certificate = handover.CertificateSource{OwnFiles: true, Cert: "/etc/ssl/home.pem"}
		}},
		{name: "different networks", facts: func(f *handover.Facts) { f.Target.Address = addresses(t, "10.0.0.5:7443") }, pages: true},
	}
	for _, r := range rows {
		f := base()
		r.facts(&f)
		got := handover.Verdict(f)
		want := handover.CaseReady
		switch {
		case r.refusal != nil:
			want = handover.CaseRefused
		case len(r.asks) > 0:
			want = handover.CaseAsks
		}
		tells := handover.Tells{Offline: []string{"late"}}
		if r.tells != nil {
			r.tells(&tells)
		}
		if got.Case != want || !reflect.DeepEqual(got.Refusal, r.refusal) || !reflect.DeepEqual(got.Asks, r.asks) || !reflect.DeepEqual(got.Tells, tells) {
			t.Errorf("%s: Verdict = case %d, refusal %+v, asks %+v, tells %+v; want case %d, refusal %+v, asks %+v, tells %+v",
				r.name, got.Case, got.Refusal, got.Asks, got.Tells, want, r.refusal, r.asks, tells)
		}
		if got.Details.PagesThroughTarget != r.pages || got.Details.AllConnect != (len(f.CantConnect) == 0) {
			t.Errorf("%s: Details = %+v; want pages through the target %v", r.name, got.Details, r.pages)
		}
		if got.Estimate != 64*time.Second || got.Bytes != gib || got.Self != "home" || got.Target != f.Target.Name {
			t.Errorf("%s: Verdict = estimate %s, bytes %d, %s to %s", r.name, got.Estimate, got.Bytes, got.Self, got.Target)
		}
	}
}

// TestZonesDiffer holds the time zone tell: the offsets differ now, or at
// either machine's next two transitions.
func TestZonesDiffer(t *testing.T) {
	zone := func(name string) *time.Location {
		loc, err := time.LoadLocation(name)
		if err != nil {
			t.Fatal(err)
		}
		return loc
	}
	winter := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	rows := []struct {
		a, b   *time.Location
		differ bool
	}{
		{time.UTC, time.UTC, false},
		{zone("Europe/London"), zone("Europe/Lisbon"), false},
		{zone("Europe/London"), time.UTC, true},
		{time.UTC, zone("Europe/London"), true},
		{zone("Europe/London"), zone("America/New_York"), true},
		{zone("Asia/Tokyo"), time.FixedZone("", 9*3600), false},
	}
	for _, r := range rows {
		if got := handover.ZonesDiffer(handover.OffsetsOf(r.a, winter), handover.OffsetsOf(r.b, winter)); got != r.differ {
			t.Errorf("ZonesDiffer(%s, %s) = %v; want %v", r.a, r.b, got, r.differ)
		}
	}
}

// TestProgress holds the progress view's figures: the percent holds at 99
// until nas answers Staged, and the time left is the bytes left at the
// rate.
func TestProgress(t *testing.T) {
	percents := []struct {
		sent, total int64
		stage       lifecycle.SendStage
		want        int
	}{
		{0, 0, "freezing", 0},
		{0, 1000, "shipping", 0},
		{500, 1000, "shipping", 50},
		{999, 1000, "shipping", 99},
		{1000, 1000, "shipping", 99},
		{1000, 1000, "committed", 100},
		{1000, 1000, "stepping-down", 100},
	}
	for _, r := range percents {
		if got := handover.Percent(r.sent, r.total, r.stage); got != r.want {
			t.Errorf("Percent(%d, %d, %s) = %d; want %d", r.sent, r.total, r.stage, got, r.want)
		}
	}
	lefts := []struct {
		sent, total int64
		rate        float64
		want        time.Duration
	}{
		{0, 1000, 100, 10 * time.Second},
		{750, 1000, 100, 2500 * time.Millisecond},
		{1000, 1000, 100, 0},
		{0, 1000, 0, 0},
	}
	for _, r := range lefts {
		if got := handover.Left(r.sent, r.total, r.rate); got != r.want {
			t.Errorf("Left(%d, %d, %g) = %s; want %s", r.sent, r.total, r.rate, got, r.want)
		}
	}
}

// TestRedirectSet holds the notice's entries: every Node but home, nas and
// the dropped stragglers, in id order, with its dial addresses. An offline
// Worker stays.
func TestRedirectSet(t *testing.T) {
	home, nas, seedbox, edge, late, island := nodeID(t, 1), nodeID(t, 2), nodeID(t, 3), nodeID(t, 4), nodeID(t, 5), nodeID(t, 6)
	key := func(b byte) link.Key { return link.Key{b} }
	members := []handover.Member{
		{ID: island, Name: "island", Key: key(6), Standing: handover.StandingLive},
		{ID: late, Name: "late", Key: key(5), Standing: handover.StandingOffline},
		{ID: edge, Name: "edge", Key: key(4), Standing: handover.StandingLive, Dial: addresses(t, "203.0.113.4:7443")},
		{ID: seedbox, Name: "seedbox", Key: key(3), Standing: handover.StandingLive},
		{ID: nas, Name: "nas", Key: key(2), Standing: handover.StandingLive},
		{ID: home, Name: "home", Key: key(1), Standing: handover.StandingLive},
	}
	entry := func(id role.NodeID, k byte, dial ...string) lifecycle.Entry {
		kk := key(k)
		return lifecycle.Entry{NodeID: id.String(), Key: kk[:], Dial: dial}
	}
	got := handover.RedirectSet(members, home, nas, []role.NodeID{island})
	want := []lifecycle.Entry{entry(seedbox, 3), entry(edge, 4, "203.0.113.4:7443"), entry(late, 5)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RedirectSet = %+v; want %+v", got, want)
	}
}
