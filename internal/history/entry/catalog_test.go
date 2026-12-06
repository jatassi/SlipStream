package entry_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/history/entry"
)

func panics(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		got, _ := recover().(string)
		if !strings.Contains(got, want) {
			t.Errorf("panicked with %q, want %q", got, want)
		}
	}()
	f()
}

func TestTheCatalogRefusesADuplicateKindARowWithNoGroupAndALateOwner(t *testing.T) {
	grabbed := entry.Row[noFacts]{Spec: entry.Spec{Kind: "grabbed", Label: "Grabbed", Group: entry.Grabs}}
	c := entry.NewCatalog()
	c.Register("grabs", []entry.Entry{grabbed})
	panics(t, "grabbed, which is already registered", func() { c.Register("other", []entry.Entry{grabbed}) })
	panics(t, "with no History group", func() {
		c.Register("other", []entry.Entry{entry.Row[noFacts]{Spec: entry.Spec{Kind: "test", Label: "Test", Group: "system"}}})
	})
	c.Seal()
	panics(t, "after the catalog was sealed", func() {
		c.Register("late", []entry.Entry{entry.Row[noFacts]{Spec: entry.Spec{Kind: "late", Label: "Late", Group: entry.Library}}})
	})
	if specs := c.Specs(); len(specs) != 1 || specs[0].Kind != "grabbed" {
		t.Fatalf("the catalog holds %+v, want Grabbed alone", specs)
	}
}

func TestAMemberHearsThroughItsHalfAndItsSwitches(t *testing.T) {
	half := func(h entry.Hearing) *entry.Member[noFacts] {
		return &entry.Member[noFacts]{Hearing: h, Render: func(noFacts, entry.Context) entry.Message { return entry.Message{Title: "for a Member"} }}
	}
	row := func(k entry.Kind, m *entry.Member[noFacts]) entry.Row[noFacts] {
		return entry.Row[noFacts]{
			Spec:   entry.Spec{Kind: k, Label: string(k), Group: entry.Requests},
			Render: func(noFacts, entry.Context) entry.Message { return entry.Message{Title: "for the Admins"} },
			Member: m,
		}
	}
	approved := row("approved", half(entry.Hearing{Label: "Approved", On: true}))
	ready := row("ready", half(entry.Hearing{Label: "Ready to watch", On: true}))
	partly := row("partly", half(entry.Hearing{Shares: "ready"}))
	delayed := row("delayed", half(entry.Hearing{BellOnly: true}))
	made := row("made", nil)
	reported := entry.Row[noFacts]{Spec: entry.Spec{Kind: "reported", Label: "Reported", Group: entry.Subtitles}, Member: half(entry.Hearing{Label: "Reports", On: true})}
	c := entry.NewCatalog()
	c.Register("subtitles", []entry.Entry{reported})
	c.Register("requests", []entry.Entry{approved, ready, partly, delayed, made})
	c.Seal()

	var order []entry.Kind
	for _, s := range c.Switches() {
		order = append(order, s.Kind)
	}
	if want := []entry.Kind{"approved", "ready", "reported"}; !slices.Equal(order, want) {
		t.Errorf("the switches list %v, want %v: Requests first", order, want)
	}

	reader := &entry.Reader{}
	for _, r := range []struct {
		row    entry.Entry
		reader *entry.Reader
		want   string
	}{
		{approved, nil, "for the Admins"},
		{approved, reader, "for a Member"},
		{made, reader, "for the Admins"},
	} {
		m, err := r.row.RenderStored([]byte("{}"), entry.Context{Member: r.reader})
		if err != nil || m.Title != r.want {
			t.Errorf("%s with reader %v renders %q, %v; want %q", r.row.Declared().Kind, r.reader, m.Title, err, r.want)
		}
	}

	for _, on := range [][]entry.Kind{nil, {"approved"}, {"ready"}, {"approved", "ready"}} {
		stored, err := c.Turned(on)
		if err != nil {
			t.Fatal(err)
		}
		if slices.Contains(on, "ready") != slices.Contains(stored, "partly") {
			t.Errorf("Turned(%v) = %v: the share doesn't follow its switch", on, stored)
		}
		if back := c.SwitchesOf(stored); !slices.Equal(back, on) {
			t.Errorf("SwitchesOf(Turned(%v)) = %v", on, back)
		}
	}
	for _, k := range []entry.Kind{"partly", "delayed", "made", "unknown"} {
		var unknown *entry.UnknownSwitchError
		if _, err := c.Turned([]entry.Kind{k}); !errors.As(err, &unknown) || unknown.Kind != k {
			t.Errorf("Turned(%s) = %v, want an UnknownSwitchError", k, err)
		}
	}

	for _, h := range []entry.Hearing{
		{},
		{Label: "Approved", Shares: "ready"},
		{Label: "Approved", BellOnly: true},
		{Shares: "ready", BellOnly: true},
		{Shares: "ready", On: true},
		{BellOnly: true, On: true},
		{Shares: "unknown"},
		{Shares: "delayed"},
		{Shares: "made"},
	} {
		c := entry.NewCatalog()
		c.Register("requests", []entry.Entry{ready, delayed, made, row("bad", half(h))})
		panics(t, "bad", c.Seal)
	}
}
