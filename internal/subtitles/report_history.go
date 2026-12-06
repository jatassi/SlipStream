package subtitles

import (
	"net/url"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/works"
)

// ReportFacts is the report every subtitle report entry is about.
type ReportFacts struct {
	Work     entry.Work `json:"work"`
	WorkKey  string     `json:"workKey"`
	ItemKey  string     `json:"itemKey"`
	Code     string     `json:"code,omitempty"`
	Language string     `json:"language"`
	Forced   bool       `json:"forced,omitempty"`
	Report   string     `json:"report"`
}

// FiledFacts is what a Subtitle report entry tells: a report opened or
// joined.
type FiledFacts struct {
	ReportFacts
	By      entry.Actor `json:"by"`
	Problem Problem     `json:"problem"`
	Note    string      `json:"note,omitempty"`
	// Marked is the files marked bad, 0 for a join or a report again.
	Marked int `json:"marked,omitempty"`
	// Joined is the opener's name on a join, "" when gone or opening.
	Joined string `json:"joined,omitempty"`
	Join   bool   `json:"join,omitempty"`
}

// NeedsYouFacts is what a Subtitle report needs you entry tells: the first
// stuck file's reason.
type NeedsYouFacts struct {
	ReportFacts
	Reason Kept `json:"reason,omitempty"`
	// Missing is the live Missing reason when Reason is "".
	Missing string `json:"missing,omitempty"`
	// Track is an Embedded want, Upload one met by an upload or a found
	// file.
	Track   bool           `json:"track,omitempty"`
	Upload  bool           `json:"upload,omitempty"`
	Servers []string       `json:"servers,omitempty"`
	After   *time.Duration `json:"after,omitempty"`
}

// ResolvedFacts is what a Subtitle report resolved entry tells.
type ResolvedFacts struct {
	ReportFacts
	Closed Closed `json:"closed"`
	// Note is the closing Admin's, never a Member's.
	Note string `json:"note,omitempty"`
}

func (f ReportFacts) About() entry.About {
	return entry.About{Type: f.Work.Type, Works: []works.WorkID{f.Work.ID}}
}

var (
	reportRow = entry.Row[FiledFacts]{
		Spec:   entry.Spec{Kind: SubtitleReport, Label: "Subtitle report", Group: entry.Subtitles},
		Render: renderFiled,
	}
	reportNeedsYouRow = entry.Row[NeedsYouFacts]{
		Spec:   entry.Spec{Kind: SubtitleReportNeedsYou, Label: "Subtitle report needs you", Group: entry.Subtitles, OnByDefault: true, BellByDefault: true},
		Render: renderNeedsYou,
	}
	reportResolvedRow = entry.Row[ResolvedFacts]{
		Spec:   entry.Spec{Kind: SubtitleReportResolved, Label: "Subtitle report resolved", Group: entry.Subtitles},
		Render: renderResolved,
		Member: &entry.Member[ResolvedFacts]{Hearing: entry.Hearing{Label: "Subtitle reports", On: true}, Render: memberResolved},
	}
)

var fileNoun = works.Noun{One: "file", Many: "files"}

func renderFiled(f FiledFacts, _ entry.Context) entry.Message {
	line := f.problemWords() + "."
	switch {
	case f.Join && f.Joined != "":
		line += " Joined " + f.Joined + "'s report."
	case f.Join:
		line += " Joined a report."
	case f.Marked > 0:
		line += " Marked bad on " + entry.Count(f.Marked, fileNoun) + "."
	}
	lines := []string{line}
	if f.Note != "" {
		lines = append(lines, f.Note)
	}
	return f.adminMessage(f.By.Subject()+" reported "+f.subtitles()+" on "+f.name(), lines, entry.Info)
}

func renderNeedsYou(f NeedsYouFacts, _ entry.Context) entry.Message {
	return f.adminMessage(capitalized(f.subtitles())+" on "+f.name()+" are waiting for you", []string{f.reasonWords()}, entry.Warn)
}

func renderResolved(f ResolvedFacts, _ entry.Context) entry.Message {
	if f.Closed == ClosedFixed {
		return f.adminMessage(f.fixedTitle(), nil, entry.Good)
	}
	return f.adminMessage("The report on "+f.subtitles()+" for "+f.name()+" is closed", f.closedLines(), entry.Info)
}

func memberResolved(f ResolvedFacts, _ entry.Context) entry.Message {
	m := entry.Message{Title: "Your report on " + f.subtitles() + " for " + f.name() + " is closed", Lines: f.closedLines(), Poster: f.Work.Poster, Tone: entry.Info, Body: workBody(f.Work), Link: f.portalLink()}
	if f.Closed == ClosedFixed {
		m.Title, m.Tone = f.fixedTitle(), entry.Good
	}
	return m
}

func (f ResolvedFacts) fixedTitle() string {
	return "New " + f.subtitles() + " for " + f.name()
}

func (f ResolvedFacts) closedLines() []string {
	switch {
	case f.Closed == ClosedLeft:
		return []string{f.name() + " isn't in the library anymore."}
	case f.Note != "":
		return []string{f.Note}
	}
	return nil
}

// name is the Item as a notice names it, by the Work's label as a
// Request's notice does: "Heat", "Severance S02E03".
func (f ReportFacts) name() string {
	if f.Code == "" {
		return f.Work.Label
	}
	return f.Work.Label + " " + f.Code
}

// subtitles is the language in a sentence: "English subtitles", "forced
// English subtitles".
func (f ReportFacts) subtitles() string {
	if f.Forced {
		return "forced " + f.Language + " subtitles"
	}
	return f.Language + " subtitles"
}

func (f ReportFacts) adminMessage(title string, lines []string, tone entry.Tone) entry.Message {
	return entry.Message{Title: title, Lines: lines, Link: entry.WorkLink(f.Work.ID), Poster: f.Work.Poster, Tone: tone, Body: workBody(f.Work)}
}

func (f ReportFacts) portalLink() entry.Link {
	return entry.Link{
		Path:  "/portal/works/" + url.PathEscape(string(f.Work.Type)) + "/" + url.PathEscape(f.WorkKey),
		Label: "See " + f.Work.Label,
	}
}

func (f FiledFacts) problemWords() string {
	if f.Problem == WrongItem {
		return "Wrong " + strings.ToLower(f.Work.Nouns.Item.One)
	}
	return problemWords[f.Problem]
}

var problemWords = map[Problem]string{
	OutOfSync:     "Out of sync",
	WrongLanguage: "Wrong language",
	BadText:       "Garbled or missing lines",
	NoSubtitles:   "No subtitles",
}

// reasonWords is the first stuck file's reason, as the Work page's Needs
// you row reads it.
func (f NeedsYouFacts) reasonWords() string {
	switch {
	case f.Reason == KeptReportedAgain:
		return "Reported again " + afterWords(*f.After) + " after SlipStream replaced these subtitles. Check them before you search again."
	case f.Reason == KeptHasSubtitle && len(f.Servers) > 0:
		return "A Member reported no subtitles, but this subtitle file is here. SlipStream started a scan of this folder in " + and(f.Servers) + "."
	case f.Reason == KeptHasSubtitle:
		return "A Member reported no subtitles, but this subtitle file is here."
	case f.Reason == KeptNotWanted:
		return "SlipStream no longer searches for these subtitles on this file."
	case f.Upload:
		return "SlipStream didn't download this subtitle file, so a report doesn't delete it. Mark it bad to delete it and search for another."
	case f.Track:
		return "These subtitles are a track inside the file. Choose Don't count this track to search for a subtitle file."
	case f.Missing == "no_provider":
		return "No Subtitle Provider that is on has subtitles for " + strings.ToLower(f.Work.Nouns.Work.Many) + "."
	}
	return missingWords[f.Missing]
}

var dayNoun, hourNoun = works.Noun{One: "day", Many: "days"}, works.Noun{One: "hour", Many: "hours"}

func afterWords(d time.Duration) string {
	if d < 24*time.Hour {
		return entry.Count(max(int(d/time.Hour), 1), hourNoun)
	}
	return entry.Count(int(d/(24*time.Hour)), dayNoun)
}

func and(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

func capitalized(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}

// missingNames are the Missing reasons as NeedsYouFacts stores them.
var missingNames = map[MissingReason]string{
	NoHolder: "no_holder", NoProvider: "no_provider", Paused: "paused", NoAiredNumber: "no_aired_number",
	MapFailed: "map_failed", MapDue: "map_due", NonePassed: "none_passed", NothingFound: "nothing_found", NeverSearched: "never_searched",
}

// missingWords are S46 (Subtitles)'s words for each Missing reason, without
// the tail that names a time.
var missingWords = map[string]string{
	"no_holder":       "No Node has the Subtitles Role, so SlipStream can't download or time subtitles. Assign it on the Nodes page.",
	"paused":          "Waiting for the Subtitle Providers' limits to reset.",
	"no_aired_number": "TVDB lists no aired number for this episode, so the Subtitle Providers can't be searched for it. Upload a subtitle instead.",
	"map_failed":      "SlipStream couldn't read this file's audio.",
	"map_due":         "Searching starts once SlipStream has scanned this file's audio.",
	"none_passed":     "Subtitles were found, and none matched this file's timing. You can upload one.",
	"nothing_found":   "No subtitle was found.",
	"never_searched":  "Due in the next Subtitle search.",
}
