package handover

import (
	"time"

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
func Verdict(_ Facts) Preview { return Preview{} }

// OffsetsOf walks loc's zone bounds from now.
func OffsetsOf(_ *time.Location, _ time.Time) Offsets { return Offsets{} }

func ZonesDiffer(_, _ Offsets) bool { return false }
