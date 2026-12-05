package setting

// About is what every kind of field carries. A database setting is never
// locked, applies live and its running value is its value. A config.yaml
// setting reports the layer that set it, the variable that locks it, and
// whether the saved value waits for a restart.
type About struct {
	Key            string `json:"key"`
	Label          string `json:"label"`
	DefaultFrom    string `json:"defaultFrom,omitempty" doc:"Where the default comes from, when it is another setting's value"`
	Source         string `json:"source" enum:"database,default,config.yaml,.env,env"`
	Applies        string `json:"applies" enum:"live,restart"`
	IsDefault      bool   `json:"isDefault" doc:"The setting has no override; Reset to default leaves it unchanged"`
	LockedBy       string `json:"lockedBy,omitempty" doc:"The environment variable that sets the value; the control is read-only"`
	PendingRestart bool   `json:"pendingRestart" doc:"The saved value differs from the running one until the Node restarts"`
}

func about(key, label string, isDefault bool) About {
	return About{Key: key, Label: label, Source: "database", Applies: "live", IsDefault: isDefault}
}

// Field is any kind's wire form. Only this package declares kinds.
type Field interface {
	about() About
}

func (a About) about() About { return a }

// Kinds is every kind of Field, once each.
var Kinds = []Field{DurationField{}, CountField{}, ChoiceField{}, WindowField{}, ListenField{}, SwitchField{}, RateField{}, AddressField{}, FolderField{}, FileField{}, SpaceField{}, TemplateField{}, ListField{}, SizeField{}, IPField{}, LimitField{}, ZoneField{}}

// DurationField is a Duration on the wire, in seconds.
type DurationField struct {
	About
	Kind        string `json:"kind" enum:"duration"`
	Value       int64  `json:"value" doc:"Seconds"`
	Running     int64  `json:"running" doc:"Seconds"`
	Default     int64  `json:"default" doc:"Seconds"`
	Min         int64  `json:"min" doc:"Seconds"`
	Max         int64  `json:"max" doc:"Seconds"`
	Step        int64  `json:"step" doc:"Seconds: a second, minute, hour or day"`
	Floor       string `json:"floor,omitempty" doc:"Why the minimum protects someone outside the install"`
	Description string `json:"description,omitempty" doc:"What a longer or shorter time costs, in whole sentences"`
}

type CountField struct {
	About
	Kind    string `json:"kind" enum:"count"`
	Value   int64  `json:"value"`
	Running int64  `json:"running"`
	Default int64  `json:"default"`
	Min     int64  `json:"min"`
	Max     int64  `json:"max"`
	Unit    Noun   `json:"unit"`
	Zero    string `json:"zero,omitempty" doc:"The words for 0, such as No limit"`
	Floor   string `json:"floor,omitempty" doc:"Why the minimum protects someone outside the install"`
}

// LimitField is a Limit on the wire.
type LimitField struct {
	About
	Kind    string     `json:"kind" enum:"limit"`
	Value   LimitValue `json:"value"`
	Running LimitValue `json:"running"`
	Default LimitValue `json:"default"`
	Min     int64      `json:"min"`
	Max     int64      `json:"max"`
	Unit    Noun       `json:"unit"`
	Zero    string     `json:"zero" doc:"The words for 0, such as Approve each one myself"`
}

type ChoiceField struct {
	About
	Kind    string         `json:"kind" enum:"choice"`
	Value   string         `json:"value"`
	Running string         `json:"running"`
	Default string         `json:"default"`
	Options []ChoiceOption `json:"options" nullable:"false"`
}

type ChoiceOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// WindowField is a Window in the time zone Zone names.
type WindowField struct {
	About
	Kind    string `json:"kind" enum:"window"`
	Value   Times  `json:"value"`
	Running Times  `json:"running"`
	Default Times  `json:"default"`
	Zone    string `json:"zone" doc:"The time zone's name, such as Europe/London"`
}

type Times struct {
	Start string `json:"start" doc:"HH:MM"`
	End   string `json:"end" doc:"HH:MM, before start when the window crosses midnight"`
}

// ListenField is a Listen on the wire.
type ListenField struct {
	About
	Kind    string   `json:"kind" enum:"listen"`
	Value   ListenAt `json:"value"`
	Running ListenAt `json:"running"`
	Default ListenAt `json:"default"`
}

type ListenAt struct {
	Host    string `json:"host" enum:"all,local,other" doc:"all is every network, local is this machine only, other is an address set in config.yaml or the environment"`
	Port    int64  `json:"port"`
	Address string `json:"address" doc:"The address and port, such as [::]:8484"`
}

// SwitchField is a Switch on the wire.
type SwitchField struct {
	About
	Kind        string `json:"kind" enum:"switch"`
	Value       bool   `json:"value"`
	Running     bool   `json:"running"`
	Default     bool   `json:"default"`
	Description string `json:"description,omitempty" doc:"What turning it on or off does, in whole sentences"`
}

// RateField is a Rate on the wire, in bytes a second.
type RateField struct {
	About
	Kind    string `json:"kind" enum:"rate"`
	Value   int64  `json:"value" doc:"Bytes a second"`
	Running int64  `json:"running" doc:"Bytes a second"`
	Default int64  `json:"default" doc:"Bytes a second"`
	Max     int64  `json:"max" doc:"Bytes a second"`
	Zero    string `json:"zero,omitempty" doc:"The words for 0, such as No limit"`
}

// AddressField is an Address on the wire, as text such as 0.0.0.0:6881.
type AddressField struct {
	About
	Kind    string `json:"kind" enum:"address"`
	Value   string `json:"value"`
	Running string `json:"running"`
	Default string `json:"default"`
}

// FolderField is a Folder on the wire: a path in its Node's own style.
type FolderField struct {
	About
	Kind    string `json:"kind" enum:"folder"`
	Value   string `json:"value"`
	Running string `json:"running"`
	Default string `json:"default"`
	NodeID  string `json:"nodeId" format:"uuid" doc:"The Node the path is on, which browses and judges it"`
	Purpose string `json:"purpose" enum:"downloads,backups,converting" doc:"The rules the Node judges the folder by, as checkFolder names them"`
}

// FileField is a File on the wire: a path in its Node's own style.
type FileField struct {
	About
	Kind        string `json:"kind" enum:"file"`
	Value       string `json:"value"`
	Running     string `json:"running"`
	Default     string `json:"default" doc:"Empty runs the program SlipStream bundles"`
	NodeID      string `json:"nodeId" format:"uuid" doc:"The Node the path is on, which checks that the program is there and runs"`
	Unsupported bool   `json:"unsupported" doc:"SlipStream's support doesn't cover a program set here"`
}

// SpaceField is a Space on the wire.
type SpaceField struct {
	About
	Kind     string `json:"kind" enum:"space"`
	Value    Amount `json:"value"`
	Running  Amount `json:"running"`
	Default  Amount `json:"default"`
	MaxBytes int64  `json:"maxBytes" doc:"The largest amount in bytes: 1 PB"`
}

// ZoneField is a time zone's name on the wire. "" is the Controller's own
// clock.
type ZoneField struct {
	About
	Kind    string `json:"kind" enum:"zone"`
	Value   string `json:"value" doc:"The time zone's name, such as Europe/London; empty uses the Controller's clock"`
	Running string `json:"running"`
	Default string `json:"default"`
	Clock   string `json:"clock" doc:"The abbreviation of the Controller's clock's time zone, such as UTC"`
}
