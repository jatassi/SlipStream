package scenario_test

import (
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
)

func TestSearchFindsTheStartOfWords(t *testing.T) {
	for _, c := range []struct {
		query string
		want  bool
	}{
		{"orch", true},
		{"quiet orch", true},
		{"THE", true},
		{"chard", false},
		{"rchard", false},
		{"ñan", true},
	} {
		if got := scenario.SearchFinds("The Quiet Orchard: Mañana Ñandú", c.query); got != c.want {
			t.Errorf("a search for %q finds The Quiet Orchard: %t, want %t", c.query, got, c.want)
		}
	}
}
