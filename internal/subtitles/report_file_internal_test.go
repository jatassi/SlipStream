package subtitles

import "testing"

// TestPlanFile is filing's per-file table: what a report does to each
// file by its State and the problem, and the row it writes. A report
// marks bad only a Sidecar SlipStream downloaded.
func TestPlanFile(t *testing.T) {
	met := func(src Source) State { return State{Kind: Met, Sidecar: &Sidecar{Source: src}} }
	missing := func(r MissingReason) State { return State{Kind: Missing, Missing: r} }
	for _, tc := range []struct {
		name    string
		st      State
		refused bool
		problem Problem
		act     act
		state   FileState
		reason  Kept
	}{
		{"a provider's subtitle", met(FromProvider), false, OutOfSync, actMarkBad, FileSearching, ""},
		{"a sibling's copy", met(FromSibling), false, BadText, actMarkBad, FileSearching, ""},
		{"an upload", met(FromUpload), false, WrongLanguage, actNone, FileStuck, ""},
		{"a found file", met(Found), false, WrongItem, actNone, FileStuck, ""},
		{"no subtitles on a provider's", met(FromProvider), false, NoSubtitles, actRescan, FileStuck, KeptHasSubtitle},
		{"no subtitles on an upload", met(FromUpload), false, NoSubtitles, actRescan, FileStuck, KeptHasSubtitle},
		{"a text track", State{Kind: Embedded}, false, OutOfSync, actNone, FileStuck, ""},
		{"nothing found", missing(NothingFound), false, NoSubtitles, actSearch, FileSearching, ""},
		{"none passed", missing(NonePassed), false, OutOfSync, actSearch, FileSearching, ""},
		{"never searched", missing(NeverSearched), false, NoSubtitles, actSearch, FileSearching, ""},
		{"audio not scanned", missing(MapDue), false, NoSubtitles, actSearch, FileSearching, ""},
		{"paused until an end", missing(Paused), false, NoSubtitles, actSearch, FileSearching, ""},
		{"paused for a refused key", missing(Paused), true, NoSubtitles, actSearch, FileStuck, ""},
		{"no holder", missing(NoHolder), false, NoSubtitles, actSearch, FileStuck, ""},
		{"no provider", missing(NoProvider), false, NoSubtitles, actSearch, FileStuck, ""},
		{"no aired number", missing(NoAiredNumber), false, NoSubtitles, actSearch, FileStuck, ""},
		{"a failed scan", missing(MapFailed), false, NoSubtitles, actSearch, FileStuck, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, state, reason := planFile(tc.st, tc.refused, tc.problem)
			if a != tc.act || state != tc.state || reason != tc.reason {
				t.Fatalf("planFile = %d %s %q, want %d %s %q", a, state, reason, tc.act, tc.state, tc.reason)
			}
		})
	}
}
