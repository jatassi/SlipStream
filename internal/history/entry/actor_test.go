package entry_test

import (
	"testing"

	"github.com/jatassi/slipstream/internal/history/entry"
)

func TestAnActorIsWordedAsItsSubject(t *testing.T) {
	for _, c := range []struct {
		actor entry.Actor
		want  string
	}{
		{entry.Actor{Name: "Ada"}, "Ada"},
		{entry.Actor{APIKey: true}, "An app using the API key"},
		{entry.Actor{For: "Sam"}, "Automatic approval for Sam"},
	} {
		if got := c.actor.Subject(); got != c.want {
			t.Errorf("%+v.Subject() = %q, want %q", c.actor, got, c.want)
		}
	}
}
