package semver_test

import (
	"testing"

	"github.com/jatassi/slipstream/internal/semver"
)

// TestPrecedence walks SemVer 2.0's own ordering example, its core
// example and beta.2 below beta.10, each version below every later one.
func TestPrecedence(t *testing.T) {
	ordered := []string{
		"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0",
		"2.0.0", "2.1.0", "2.1.1",
		"2.5.1-beta.2", "2.5.1-beta.10", "2.5.1",
	}
	for i, a := range ordered {
		v := semver.MustParse(a)
		if v.String() != a || v.Tag() != "v"+a {
			t.Fatalf("%s reads back as %s and %s", a, v.String(), v.Tag())
		}
		for j, b := range ordered {
			w := semver.MustParse("v" + b + "+build.7")
			want := 0
			switch {
			case i < j:
				want = -1
			case i > j:
				want = 1
			}
			if got := v.Compare(w); got != want || v.Less(w) != (want < 0) {
				t.Fatalf("%s against %s = %d, less %v; want %d", a, b, got, v.Less(w), want)
			}
		}
	}
}

func TestRelease(t *testing.T) {
	for _, c := range []struct {
		stamp string
		want  string // "" when the stamp isn't a release
		pre   bool
	}{
		{stamp: "v2.5.1", want: "2.5.1"},
		{stamp: "v2.5.1-beta.2", want: "2.5.1-beta.2", pre: true},
		{stamp: "v0.0.0-g1a2b3c4d5e6f", want: "0.0.0-g1a2b3c4d5e6f", pre: true},
		{stamp: "v2.5.0-3-g1a2b3c4d5e6f"},
		{stamp: "1a2b3c4d5e6f"},
		{stamp: "dev"},
		{stamp: ""},
		{stamp: "2.5.1"},
		{stamp: "v2.5.1+build.7"},
		{stamp: "v2.5"},
		{stamp: "v2.5.1.0"},
		{stamp: "v02.5.1"},
		{stamp: "v2.5.1-beta.02"},
		{stamp: "v2.5.1-"},
		{stamp: "v2.5.1-beta..2"},
		{stamp: "v2.5.1-beta_2"},
		{stamp: "v-2.5.1"},
		{stamp: "v0.0.0"},
	} {
		v, ok := semver.Release(c.stamp)
		if ok != (c.want != "") || ok && (v.String() != c.want || v.Pre() != c.pre) {
			t.Errorf("Release(%q) = %s, %v; want %q, pre %v", c.stamp, v, ok, c.want, c.pre)
		}
	}
}
