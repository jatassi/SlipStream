package intake

// Reason is why a row stays behind, or a note on a row that comes over.
// Code names the case and Args the words it needs, so the API words it.
type Reason struct {
	Code Code              `json:"code"`
	Args map[string]string `json:"args,omitempty"`
}

type Code string

const (
	NoRecord     Code = "no_record"
	NoKey        Code = "no_key"
	TypeOff      Code = "type_off"
	NoRoot       Code = "no_root"
	Slots        Code = "slots"
	Anime        Code = "anime"
	Provider     Code = "provider"
	Client       Code = "client"
	ClientOff    Code = "client_off"
	Field        Code = "field"
	WorkStays    Code = "work_stays"
	NoPicks      Code = "no_picks"
	NoSetting    Code = "no_setting"
	FirstRun     Code = "first_setup"
	Range        Code = "range"
	Capped       Code = "limit_capped"
	Indexers     Code = "indexers"
	Plex         Code = "plex"
	Left         Code = "left"
	Failed       Code = "write_failed"
	BuiltInEmail Code = "builtin_email"
)

// Because is a Reason of c whose Args pair each name with its value.
func Because(c Code, args ...string) *Reason {
	r := &Reason{Code: c}
	for i := 0; i+1 < len(args); i += 2 {
		if r.Args == nil {
			r.Args = map[string]string{}
		}
		r.Args[args[i]] = args[i+1]
	}
	return r
}
