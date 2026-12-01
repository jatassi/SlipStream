package rules_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
)

func TestReleaseKeys(t *testing.T) {
	const (
		active  = "RWQG1Sh1Wn0pGohxxeM7G7eSYXX5I0GVWp1hg938JMkuhL8V7pmYy2NU"
		reserve = "RWSaFCvc7VyJcdiaDr3n1ED+BlO/l4uVkhJN7QoDc1M6SQrEKElL1FOl"
		next    = "RWQBAgMEBQYHCCgpKissLS4vMDEyMzQ1Njc4OTo7PD0+P0BBQkNERUZH"
		missing = "internal/updates/keys.go:1: [release-keys] release "
	)
	for _, tt := range []struct {
		name     string
		releases []keysRelease
		head     []string
		want     []string
	}{
		{"no release yet", nil, nil, nil},
		{"a key added after a release", []keysRelease{{"v2.0.0-rc.1", []string{active, reserve}, true}}, []string{active, reserve, next}, nil},
		{"the reserve key dropped", []keysRelease{{"v2.0.0-rc.1", []string{active, reserve}, true}}, []string{active},
			[]string{missing + "v2.0.0-rc.1 trusts key 71895CEDDC2B149A and HEAD doesn't. Put the key back in releaseKeys, which only grows."}},
		{"every key dropped, each named by the first release with it", []keysRelease{{"v2.0.0-rc.1", []string{active}, true}, {"v2.0.0", []string{active, reserve}, true}}, nil,
			[]string{
				missing + "v2.0.0 trusts key 71895CEDDC2B149A and HEAD doesn't. Put the key back in releaseKeys, which only grows.",
				missing + "v2.0.0-rc.1 trusts key 1A297D5A7528D506 and HEAD doesn't. Put the key back in releaseKeys, which only grows.",
			}},
		{"a tag HEAD doesn't contain", []keysRelease{{"v2.0.0-rc.1", []string{active}, true}, {"v2.1.0", []string{active, next}, false}}, []string{active}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := releaseKeysRepo(t, tt.releases, tt.head)
			r, ok := lint.Lookup("release-keys")
			if !ok {
				t.Fatal("rule release-keys is not registered")
			}
			var out strings.Builder
			err := lint.Run(&out, repo, []lint.Rule{r})
			got := slices.DeleteFunc(strings.Split(out.String(), "\n"), func(s string) bool { return s == "" })
			if !slices.Equal(got, tt.want) {
				t.Errorf("findings:\n%q\nwant:\n%q", got, tt.want)
			}
			if (err == nil) != (len(tt.want) == 0) {
				t.Errorf("err = %v with %d findings", err, len(tt.want))
			}
		})
	}
}

type keysRelease struct {
	tag    string
	keys   []string
	merged bool
}

// releaseKeysRepo is a git repo with each release tagged on main, or on a
// side branch when it isn't merged, and head as keys.go's list on main.
func releaseKeysRepo(t *testing.T, releases []keysRelease, head []string) *lint.Repo {
	t.Helper()
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), "git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func(keys []string) {
		t.Helper()
		var b strings.Builder
		b.WriteString("package updates\n\nvar releaseKeys = []string{\n")
		for _, k := range keys {
			b.WriteString("\t" + strconv.Quote(k) + ",\n")
		}
		b.WriteString("}\n")
		path := filepath.Join(dir, "internal", "updates", "keys.go")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		git("add", "-A")
		git("commit", "-q", "--allow-empty", "-m", "keys")
	}
	git("init", "-q", "-b", "main")
	commit(nil)
	for _, r := range releases {
		if !r.merged {
			git("checkout", "-q", "-B", "side")
		}
		commit(r.keys)
		git("tag", r.tag)
		if !r.merged {
			git("checkout", "-q", "main")
		}
	}
	commit(head)
	return lint.Open(t.Context(), dir)
}
