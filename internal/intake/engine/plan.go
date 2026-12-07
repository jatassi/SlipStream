package engine

import (
	"github.com/jatassi/slipstream/internal/intake"
	"strings"

	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/works"
)

// Kind is what a row is. A Work's kind names its Content Type.
type Kind string

const (
	KindSetting    Kind = "setting"
	KindMail       Kind = "mail"
	KindClient     Kind = "client"
	KindConnection Kind = "connection"
	KindAccount    Kind = "account"
	KindRequest    Kind = "request"
	KindMember     Kind = "member"
	KindMine       Kind = "member-connection"
	KindEmail      Kind = "email"
	KindIndexer    Kind = "indexer"
)

const workKind = "work:"

// WorkKind is the kind of t's Works.
func WorkKind(t works.TypeID) Kind { return Kind(workKind + string(t)) }

// Type is the Content Type of a Work kind, false for another kind.
func (k Kind) Type() (works.TypeID, bool) {
	t, ok := strings.CutPrefix(string(k), workKind)
	return works.TypeID(t), ok
}

type RowKey struct {
	Kind     Kind
	SourceID string
}

func (k RowKey) String() string { return string(k.Kind) + ":" + k.SourceID }

type Outcome string

const (
	Bring Outcome = "bring"
	Stay  Outcome = "stay"
	// Have is what SlipStream already holds, which isn't staying behind.
	Have Outcome = "have"
)

// Row is one source row's outcome. Reason is why it stays, or a note on
// one that comes over changed.
type Row struct {
	RowKey
	Label   string
	Outcome Outcome
	Reason  *intake.Reason
	// Folder is a Work's folder under its mapped root as the root's disk
	// spells it, "" until found there.
	Folder string
}

// Facts are what Plan reads beyond the snapshot and the mappings.
type Facts struct {
	// Fetched is the stay reason a record read gave a Work or Request
	// row: no_record or no_picks. It holds whatever the mappings.
	Fetched map[RowKey]*intake.Reason
	On      map[works.TypeID]bool
	Roots   map[roots.ID]roots.Root
	// Held is each client row whose address SlipStream already has.
	Held map[string]bool
	// MailSet is whether SlipStream's mail server is set up.
	MailSet bool
	// Found is each Work row's folder found under its mapped root.
	Found map[RowKey]string
}

// fetchedCodes are the reasons Facts.Fetched holds, which a stored row
// keeps when the mappings change.
var fetchedCodes = map[intake.Code]bool{intake.NoRecord: true, intake.NoPicks: true}

var (
	clientTypes = map[string]bool{"qbittorrent": true, "transmission": true, "deluge": true, "rtorrent": true}
	adminSends  = map[string]bool{"discord": true, "telegram": true, "slack": true, "pushover": true, "gotify": true, "ntfy": true, "pushbullet": true, "apprise": true, "webhook": true, "email": true}
	memberSends = map[string]bool{"discord": true, "telegram": true, "slack": true, "pushover": true, "gotify": true, "ntfy": true, "pushbullet": true, "apprise": true, "webhook": true}
	// approved are the v1 statuses that become an approved Request.
	approved = map[string]bool{"approved": true, "searching": true, "downloading": true, "failed": true, "available": true}
)

// Plan is one row per row of s: brought in, already held, or staying
// behind with its reason, and only one of these.
func Plan(s Snapshot, f Facts, m Mappings) []Row {
	p := planner{s: s, f: f, m: m}
	p.settings()
	p.mail()
	p.clients()
	p.connections(nil)
	p.accounts()
	p.works()
	p.requests()
	p.members()
	p.connections(p.mine)
	p.emails()
	p.indexers()
	return p.rows
}

type planner struct {
	s    Snapshot
	f    Facts
	m    Mappings
	rows []Row
	// brought is each Work's key that comes over, by type.
	brought map[works.TypeID]map[works.Key]bool
}

func (p *planner) add(k RowKey, label string, o Outcome, r *intake.Reason) {
	p.rows = append(p.rows, Row{RowKey: k, Label: label, Outcome: o, Reason: r})
}

// choose is a row that comes over unless the Admin leaves it behind.
func (p *planner) choose(k RowKey, label string) { p.chooseWith(k, label, nil, nil) }

// chooseWith is choose for a row that stays for stays, or comes over
// with note.
func (p *planner) chooseWith(k RowKey, label string, stays, note *intake.Reason) {
	switch {
	case stays != nil:
		p.add(k, label, Stay, stays)
	case p.m.Leave[k.String()]:
		p.add(k, label, Stay, intake.Because(intake.Left))
	default:
		p.add(k, label, Bring, note)
	}
}

// settings is each setting's row, labeled with the value that comes over
// unless it stays behind for a reason of its own.
func (p *planner) settings() {
	for _, s := range p.s.Settings {
		label := s.Label
		if s.Stays == nil && s.Value != "" {
			label += ", " + s.Value
		}
		p.chooseWith(RowKey{KindSetting, s.SourceID}, label, s.Stays, s.Note)
	}
}

// mail is v1's first enabled Email connection as SlipStream's mail
// server, held when one is set up.
func (p *planner) mail() {
	for _, c := range p.s.Connections {
		if c.Owner != nil || c.Type != "email" || !c.Enabled {
			continue
		}
		k := RowKey{KindMail, c.SourceID}
		host, _ := c.Settings["server"].(string)
		label := "Mail server (" + host + ")"
		if p.f.MailSet {
			p.add(k, label, Have, nil)
		} else {
			p.choose(k, label)
		}
		return
	}
}

func (p *planner) clients() {
	for _, c := range p.s.Clients {
		k := RowKey{KindClient, c.SourceID}
		switch {
		case !clientTypes[c.Type]:
			p.add(k, c.Name, Stay, intake.Because(intake.Client, "client", c.Type))
		case !c.Enabled:
			p.add(k, c.Name, Stay, intake.Because(intake.ClientOff))
		case p.f.Held[c.SourceID]:
			p.add(k, c.Name, Have, nil)
		default:
			p.choose(k, c.Name)
		}
	}
}

// connections plans the Admins' connections when mine is nil, else each
// Member's through mine.
func (p *planner) connections(mine func(Connection)) {
	for _, c := range p.s.Connections {
		switch {
		case mine != nil && c.Owner != nil:
			mine(c)
		case mine == nil && c.Owner == nil:
			k := RowKey{KindConnection, c.SourceID}
			switch {
			case c.Type == "plex":
				p.add(k, c.Name, Stay, intake.Because(intake.Plex))
			case !adminSends[c.Type]:
				p.add(k, c.Name, Stay, intake.Because(intake.Provider, "provider", c.Type))
			default:
				p.choose(k, c.Name)
			}
		}
	}
}

func (p *planner) mine(c Connection) {
	k := RowKey{KindMine, c.SourceID}
	switch {
	case c.Type == "email":
		p.add(k, c.Name, Stay, intake.Because(intake.BuiltInEmail))
	case !memberSends[c.Type]:
		p.add(k, c.Name, Stay, intake.Because(intake.Provider, "provider", c.Type))
	default:
		p.choose(k, c.Name)
	}
}

func (p *planner) accounts() {
	for _, pe := range p.s.People {
		k := RowKey{KindAccount, personKey(pe.ID)}
		if p.m.People[pe.ID].You {
			p.add(k, pe.Username, Have, nil)
		} else {
			p.add(k, pe.Username, Bring, nil)
		}
	}
}

func (p *planner) works() {
	p.brought = map[works.TypeID]map[works.Key]bool{}
	for _, w := range p.s.Works {
		k := RowKey{WorkKind(w.Type), w.SourceID}
		stays := p.workStays(k, w)
		if stays != nil {
			p.add(k, w.Label, Stay, stays)
			continue
		}
		if p.brought[w.Type] == nil {
			p.brought[w.Type] = map[works.Key]bool{}
		}
		p.brought[w.Type][w.Key] = true
		p.rows = append(p.rows, Row{RowKey: k, Label: w.Label, Outcome: Bring, Reason: w.Note, Folder: p.f.Found[k]})
	}
}

func (p *planner) workStays(k RowKey, w TypedWork) *intake.Reason {
	switch {
	case w.Key == "":
		return intake.Because(intake.NoKey)
	case p.f.Fetched[k] != nil:
		return p.f.Fetched[k]
	case !p.f.On[w.Type]:
		return intake.Because(intake.TypeOff, "type", string(w.Type))
	}
	folder, _, _ := folderOf(w.Work, p.s.Folders)
	to := p.m.Folders[folder.ID]
	if to == nil {
		return intake.Because(intake.NoRoot, "path", folder.Path)
	}
	if _, ok := p.f.Roots[*to]; !ok {
		return intake.Because(intake.NoRoot, "path", folder.Path)
	}
	return nil
}

func (p *planner) requests() {
	for _, q := range p.s.Requests {
		k := RowKey{KindRequest, q.SourceID}
		switch {
		case q.Key == "":
			p.add(k, q.Label, Stay, intake.Because(intake.NoKey))
		case p.f.Fetched[k] != nil:
			p.add(k, q.Label, Stay, p.f.Fetched[k])
		case !p.f.On[q.Type]:
			p.add(k, q.Label, Stay, intake.Because(intake.TypeOff, "type", string(q.Type)))
		case approved[q.Status] && !p.brought[q.Type][q.Key]:
			p.add(k, q.Label, Stay, intake.Because(intake.WorkStays, "title", q.Label))
		default:
			p.add(k, q.Label, Bring, nil)
		}
	}
}

// members is each v1 Member's auto-approve and limits, noting a limit
// SlipStream lowers.
func (p *planner) members() {
	for _, pe := range p.s.People {
		if pe.Admin {
			continue
		}
		var note *intake.Reason
		for _, l := range p.s.Limits {
			if l.Person == pe.ID && l.Quota != nil && *l.Quota > intake.MaxLimit {
				note = intake.Because(intake.Capped, "person", pe.Username, "value", setting.Grouped(*l.Quota))
			}
		}
		p.add(RowKey{KindMember, personKey(pe.ID)}, pe.Username, Bring, note)
	}
}

// emails is a built-in Email for each Account brought in.
func (p *planner) emails() {
	for _, pe := range p.s.People {
		if !p.m.People[pe.ID].You {
			p.add(RowKey{KindEmail, personKey(pe.ID)}, pe.Username, Bring, nil)
		}
	}
}

func (p *planner) indexers() {
	for _, i := range p.s.Indexers {
		p.add(RowKey{KindIndexer, i.SourceID}, i.Label, Stay, intake.Because(intake.Indexers))
	}
}
