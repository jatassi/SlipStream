package handover

import (
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/role"
)

type Facts struct {
	Self, Target Member
	Check        TargetCheck
	// Record is home's lifecycle op name.
	Record       string
	Reconciling  ReconcileState
	LibraryBytes int64
	Rate         Rate
	// Workers is every other paired Worker.
	Workers []Member
	// CantConnect is the live Workers failing Reach both ways.
	CantConnect []role.NodeID
	Stragglers  []Straggler
	AllOnTarget bool
	// Rollback is the version, "" when not offered.
	Rollback     string
	ZoneSet      bool
	SelfOffsets  Offsets
	MediaServers []string
	ViaPairs     []PairFact
	RelayUI      bool
	Certificate  CertificateSource
}

type TargetCheck struct {
	Free        int64
	Record      string
	Version     string
	Offsets     Offsets
	Mail        MailReach
	Certificate CertificateCheck
}

type MailState uint8

const (
	MailNone MailState = iota
	MailReached
	MailFailed
)

// MailReach is whether the target reached the mail server; Host and Port
// are set when it failed.
type MailReach struct {
	State MailState
	Host  string
	Port  uint16
}

type CertificateCheck uint8

const (
	CertificateNotFiles CertificateCheck = iota
	CertificateFilesOK
	CertificateFilesFailed
)

type RateSource uint8

const (
	RatePair RateSource = iota + 1
	RateProbe
)

type Rate struct {
	BytesPerSecond float64
	From           RateSource
}

type Offsets struct {
	// Now is seconds east of UTC.
	Now  int
	Next [2]Transition
}

type Transition struct {
	At     time.Time
	Offset int
}

type RefusalReason string

const (
	RefuseNotWorker   RefusalReason = "not_a_worker"
	RefuseOffline     RefusalReason = "offline"
	RefuseVersion     RefusalReason = "version"
	RefuseRestoring   RefusalReason = "restoring"
	RefuseUpdating    RefusalReason = "updating"
	RefuseWiping      RefusalReason = "wiping"
	RefuseChanging    RefusalReason = "changing"
	RefuseReconciling RefusalReason = "reconciling"
	RefuseSuperseded  RefusalReason = "superseded"
	RefuseSpace       RefusalReason = "space"
	// RefuseUnanswered is Start only: an ask not continued without, or
	// the zone unanswered.
	RefuseUnanswered RefusalReason = "unanswered"
)

type Refusal struct {
	Reason                     RefusalReason
	Need, Free                 int64
	TargetVersion, SelfVersion string
	// Busy is the target's lifecycle op name.
	Busy string
}

type Case uint8

const (
	CaseRefused Case = iota + 1
	CaseAsks
	CaseReady
)

type Preview struct {
	Case    Case
	Refusal *Refusal
	// Asks is CantConnect by name, then Straggler by name.
	Asks    []Ask
	Tells   Tells
	Details Details
	// Estimate is LibraryBytes / Rate.
	Estimate time.Duration
	Bytes    int64
	// Self and Target are the two Nodes' names.
	Self, Target string
}

type AskKind uint8

const (
	AskCantConnect AskKind = iota + 1
	AskStraggler
)

type Ask struct {
	Kind AskKind
	Node role.NodeID
	Name string
}

type Tells struct {
	// Offline names the Workers that are offline.
	Offline      []string
	Mail         *MailReach
	OnlyOnTarget bool
	// Rollback is the version, "" when not offered.
	Rollback string
	// TimeZone is an ask: unset, and the offsets differ now or at either
	// machine's next two transitions.
	TimeZone bool
	// CertificateFiles is the own-files path the target can't open, ""
	// when fine or not own files.
	CertificateFiles string
}

type Details struct {
	TargetVersion                string
	TargetFree, Need             int64
	AllConnect                   bool
	MediaServers                 []string
	ViaPairs                     []PairFact
	HomeFolderBecomesDestination bool
	PostersAgain                 bool
	// PagesThroughTarget is home and the target advertising no shared
	// network.
	PagesThroughTarget bool
	RelayHTTPSPauses   bool
}

// Verdict is Refused, else Asks, else Ready. Tells and Details ride every
// case.
func Verdict(f Facts) Preview {
	p := Preview{
		Tells:   tellsOf(f),
		Details: detailsOf(f),
		Bytes:   f.LibraryBytes,
		Self:    f.Self.Name,
		Target:  f.Target.Name,
	}
	if f.Rate.BytesPerSecond > 0 {
		p.Estimate = time.Duration(float64(f.LibraryBytes) / f.Rate.BytesPerSecond * float64(time.Second))
	}
	if r := refusalOf(f); r != nil {
		p.Case, p.Refusal = CaseRefused, r
		return p
	}
	if p.Asks = asksOf(f); len(p.Asks) > 0 {
		p.Case = CaseAsks
		return p
	}
	p.Case = CaseReady
	return p
}

// busy names the refusal for each lifecycle op a record on either machine
// holds.
var busy = map[string]RefusalReason{
	"restore":  RefuseRestoring,
	"update":   RefuseUpdating,
	"wipe":     RefuseWiping,
	"handover": RefuseChanging,
}

func refusalOf(f Facts) *Refusal {
	need := 2 * f.LibraryBytes
	switch {
	case f.Target.ID == f.Self.ID:
		return &Refusal{Reason: RefuseNotWorker}
	case f.Target.Standing == StandingOffline:
		return &Refusal{Reason: RefuseOffline}
	case f.Target.Standing == StandingMismatched || f.Target.Version != f.Self.Version:
		return &Refusal{Reason: RefuseVersion, TargetVersion: f.Target.Version, SelfVersion: f.Self.Version}
	case f.Record != "":
		return &Refusal{Reason: busy[f.Record], Busy: f.Record}
	case f.Check.Record != "":
		return &Refusal{Reason: busy[f.Check.Record], Busy: f.Check.Record}
	case f.Reconciling == Reconciling:
		return &Refusal{Reason: RefuseReconciling}
	case f.Reconciling == Superseded:
		return &Refusal{Reason: RefuseSuperseded}
	case f.Check.Free < need:
		return &Refusal{Reason: RefuseSpace, Need: need, Free: f.Check.Free}
	}
	return nil
}

func asksOf(f Facts) []Ask {
	var cant, stragglers []Ask
	for _, w := range f.Workers {
		if slices.Contains(f.CantConnect, w.ID) {
			cant = append(cant, Ask{Kind: AskCantConnect, Node: w.ID, Name: w.Name})
		}
	}
	for _, s := range f.Stragglers {
		stragglers = append(stragglers, Ask{Kind: AskStraggler, Node: s.ID, Name: s.Name})
	}
	byName := func(a, b Ask) int { return strings.Compare(a.Name, b.Name) }
	slices.SortFunc(cant, byName)
	slices.SortFunc(stragglers, byName)
	return append(cant, stragglers...)
}

func tellsOf(f Facts) Tells {
	t := Tells{
		OnlyOnTarget: f.AllOnTarget,
		Rollback:     f.Rollback,
		TimeZone:     !f.ZoneSet && ZonesDiffer(f.SelfOffsets, f.Check.Offsets),
	}
	for _, w := range f.Workers {
		if w.Standing == StandingOffline {
			t.Offline = append(t.Offline, w.Name)
		}
	}
	slices.Sort(t.Offline)
	if f.Check.Mail.State == MailFailed {
		t.Mail = &f.Check.Mail
	}
	if f.Check.Certificate == CertificateFilesFailed {
		t.CertificateFiles = f.Certificate.Cert
	}
	return t
}

func detailsOf(f Facts) Details {
	return Details{
		TargetVersion:                f.Target.Version,
		TargetFree:                   f.Check.Free,
		Need:                         2 * f.LibraryBytes,
		AllConnect:                   len(f.CantConnect) == 0,
		MediaServers:                 f.MediaServers,
		ViaPairs:                     f.ViaPairs,
		HomeFolderBecomesDestination: true,
		PostersAgain:                 true,
		PagesThroughTarget:           !shareNetwork(f.Self.Address, f.Target.Address),
		RelayHTTPSPauses:             f.RelayUI,
	}
}

// shareNetwork is whether two advertised address records hold an IPv4
// address in the same /24 or an IPv6 address in the same /64.
func shareNetwork(a, b link.Addresses) bool {
	prefix := func(ap netip.AddrPort) netip.Prefix {
		bits := 64
		if ap.Addr().Is4() {
			bits = 24
		}
		p, _ := ap.Addr().Prefix(bits)
		return p
	}
	for _, x := range a.All() {
		for _, y := range b.All() {
			if prefix(x) == prefix(y) {
				return true
			}
		}
	}
	return false
}

// OffsetsOf is loc's offset at now and at its next two transitions, by
// its zone bounds; a zone with fewer transitions leaves the rest zero.
func OffsetsOf(loc *time.Location, now time.Time) Offsets {
	t := now.In(loc)
	_, off := t.Zone()
	o := Offsets{Now: off}
	for i := range o.Next {
		_, end := t.ZoneBounds()
		if end.IsZero() {
			break
		}
		t = end
		_, off = t.Zone()
		o.Next[i] = Transition{At: end, Offset: off}
	}
	return o
}

// ZonesDiffer is whether two machines' offsets differ now or at either
// one's next two transitions.
func ZonesDiffer(a, b Offsets) bool {
	if a.Now != b.Now {
		return true
	}
	for _, tr := range append(a.Next[:], b.Next[:]...) {
		if !tr.At.IsZero() && a.at(tr.At) != b.at(tr.At) {
			return true
		}
	}
	return false
}

func (o Offsets) at(t time.Time) int {
	off := o.Now
	for _, tr := range o.Next {
		if !tr.At.IsZero() && !t.Before(tr.At) {
			off = tr.Offset
		}
	}
	return off
}
