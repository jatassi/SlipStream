package requests

import (
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/works"
)

// Facts is what every Requests entry tells, kept whole so it reads the
// same after the Request's rows are gone.
type Facts struct {
	Request ID            `json:"request"`
	Type    works.TypeID  `json:"type"`
	Work    *works.WorkID `json:"work,omitempty"`
	Label   string        `json:"label"`
	// Picks carry their labels at record time.
	Picks []Pick `json:"picks"`
	// Requester is the display name, nil for a Former Member.
	Requester *string `json:"requester"`
	Removed   []Pick  `json:"removed,omitempty"`
	// Reason is a deny reason, or the note on what approval left out.
	Reason   string      `json:"reason,omitempty"`
	Approval Approval    `json:"approval,omitempty"`
	By       entry.Actor `json:"by"`
	// To is who a pass-on gave the Request to.
	To *string `json:"to,omitempty"`
	// RequesterID picks "your" or "{Name}'s". A pass-on records the one
	// leaving.
	RequesterID *identity.AccountID `json:"requesterId,omitempty"`
	// WorkKey is the Request's catalog key, for its portal Work page.
	WorkKey works.Key   `json:"workKey,omitempty"`
	Nouns   entry.Nouns `json:"nouns"`
	// Levels are the levels a level-ready notice names.
	Levels []Pick `json:"levels,omitempty"`
	// After: the whole Request is ready after an earlier notice named
	// some of its levels.
	After bool `json:"after,omitempty"`
	// Closed: Requests were off when an Admin removed it.
	Closed bool `json:"closed,omitempty"`
	// Quiet: History lists it and nobody hears it.
	Quiet bool `json:"quiet,omitempty"`
}

func (f Facts) About() entry.About {
	a := entry.About{Type: f.Type, Quiet: f.Quiet}
	if f.Work != nil {
		a.Works = []works.WorkID{*f.Work}
	}
	return a
}

var (
	newRequest      = entry.Row[Facts]{Spec: entry.Spec{Kind: "request_made", Label: "New Request", Group: entry.Requests, OnByDefault: true, BellByDefault: true}, Render: renderMade}
	autoApproved    = entry.Row[Facts]{Spec: entry.Spec{Kind: "request_auto_approved", Label: "Request auto-approved", Group: entry.Requests}, Render: renderAutoApproved}
	requestApproved = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_approved", Label: "Request approved", Group: entry.Requests}, Render: renderApproved,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{Label: "Approved", On: true}, Render: memberApproved},
	}
	requestDenied = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_denied", Label: "Request denied", Group: entry.Requests}, Render: renderDenied,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{Label: "Denied", On: true}, Render: memberDenied},
	}
	readyToWatch = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_ready", Label: "Request ready to watch", Group: entry.Requests}, Render: renderReady,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{Label: "Ready to watch", On: true}, Render: memberReady},
	}
	levelReady = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_level_ready", Label: "Request partly ready to watch", Group: entry.Requests}, Render: renderLevelReady,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{Shares: "request_ready"}, Render: memberLevelReady},
	}
	requestDeleted = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_deleted", Label: "Request deleted", Group: entry.Requests}, Render: renderDeleted,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{Label: "Removed by an Admin", On: true}, Render: memberDeleted},
	}
	passedOn = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_passed_on", Label: "Request passed on", Group: entry.Requests}, Render: renderPassedOn,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{Label: "Passed to you", On: true}, Render: memberPassedOn},
	}
	requestDelayed = entry.Row[Facts]{
		Spec: entry.Spec{Kind: "request_delayed", Label: "Request Delayed", Group: entry.Requests, OnByDefault: true, BellByDefault: true}, Render: renderDelayed,
		Member: &entry.Member[Facts]{Hearing: entry.Hearing{BellOnly: true}, Render: memberDelayed},
	}
)

// Entries is the kinds requests records, in the order Your Account lists
// their switches.
func Entries() []entry.Entry {
	return []entry.Entry{newRequest, autoApproved, requestApproved, requestDenied, readyToWatch, levelReady, requestDeleted, passedOn, requestDelayed}
}

func renderMade(f Facts, _ entry.Context) entry.Message {
	m := f.message(requesterOf(f)+" requested "+f.Label, entry.Info)
	m.Link = entry.Link{Path: "/requests/pending"}
	return m
}

func renderAutoApproved(f Facts, _ entry.Context) entry.Message {
	m := f.message("Approved "+requestOf(f)+" automatically", entry.Good)
	if f.Approval == ByLibrary {
		m.Lines = append(m.Lines, "Everything it requests was already monitored.")
		return m
	}
	m.Lines = append(m.Lines, "It was within "+requesterOf(f)+"'s Request limit for the week.")
	return m
}

func renderApproved(f Facts, _ entry.Context) entry.Message {
	if f.Approval == ByOwn {
		m := f.message("Approved "+requesterOf(f)+"'s own Request for "+f.Label, entry.Good)
		m.Lines = append(m.Lines, "An Admin's own Request is approved when it's made.")
		return m
	}
	m := f.message("Approved "+requestOf(f), entry.Good)
	if len(f.Removed) > 0 {
		m.Lines = append(m.Lines, "Left out "+picksWords(f.Removed)+".")
	}
	if f.Reason != "" {
		m.Lines = append(m.Lines, f.Reason)
	}
	m.Lines = append(m.Lines, f.By.Subject()+" approved it.")
	return m
}

func renderDenied(f Facts, _ entry.Context) entry.Message {
	m := f.message("Denied "+requestOf(f), entry.Info)
	m.Lines = append(m.Lines, f.Reason, f.By.Subject()+" denied it.")
	return m
}

func renderDeleted(f Facts, _ entry.Context) entry.Message {
	m := f.message("Deleted "+requestOf(f), entry.Info)
	if f.Requester == nil && f.By == bySlipStream {
		m.Lines = append(m.Lines, accountDeleted)
		return m
	}
	m.Lines = append(m.Lines, f.By.Subject()+" deleted it.")
	return m
}

func renderPassedOn(f Facts, _ entry.Context) entry.Message {
	m := f.message("Gave "+requestOf(f)+" to "+*f.To, entry.Info)
	if f.Requester == nil {
		m.Lines = append(m.Lines, accountDeleted)
		return m
	}
	m.Lines = append(m.Lines, f.By.Subject()+" canceled it.")
	return m
}

const accountDeleted = "The Account that made it was deleted."

func renderReady(f Facts, _ entry.Context) entry.Message {
	return f.message(f.Label+" is ready to watch for "+requesterOf(f), entry.Good)
}

func renderLevelReady(f Facts, _ entry.Context) entry.Message {
	return f.message(f.levelsReady()+" for "+requesterOf(f), entry.Good)
}

func renderDelayed(f Facts, _ entry.Context) entry.Message {
	m := f.message(requestOf(f)+" is Delayed", entry.Warn)
	m.Lines = append(m.Lines, "It's taking longer than usual. The Requests page shows why.")
	m.Link = entry.Link{Path: "/requests/in-progress"}
	return m
}

// message is the title and tone with what every entry shares: the picks
// line, the Work's link and its webhook object.
func (f Facts) message(title string, tone entry.Tone) entry.Message {
	m := entry.Message{Title: title, Tone: tone}
	if len(f.Picks) > 0 {
		m.Lines = []string{"Requested " + picksWords(f.Picks) + "."}
	}
	if f.Work != nil {
		m.Link = entry.WorkLink(*f.Work)
		m.Body = entry.Body{Work: &entry.BodyWork{ID: f.Work.String(), Title: f.Label, ContentType: string(f.Type)}}
	}
	return m
}

func requesterOf(f Facts) string {
	if f.Requester == nil {
		return "Former Member"
	}
	return *f.Requester
}

// requestOf is "Sam's Request for Arrival".
func requestOf(f Facts) string {
	return requesterOf(f) + "'s Request for " + f.Label
}

// picksWords lists ps by label, each Item pick with its level: "Season 1,
// Season 2 and Pilot in Season 3".
func picksWords(ps []Pick) string {
	words := make([]string, len(ps))
	for i, p := range ps {
		words[i] = p.Label
		if p.In != nil {
			words[i] += " in " + p.In.Label
		}
	}
	return listWords(words)
}
