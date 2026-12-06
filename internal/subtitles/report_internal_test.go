package subtitles

import (
	"fmt"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/storage"
)

var tableAttempts = map[storage.UUID]string{}

func tableAttempt(name string) *storage.UUID {
	id := storage.NewUUID()
	tableAttempts[id] = name
	return &id
}

func row(state FileState, reason Kept, earlier *storage.UUID) fileRow {
	r := fileRow{State: state, Reason: reason, EarlierAttempt: earlier}
	if reason == KeptReportedAgain {
		r.ReplacedAt = new(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))
	}
	return r
}

func show(r fileRow) string {
	s := string(r.State)
	if r.Reason != "" {
		s += " " + string(r.Reason)
	}
	if r.EarlierAttempt != nil {
		s += " after " + tableAttempts[*r.EarlierAttempt]
	}
	if r.ReplacedAt != nil {
		s += " replaced"
	}
	return s
}

func TestTheFileTable(t *testing.T) {
	a, b := tableAttempt("a"), tableAttempt("b")
	for _, c := range []struct {
		from fileRow
		e    event
		want string
	}{
		{row(FileSearching, "", a), event{Kind: evFixed}, "fixed"},
		{row(FileStuck, KeptReportedAgain, nil), event{Kind: evFixed}, "fixed"},
		{row(FileFixed, "", nil), event{Kind: evFixed}, ""},

		{row(FileSearching, "", a), event{Kind: evUnfixed, Attempt: *b}, ""},
		{row(FileStuck, KeptHasSubtitle, nil), event{Kind: evUnfixed, Attempt: *b}, "searching after b"},
		{row(FileStuck, KeptReportedAgain, nil), event{Kind: evUnfixed}, "searching"},
		{row(FileFixed, "", nil), event{Kind: evUnfixed, Attempt: *b}, "searching after b"},

		{row(FileSearching, "", nil), event{Kind: evSearched, Attempt: *a}, "stuck"},
		{row(FileSearching, "", a), event{Kind: evSearched, Attempt: *a}, ""},
		{row(FileSearching, "", b), event{Kind: evSearched, Attempt: *a}, "stuck"},
		{row(FileStuck, KeptNotWanted, nil), event{Kind: evSearched, Attempt: *a}, ""},
		{row(FileFixed, "", nil), event{Kind: evSearched, Attempt: *a}, ""},

		{row(FileSearching, "", a), event{Kind: evMapFailed}, "stuck"},
		{row(FileStuck, KeptNotWanted, nil), event{Kind: evMapFailed}, ""},
		{row(FileFixed, "", nil), event{Kind: evMapFailed}, ""},

		{row(FileSearching, "", a), event{Kind: evWantLeft}, "stuck not_wanted"},
		{row(FileStuck, KeptReportedAgain, nil), event{Kind: evWantLeft}, "stuck not_wanted"},
		{row(FileStuck, KeptNotWanted, nil), event{Kind: evWantLeft}, ""},
		{row(FileFixed, "", nil), event{Kind: evWantLeft}, ""},

		{row(FileSearching, "", nil), event{Kind: evEmbedded}, "stuck"},
		{row(FileStuck, KeptNotWanted, nil), event{Kind: evEmbedded}, "stuck"},
		{row(FileStuck, "", nil), event{Kind: evEmbedded}, ""},
		{row(FileFixed, "", nil), event{Kind: evEmbedded}, ""},

		{row(FileStuck, KeptNotWanted, nil), event{Kind: evWantBack, Attempt: *b}, "searching after b"},
		{row(FileStuck, "", nil), event{Kind: evWantBack, Attempt: *b}, ""},
		{row(FileSearching, "", nil), event{Kind: evWantBack, Attempt: *b}, ""},
		{row(FileFixed, "", nil), event{Kind: evWantBack, Attempt: *b}, ""},
	} {
		t.Run(fmt.Sprintf("%s on %d", show(c.from), c.e.Kind), func(t *testing.T) {
			got, changed := next(c.from, c.e)
			if c.want == "" {
				if changed || got != c.from {
					t.Fatalf("next = %q, %v, want the row unchanged", show(got), changed)
				}
				return
			}
			if !changed || show(got) != c.want {
				t.Fatalf("next = %q, %v, want %q", show(got), changed, c.want)
			}
		})
	}
	testStageOf(t)
}

func testStageOf(t *testing.T) {
	t.Helper()
	for _, c := range []struct {
		closed bool
		states []FileState
		want   Stage
	}{
		{false, nil, StageSearching},
		{false, []FileState{FileFixed, FileSearching}, StageSearching},
		{false, []FileState{FileFixed, FileStuck, FileSearching}, StageNeedsYou},
		{true, []FileState{FileStuck}, StageClosed},
	} {
		rows := make([]fileRow, len(c.states))
		for i, s := range c.states {
			rows[i] = fileRow{State: s}
		}
		if got := stageOf(c.closed, rows); got != c.want {
			t.Errorf("stageOf(%v, %v) = %v, want %v", c.closed, c.states, got, c.want)
		}
	}
}
