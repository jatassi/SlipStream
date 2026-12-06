package subtitles

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

func TestHistoryRowsRender(t *testing.T) {
	id, err := storage.ParseUUID("019a8f5e-0000-7000-8000-000000000002")
	if err != nil {
		t.Fatal(err)
	}
	book := entry.Nouns{Work: works.Noun{One: "Book", Many: "Books"}, Item: works.Noun{One: "Chapter", Many: "Chapters"}}
	dune := entry.Work{ID: works.WorkID{UUID: id}, Label: "Dune (1965)", Type: "book", Nouns: book, Poster: artwork.Ref{Source: "tmdb", Shape: artwork.ShapePoster, Path: "/cover.jpg"}}
	fetched := SubtitleFact{Language: "English", HI: true, Source: FromProvider, Provider: "SubDL"}
	file := "Dune (1965)/Dune (1965).mkv"
	page := "/works/" + id.String()
	stored := func(e entry.Entry, facts any, name string, names ...string) {
		entrytest.Stored(t, e, facts, "testdata/history", name, names...)
	}
	stored(addedRow, SidecarFacts{Work: dune, File: file, Subtitles: []SubtitleFact{fetched, {Language: "French", Forced: true, Source: FromUpload}}}, "added",
		"Dune (1965)", "English", "hearing impaired", "SubDL", "French", "forced", page)
	stored(replacedRow, SidecarFacts{Work: dune, File: file, Subtitles: []SubtitleFact{{Language: "English", Source: Found}}}, "replaced", "Dune (1965)", "English", page)
	stored(removedRow, SidecarFacts{Work: dune, File: file, Subtitles: []SubtitleFact{fetched}, Why: "retime_failed"}, "removed-retime-failed", "Dune (1965)", "English", "SubDL", "timing", page)
	stored(removedRow, SidecarFacts{Work: dune, File: file, Subtitles: []SubtitleFact{{Language: "German", Source: FromProvider}}, Why: "retime_failed"}, "removed-provider-unknown",
		"Dune (1965)", "German", "timing", page)
	stored(markedBadRow, MarkedBadFacts{Work: dune, File: file, Subtitle: fetched, By: entry.Actor{Name: "Sam"}}, "marked-bad", "Dune (1965)", "English", "SubDL", "Sam", page)
	stored(missingRow, SearchFacts{Work: dune, File: file, Language: "English"}, "missing", "Dune (1965)", "English", file, page)
	stored(timingFailedRow, SearchFacts{Work: dune, File: file, Language: "English", Forced: true, Found: 3}, "timing-failed", "Dune (1965)", "3 forced English", file, page)
	stored(timingFailedRow, SearchFacts{Work: dune, File: file, Language: "French", Found: 1}, "timing-failed-one", "Dune (1965)", "1 French", file, page)
	stored(providerOutRow, ProviderOutFacts{Provider: "SubDL", Until: time.Date(2026, 11, 19, 19, 0, 0, 0, time.UTC)}, "provider-out", "SubDL", "Thu", "19:00")
}

var severanceID = works.WorkID{UUID: storage.NewUUID()}

var severance = ReportFacts{
	Work: entry.Work{ID: severanceID, Label: "Severance (2022)", Type: "shows", Nouns: entry.Nouns{
		Work: works.Noun{One: "Show", Many: "Shows"}, Levels: []works.Noun{{One: "Season", Many: "Seasons"}}, Item: works.Noun{One: "Episode", Many: "Episodes"},
	}},
	WorkKey: "tvdb:371980", ItemKey: "tvdb:9000", Code: "S02E03", Language: "English", Report: "1",
}

const severanceName = "Severance (2022) S02E03"

func renderReport(t *testing.T, e entry.Entry, facts any, member bool) entry.Message {
	t.Helper()
	subject, err := json.Marshal(facts)
	if err != nil {
		t.Fatal(err)
	}
	c := entrytest.Context
	if member {
		c.Member = &entry.Reader{}
	}
	m, err := e.RenderStored(subject, c)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func readOf(m entry.Message) string { return strings.Join(append([]string{m.Title}, m.Lines...), "\n") }

func TestReportHistoryFiled(t *testing.T) {
	for _, c := range []struct {
		name        string
		facts       FiledFacts
		names, lack []string
	}{
		{"opened", FiledFacts{ReportFacts: severance, By: entry.Actor{Name: "Sam"}, Problem: OutOfSync, Note: "drifts after an hour", Marked: 2}, []string{"Sam", severanceName, "2", "drifts after an hour"}, nil},
		{"joined", FiledFacts{ReportFacts: severance, By: entry.Actor{Name: "Noor"}, Problem: WrongItem, Join: true, Joined: "Sam"}, []string{"Noor", "Sam", "episode"}, nil},
		{"joined a gone opener", FiledFacts{ReportFacts: severance, By: entry.Actor{Name: "Noor"}, Problem: BadText, Join: true}, []string{"Noor"}, []string{"Sam"}},
	} {
		m := renderReport(t, reportRow, c.facts, false)
		for _, n := range c.names {
			if !strings.Contains(readOf(m), n) {
				t.Errorf("%s reads %q, want it to name %q", c.name, readOf(m), n)
			}
		}
		for _, n := range c.lack {
			if strings.Contains(readOf(m), n) {
				t.Errorf("%s reads %q, want no %q", c.name, readOf(m), n)
			}
		}
		if m.Link != entry.WorkLink(severanceID) {
			t.Errorf("%s links %q, want the Work page", c.name, m.Link.Path)
		}
	}
}

func TestReportHistoryNeedsYou(t *testing.T) {
	threeDays, minutes := 72*time.Hour+5*time.Hour, 12*time.Minute+3*time.Second
	given := map[string]NeedsYouFacts{
		"reported again":          {ReportFacts: severance, Reason: KeptReportedAgain, After: &threeDays},
		"reported again at once":  {ReportFacts: severance, Reason: KeptReportedAgain, After: &minutes},
		"has a subtitle, scanned": {ReportFacts: severance, Reason: KeptHasSubtitle, Servers: []string{"Plex", "Jellyfin"}},
		"has a subtitle, no scan": {ReportFacts: severance, Reason: KeptHasSubtitle},
		"not wanted":              {ReportFacts: severance, Reason: KeptNotWanted},
		"an upload":               {ReportFacts: severance, Upload: true},
		"Embedded":                {ReportFacts: severance, Track: true},
	}
	for _, name := range missingNames {
		given[name] = NeedsYouFacts{ReportFacts: severance, Missing: name}
	}
	readers := map[string]string{}
	for name, f := range given {
		m := renderReport(t, reportNeedsYouRow, f, false)
		if len(m.Lines) != 1 || m.Lines[0] == "" {
			t.Fatalf("%s reads %q, want one reason line", name, readOf(m))
		}
		if other, ok := readers[m.Lines[0]]; ok {
			t.Errorf("%s and %s both read %q, want each its own reason", name, other, m.Lines[0])
		}
		readers[m.Lines[0]] = name
		want := slices.Clone(f.Servers)
		if f.After != nil {
			want = append(want, map[time.Duration]string{threeDays: "3 days after", minutes: "1 hour after"}[*f.After])
		}
		for _, n := range want {
			if !strings.Contains(m.Lines[0], n) {
				t.Errorf("%s reads %q, want it to name %q", name, m.Lines[0], n)
			}
		}
		if !strings.Contains(m.Title, severanceName) || m.Link != entry.WorkLink(severanceID) {
			t.Errorf("%s reads %q linking %q, want the episode and its Work page", name, m.Title, m.Link.Path)
		}
	}
}

func TestReportHistoryResolved(t *testing.T) {
	note := "No English release exists yet"
	for _, c := range []struct {
		closed Closed
		note   string
	}{{ClosedFixed, ""}, {ClosedByAdmin, note}, {ClosedLeft, ""}} {
		f := ResolvedFacts{ReportFacts: severance, Closed: c.closed, Note: c.note}
		member := renderReport(t, reportResolvedRow, f, true)
		if member.Link.Path != "/portal/works/shows/tvdb:371980" {
			t.Errorf("%s links the Member to %q, want the Work's portal page", c.closed, member.Link.Path)
		}
		if !strings.Contains(member.Title, severanceName) {
			t.Errorf("%s reads %q, want it to name the episode", c.closed, member.Title)
		}
		if slices.Contains(member.Lines, note) != (c.note != "") {
			t.Errorf("%s reads %q, want the Admin's note only when given", c.closed, readOf(member))
		}
		if admin := renderReport(t, reportResolvedRow, f, false); admin.Link != entry.WorkLink(severanceID) {
			t.Errorf("%s's Admin half links %q, want the Work page", c.closed, admin.Link.Path)
		}
	}
}
