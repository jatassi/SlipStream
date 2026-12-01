package updates_test

import (
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

func TestChoose(t *testing.T) {
	type known struct {
		version string
		beta    bool
		skipped bool
		pulled  bool
	}
	rows := []struct {
		name     string
		self     string
		accepted string
		versions updates.Versions
		by       updates.Chooser
		known    []known
		// want is the candidate, "" for none, then What's new.
		want  string
		notes []string
	}{
		{name: "nothing above self", self: "2.5.1", known: []known{{version: "2.5.0"}, {version: "2.5.1"}}},
		{name: "the newest above self, with every version since self newest first", self: "2.5.0", known: []known{{version: "2.4.0"}, {version: "2.5.1"}, {version: "2.5.2"}}, want: "2.5.2", notes: []string{"2.5.2", "2.5.1"}},
		{name: "stable only passes over a beta", self: "2.5.0", known: []known{{version: "2.5.1"}, {version: "2.6.0-beta.1", beta: true}}, want: "2.5.1", notes: []string{"2.5.1"}},
		{name: "stable only keeps no beta above every stable", self: "2.5.0", known: []known{{version: "2.6.0-beta.1", beta: true}}},
		{name: "stable and beta takes the beta", self: "2.5.0", versions: updates.VersionsBeta, known: []known{{version: "2.5.1"}, {version: "2.6.0-beta.1", beta: true}}, want: "2.6.0-beta.1", notes: []string{"2.6.0-beta.1", "2.5.1"}},
		{name: "a pulled version is never chosen", self: "2.5.0", known: []known{{version: "2.5.1"}, {version: "2.5.2", pulled: true}}, want: "2.5.1", notes: []string{"2.5.1"}},
		{name: "never below accepted", self: "2.5.0", accepted: "2.5.2", known: []known{{version: "2.5.1"}}},
		{name: "accepted itself passes", self: "2.5.0", accepted: "2.5.1", known: []known{{version: "2.5.1"}}, want: "2.5.1", notes: []string{"2.5.1"}},
		{name: "automatic passes over a skipped version", self: "2.5.0", known: []known{{version: "2.5.1", skipped: true}}},
		{name: "automatic takes an older version than a skipped one", self: "2.5.0", known: []known{{version: "2.5.1"}, {version: "2.5.2", skipped: true}}, want: "2.5.1", notes: []string{"2.5.1"}},
		{name: "the Admin takes a skipped version that is the only one above self", self: "2.5.0", by: updates.Admin, known: []known{{version: "2.5.1", skipped: true}}, want: "2.5.1", notes: []string{"2.5.1"}},
		{name: "the Admin takes the unskipped one of two", self: "2.5.0", by: updates.Admin, known: []known{{version: "2.5.1"}, {version: "2.5.2", skipped: true}}, want: "2.5.1", notes: []string{"2.5.1"}},
		{name: "the Admin takes neither of two skipped versions", self: "2.5.0", by: updates.Admin, known: []known{{version: "2.5.1", skipped: true}, {version: "2.5.2", skipped: true}}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			f := updates.ChooseFacts{Self: updates.Self{Version: semver.MustParse(row.self)}, Versions: row.versions, By: row.by}
			if row.accepted != "" {
				f.Accepted = semver.MustParse(row.accepted)
			}
			for _, k := range row.known {
				f.Known = append(f.Known, updates.Known{Version: semver.MustParse(k.version), Channel: channelOf(k.beta), Skipped: k.skipped, Pulled: k.pulled})
			}
			c, ok := updates.Choose(f)
			got := ""
			if ok {
				got = c.Version.String()
			}
			if got != row.want {
				t.Fatalf("Choose = %q, want %q", got, row.want)
			}
			if notes := versionsOf(c.Notes); !slices.Equal(notes, row.notes) {
				t.Fatalf("What's new = %q, want %q", notes, row.notes)
			}
		})
	}
}

func channelOf(beta bool) manifest.Channel {
	if beta {
		return manifest.Beta
	}
	return manifest.Stable
}

func versionsOf(ks []updates.Known) []string {
	var out []string
	for _, k := range ks {
		out = append(out, k.Version.String())
	}
	return out
}
