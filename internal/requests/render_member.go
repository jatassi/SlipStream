package requests

import (
	"net/url"

	"github.com/jatassi/slipstream/internal/history/entry"
)

func memberApproved(f Facts, c entry.Context) entry.Message {
	m := f.memberMessage(adminWords(f.By)+" approved "+f.whose(c)+" Request for "+f.Label, entry.Good)
	if len(f.Removed) > 0 {
		m.Lines = append(m.Lines, adminWords(f.By)+" left out "+memberPicksWords(f.Nouns, f.Removed)+".")
	}
	if f.Reason != "" {
		m.Lines = append(m.Lines, `"`+f.Reason+`"`)
	}
	m.Link = f.requestLink(c)
	return m
}

func memberDenied(f Facts, c entry.Context) entry.Message {
	m := f.memberMessage(adminWords(f.By)+" denied "+f.whose(c)+" Request for "+f.Label, entry.Info)
	if f.Reason != "" {
		m.Lines = append(m.Lines, f.Reason)
	}
	m.Link = f.requestLink(c)
	return m
}

func memberReady(f Facts, c entry.Context) entry.Message {
	m := f.memberMessage(f.Label+" is ready to watch", entry.Good)
	if f.After {
		if f.isRequester(c) {
			m.Lines = append(m.Lines, "That's everything you requested.")
		} else {
			m.Lines = append(m.Lines, "That's everything "+requesterOf(f)+" requested.")
		}
	}
	m.Link = f.workLink()
	m.OpenIn = c.Reader.OpenIn
	return m
}

func memberLevelReady(f Facts, c entry.Context) entry.Message {
	m := f.memberMessage(f.levelsReady(), entry.Good)
	m.Link = f.workLink()
	m.OpenIn = c.Reader.OpenIn
	return m
}

func memberDeleted(f Facts, c entry.Context) entry.Message {
	m := f.memberMessage(adminWords(f.By)+" removed "+f.whose(c)+" Request for "+f.Label, entry.Info)
	switch {
	case f.Closed:
	case f.isRequester(c):
		m.Lines = append(m.Lines, "You can request it again.")
	default:
		m.Lines = append(m.Lines, "You can request it yourself.")
	}
	m.Link = f.workLink()
	return m
}

func memberPassedOn(f Facts, _ entry.Context) entry.Message {
	m := f.memberMessage("The Request for "+f.Label+" is now yours", entry.Info)
	if f.Requester == nil {
		m.Lines = append(m.Lines, "The Account that requested it was deleted.")
	} else {
		m.Lines = append(m.Lines, *f.Requester+" canceled it.")
	}
	m.Link = entry.Link{Path: f.requestPath(), Label: "See your Request"}
	return m
}

func memberDelayed(f Facts, c entry.Context) entry.Message {
	m := f.memberMessage(f.Label+" is taking longer than usual", entry.Warn)
	m.Lines = append(m.Lines, "SlipStream keeps searching.")
	m.Link = f.requestLink(c)
	return m
}

// levelsReady is "Seasons 1 and 2 of {title} are ready to watch".
func (f Facts) levelsReady() string {
	verb := " are ready to watch"
	if len(f.Levels) == 1 {
		verb = " is ready to watch"
	}
	return levelsWords(f.Nouns, f.Levels) + " of " + f.Label + verb
}

// memberMessage is the title and tone with the Work's webhook object.
func (f Facts) memberMessage(title string, tone entry.Tone) entry.Message {
	m := entry.Message{Title: title, Tone: tone}
	if f.Work != nil {
		m.Body = entry.Body{Work: &entry.BodyWork{ID: f.Work.String(), Title: f.Label, ContentType: string(f.Type)}}
	}
	return m
}

func (f Facts) isRequester(c entry.Context) bool {
	return f.RequesterID != nil && *f.RequesterID == c.Reader.Account
}

// whose is "your", or "Sam's" for a reader following the Request.
func (f Facts) whose(c entry.Context) string {
	if f.isRequester(c) {
		return "your"
	}
	return requesterOf(f) + "'s"
}

func (f Facts) requestPath() string {
	return "/portal/requests/" + f.Request.String()
}

func (f Facts) requestLink(c entry.Context) entry.Link {
	if f.isRequester(c) {
		return entry.Link{Path: f.requestPath(), Label: "See your Request"}
	}
	return entry.Link{Path: f.requestPath(), Label: "See the Request"}
}

func (f Facts) workLink() entry.Link {
	return entry.Link{
		Path:  "/portal/works/" + url.PathEscape(string(f.Type)) + "/" + url.PathEscape(string(f.WorkKey)),
		Label: "See " + f.Label,
	}
}
