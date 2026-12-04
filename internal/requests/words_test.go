package requests

import (
	"testing"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/works"
)

func TestLevelWordsMatchThePortals(t *testing.T) {
	seasons := entry.Nouns{
		Work:   works.Noun{One: "Show", Many: "Shows"},
		Levels: []works.Noun{{One: "Season", Many: "Seasons"}},
		Item:   works.Noun{One: "Episode", Many: "Episodes"},
	}
	flat := entry.Nouns{Work: works.Noun{One: "Film", Many: "Films"}, Item: works.Noun{One: "Film", Many: "Films"}, Single: true}
	level := func(labels ...string) []Pick {
		ps := make([]Pick, len(labels))
		for i, l := range labels {
			ps[i] = Pick{Key: works.Key(l), Label: l}
		}
		return ps
	}
	items := func(n int, in string) []Pick {
		ps := make([]Pick, n)
		for i := range ps {
			ps[i] = Pick{Key: works.Key(in + string(rune('a'+i))), Label: "Pilot", In: &Parent{Key: works.Key(in), Label: in}}
		}
		return ps
	}
	tests := []struct {
		name  string
		words func(entry.Nouns, []Pick) string
		nouns entry.Nouns
		picks []Pick
		want  string
	}{
		{"one level", levelsWords, seasons, level("Season 2"), "Season 2"},
		{"a run of two", levelsWords, seasons, level("Season 2", "Season 1"), "Seasons 1 and 2"},
		{"a run of three", levelsWords, seasons, level("Season 3", "Season 1", "Season 2"), "Seasons 1 to 3"},
		{"a run and one apart", levelsWords, seasons, level("Season 1", "Season 2", "Season 3", "Season 5"), "Seasons 1 to 3 and 5"},
		{"a named level last", levelsWords, seasons, level("Specials", "Season 1"), "Season 1 and Specials"},
		{"in a sentence", inSentence, seasons, level("Season 1", "Season 2"), "seasons 1 and 2"},
		{"a named level in a sentence", inSentence, seasons, level("Specials"), "Specials"},
		{"Items of one level", memberPicksWords, seasons, items(3, "Season 4"), "3 episodes of season 4"},
		{"levels and Items", memberPicksWords, seasons, append(level("Season 1"), items(1, "Season 2")...), "season 1 and 1 episode of season 2"},
		{"a flat type's whole Work", memberPicksWords, flat, nil, "film"},
	}
	for _, tt := range tests {
		if got := tt.words(tt.nouns, tt.picks); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
