package subtitles

import (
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
