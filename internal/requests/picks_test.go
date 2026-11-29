package requests_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/requests/internal/picks"
	"github.com/jatassi/slipstream/internal/works"
)

func TestTrim(t *testing.T) {
	s1 := requests.Pick{Key: "s1", Label: "Season 1"}
	s2 := requests.Pick{Key: "s2", Label: "Season 2"}
	e401 := requests.Pick{Key: "e401", Label: "Pilot", In: &requests.Parent{Key: "s4", Label: "Season 4"}}
	e402 := requests.Pick{Key: "e402", Label: "Two", In: &requests.Parent{Key: "s4", Label: "Season 4"}}
	p := requests.Picks{Levels: []requests.Pick{s1, s2}, Items: []requests.Pick{e401, e402}}

	cases := []struct {
		name          string
		keep          *library.Picks
		kept, removed requests.Picks
		err           error
	}{
		{name: "nil keeps every pick", kept: p},
		{name: "every pick named", keep: &library.Picks{Levels: []works.Key{"s2", "s1"}, Items: []works.Key{"e401", "e402"}}, kept: p},
		{name: "a subset", keep: &library.Picks{Levels: []works.Key{"s2"}, Items: []works.Key{"e401"}},
			kept:    requests.Picks{Levels: []requests.Pick{s2}, Items: []requests.Pick{e401}},
			removed: requests.Picks{Levels: []requests.Pick{s1}, Items: []requests.Pick{e402}}},
		{name: "an added level", keep: &library.Picks{Levels: []works.Key{"s1", "s3"}}, err: &requests.NotAPickError{Key: "s3"}},
		{name: "an Item named as a level", keep: &library.Picks{Levels: []works.Key{"e401"}}, err: &requests.NotAPickError{Key: "e401"}},
	}
	for _, c := range cases {
		kept, removed, err := p.Trim(c.keep)
		var notAPick *requests.NotAPickError
		if c.err != nil {
			if !errors.As(err, &notAPick) || !reflect.DeepEqual(notAPick, c.err) {
				t.Errorf("%s: err %v, want %v", c.name, err, c.err)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(kept, c.kept) || !reflect.DeepEqual(removed, c.removed) {
			t.Errorf("%s: kept %+v removed %+v err %v, want %+v and %+v", c.name, kept, removed, err, c.kept, c.removed)
		}
		if got, want := kept.Within(), keysOf(c.kept); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: within %+v, want %+v", c.name, got, want)
		}
	}
}

func keysOf(p requests.Picks) library.Picks {
	var out library.Picks
	for _, l := range p.Levels {
		out.Levels = append(out.Levels, l.Key)
	}
	for _, it := range p.Items {
		out.Items = append(out.Items, it.Key)
	}
	return out
}

func TestPicksOf(t *testing.T) {
	tree := works.KeyTree{Levels: []works.KeyLevel{{Key: "s2", Label: "Season 2"}, {Key: "s3", Label: "Season 3"}}, Items: []works.KeyItem{
		{Key: "e201", Level: "s2", Label: "Hello"}, {Key: "e302", Level: "s3", Label: "Pilot"}, {Key: "x", Label: "Special"},
	}}
	got := requests.PicksOf(picks.Ask{Levels: []works.Key{"s2"}, Items: []works.Key{"e302", "x"}}, tree)
	want := requests.Picks{
		Levels: []requests.Pick{{Key: "s2", Label: "Season 2"}},
		Items:  []requests.Pick{{Key: "e302", Label: "Pilot", In: &requests.Parent{Key: "s3", Label: "Season 3"}}, {Key: "x", Label: "Special"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
