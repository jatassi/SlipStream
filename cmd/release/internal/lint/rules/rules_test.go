package rules_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/cmd/release/internal/lint"
	_ "github.com/jatassi/slipstream/cmd/release/internal/lint/rules"
	"github.com/jatassi/slipstream/cmd/release/internal/native"
)

func fixtureRepo(t *testing.T, name string) *lint.Repo {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(root, os.DirFS(filepath.Join("testdata", name))); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return lint.Open(t.Context(), root)
}

func check(t *testing.T, rule string, repo *lint.Repo) []string {
	t.Helper()
	r, ok := lint.Lookup(rule)
	if !ok {
		t.Fatalf("rule %s is not registered", rule)
	}
	var out strings.Builder
	if err := lint.Run(&out, repo, []lint.Rule{r}); err == nil {
		t.Fatal("lint passed a fixture with findings")
	}
	return strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
}

func assertFindings(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("findings:\n%q\nwant:\n%q", got, want)
	}
}

func TestCgoConfined(t *testing.T) {
	repo := fixtureRepo(t, "cgo-confined")
	untracked := filepath.Join(repo.Root, "internal", "media", "untracked.go")
	if err := os.WriteFile(untracked, []byte("package media\n\nimport \"C\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertFindings(t, check(t, "cgo-confined", repo), []string{
		`internal/media/probe_windows.go:8: [cgo-confined] import "C" outside the declared native packages`,
		`internal/media/speech/speech.go:3: [cgo-confined] import "C" outside the declared native packages`,
		`internal/torrent/libtorrent/session/session.go:3: [cgo-confined] import "C" outside the declared native packages`,
	})
}

func TestReleaseImports(t *testing.T) {
	all := "linux/amd64, linux/arm64, windows/amd64, darwin/arm64"
	assertFindings(t, check(t, "release-imports", fixtureRepo(t, "release-imports")), []string{
		"cmd/slipstream/main.go:3: [release-imports] cmd/slipstream imports internal/app -> cmd/release/stamp on " + all,
		"cmd/slipstream/main.go:3: [release-imports] cmd/slipstream imports internal/app -> fakes/web on " + all,
		"cmd/slipstream/main.go:3: [release-imports] cmd/slipstream imports internal/app -> internal/storage/example/shelf on " + all,
		"cmd/slipstream/tmdb_windows.go:6: [release-imports] cmd/slipstream imports fakes/tmdb on windows/amd64",
	})
}

func TestParityOwners(t *testing.T) {
	assertFindings(t, check(t, "parity-owners", fixtureRepo(t, "parity-owners")), []string{
		"docs/parity-matrix.md:6: [parity-owners] P-002: expected one spec in Covered by, found 0",
		"docs/parity-matrix.md:7: [parity-owners] P-003: Status is open, expected planned or shipped",
		"docs/parity-matrix.md:7: [parity-owners] P-003: expected one spec in Covered by, found 2",
		"docs/parity-matrix.md:9: [parity-owners] P-005: Status is planned, expected -",
		"docs/parity-matrix.md:10: [parity-owners] P-006: unknown disposition open",
	})
}

func TestNativeLock(t *testing.T) {
	hint := "; " + native.PublishHint
	assertFindings(t, check(t, "native-lock", fixtureRepo(t, "native-lock")), []string{
		"native/lock.json:1: [native-lock] pins ffmpeg archive https://example.test/ffmpeg-old.tar.xz for linux-amd64, inputs list https://example.test/ffmpeg-linux.tar.xz; run scripts/native-deps pin",
		"native/lock.json:1: [native-lock] pins ffmpeg archive https://example.test/ffmpeg-win.zip for windows-amd64, which native/inputs.json does not list; run scripts/native-deps pin",
		"native/lock.json:1: [native-lock] pins libs layer 0000000000000000000000000000000000000000000000000000000000000000 for linux-amd64, inputs and recipe build 33c32da85e817d553bca283ba63360455c21ad0be9c02f857261c75b2ecfe946" + hint,
		"native/lock.json:1: [native-lock] pins libs layer 2222222222222222222222222222222222222222222222222222222222222222 for windows-amd64, which native/inputs.json does not list" + hint,
		"native/lock.json:1: [native-lock] pins no ffmpeg archive for darwin-arm64, inputs list https://example.test/ffmpeg-mac.tar.xz; run scripts/native-deps pin",
		"native/lock.json:1: [native-lock] pins no libs layer for darwin-arm64, inputs and recipe build 13fef6af146855c74b4206aa97728129f7231c1f0793afb381abc1310259fc84" + hint,
		"native/lock.json:1: [native-lock] pins no toolchain layer for linux-amd64, inputs and recipe build c871a31bd840d2719733f3d367edc4c1807ebcd6ba999b630294eb6bab409d39" + hint,
	})
}

func TestEndpointLiterals(t *testing.T) {
	const declare = " outside DefaultEndpoints; declare it in the package's Endpoints section"
	assertFindings(t, check(t, "endpoint-literals", fixtureRepo(t, "endpoint-literals")), []string{
		"internal/node/node.go:3: [endpoint-literals] host dns.google" + declare,
		"internal/tmdb/client.go:3: [endpoint-literals] host api.themoviedb.org" + declare,
		"internal/tmdb/client.go:6: [endpoint-literals] host tracker.opentrackr.org" + declare,
		"internal/tmdb/client.go:7: [endpoint-literals] host stun.l.google.com" + declare,
		"internal/tmdb/client.go:8: [endpoint-literals] host relay.slipstream.app" + declare,
		"internal/tmdb/client.go:9: [endpoint-literals] host router.bittorrent.com" + declare,
		"internal/tmdb/client.go:10: [endpoint-literals] host 8.8.8.8" + declare,
		"internal/tmdb/client.go:11: [endpoint-literals] host 2001:db8::1" + declare,
		"internal/tmdb/client.go:12: [endpoint-literals] host Docs.SlipStream.app" + declare,
		"internal/tmdb/client.go:13: [endpoint-literals] host tracker" + declare,
		"internal/tmdb/endpoints.go:16: [endpoint-literals] host image.tmdb.org" + declare,
		"internal/torrent/defaults.go:6: [endpoint-literals] host router.utorrent.com" + declare,
		"internal/torrent/defaults.go:10: [endpoint-literals] host dht.transmissionbt.com" + declare,
	})
}

func TestCopyWords(t *testing.T) {
	const rewrite = " is banned in user-facing strings. Rewrite it per WRITING.md"
	repo := fixtureRepo(t, "copy-words")
	copyWebLint(t, repo, "copy-words.json")
	assertFindings(t, check(t, "copy-words", repo), []string{
		`internal/api/problem.go:6: [copy-words] "please"` + rewrite,
		`internal/api/problem.go:6: [copy-words] "robust"` + rewrite,
		`internal/api/problem.go:10: [copy-words] "something went wrong"` + rewrite,
		`internal/api/problem.go:13: [copy-words] "please"` + rewrite,
		`internal/api/problem.go:13: [copy-words] "sorry"` + rewrite,
		`internal/api/problem.go:14: [copy-words] "em dash"` + rewrite,
		`internal/api/problem.go:15: [copy-words] "en dash"` + rewrite,
		`internal/api/problem.go:17: [copy-words] "em dash"` + rewrite,
		`internal/api/problem.go:18: [copy-words] "all set"` + rewrite,
		`internal/api/problem.go:20: [copy-words] "seamless"` + rewrite,
		`internal/api/problem.go:21: [copy-words] "enhance"` + rewrite,
		`internal/api/problem.go:21: [copy-words] "let's"` + rewrite,
		`internal/api/problem.go:24: [copy-words] "exclamation mark"` + rewrite,
		`internal/api/problem.go:25: [copy-words] "uncontracted not"` + rewrite,
		`internal/api/problem.go:26: [copy-words] ", so do this"` + rewrite,
		`internal/api/problem.go:27: [copy-words] "curly quote"` + rewrite,
		`internal/api/problem.go:28: [copy-words] "Slipstream"` + rewrite,
		`internal/torrent/unit3d/unit3d.go:9: [copy-words] "please"` + rewrite,
	})
}

// copyWebLint gives repo the real web/lint file name, so a fixture runs
// against the words the repository bans.
func copyWebLint(t *testing.T, repo *lint.Repo, name string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "web", "lint", name))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo.Root, "web", "lint"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo.Root, "web", "lint", name), src, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestHouseWords(t *testing.T) {
	const (
		word     = " is a glossary word. Say what it means for the reader, per WRITING.md rule 10"
		baseline = "web/lint/house-words-baseline.json"
	)
	repo := fixtureRepo(t, "house-words")
	copyWebLint(t, repo, "house-words.json")
	assertFindings(t, check(t, "house-words", repo), []string{
		`GLOSSARY.md:7: [house-words] **Ghost** stays out of copy, and web/lint/house-words.json has no entry named "Ghost". Add one`,
		`internal/api/problem.go:5: [house-words] "stand in"` + word,
		`internal/api/problem.go:8: [house-words] "written off"` + word,
		`internal/api/problem.go:11: [house-words] "Want"` + word,
		`internal/api/problem.go:16: [house-words] "glossary"` + word,
		`internal/trackers/health.go:1: [house-words] ` + baseline + ` allows 3 "owe" here and the file has 1. Lower it to 1`,
		`internal/trackers/page.go:4: [house-words] "owe"` + word + ". " + baseline + " allows 1 here and the file has 2",
		`internal/trackers/page.go:5: [house-words] "owe"` + word + ". " + baseline + " allows 1 here and the file has 2",
		baseline + `:1: [house-words] internal/api/problem.go counts "lean", which web/lint/house-words.json doesn't list. Remove it`,
		baseline + `:1: [house-words] internal/trackers/gone.go no longer exists. Remove its entry`,
	})
}

func TestHouseWordsCountsEveryMatchWithTheBaselineOff(t *testing.T) {
	const word = " is a glossary word. Say what it means for the reader, per WRITING.md rule 10"
	t.Setenv("HOUSE_WORDS_BASELINE", "off")
	repo := fixtureRepo(t, "house-words")
	copyWebLint(t, repo, "house-words.json")
	assertFindings(t, check(t, "house-words", repo), []string{
		`GLOSSARY.md:7: [house-words] **Ghost** stays out of copy, and web/lint/house-words.json has no entry named "Ghost". Add one`,
		`internal/api/problem.go:4: [house-words] "hold"` + word,
		`internal/api/problem.go:5: [house-words] "stand in"` + word,
		`internal/api/problem.go:8: [house-words] "written off"` + word,
		`internal/api/problem.go:10: [house-words] "cell"` + word,
		`internal/api/problem.go:11: [house-words] "Want"` + word,
		`internal/api/problem.go:16: [house-words] "glossary"` + word,
		`internal/trackers/health.go:3: [house-words] "owe"` + word,
		`internal/trackers/page.go:4: [house-words] "owe"` + word,
		`internal/trackers/page.go:5: [house-words] "owe"` + word,
	})
}

func TestProblemTitle(t *testing.T) {
	const (
		one     = " [problem-title] a problem title of one sentence ends without a period. Drop it"
		several = " [problem-title] a problem title of two or more sentences ends each with a period. Add one"
	)
	assertFindings(t, check(t, "problem-title", fixtureRepo(t, "problem-title")), []string{
		"internal/api/problem.go:14:" + one,
		"internal/movesapi/movesapi.go:9:" + one,
		"internal/movesapi/movesapi.go:10:" + several,
	})
}

func TestProblemDetailFromError(t *testing.T) {
	const (
		baseline = "web/lint/problem-detail-baseline.json"
		detail   = " [problem-detail-from-error] a problem detail is a sentence for a person. Log the error and write the detail, per WRITING.md rule 17. " + baseline + " allows 1 here and the file has 4"
	)
	assertFindings(t, check(t, "problem-detail-from-error", fixtureRepo(t, "problem-detail-from-error")), []string{
		"internal/rootsapi/rootsapi.go:1: [problem-detail-from-error] " + baseline + " allows 1 details built from an error here and the file has 0. Remove it",
		"internal/worksapi/worksapi.go:12:" + detail,
		"internal/worksapi/worksapi.go:16:" + detail,
		"internal/worksapi/worksapi.go:18:" + detail,
		"internal/worksapi/worksapi.go:25:" + detail,
		baseline + ":1: [problem-detail-from-error] internal/gone/gone.go no longer exists. Remove its entry",
	})
}

func TestGlossaryFormat(t *testing.T) {
	const rule = " [glossary-format] "
	assertFindings(t, check(t, "glossary-format", fixtureRepo(t, "glossary-format")), []string{
		"GLOSSARY.md:8:" + rule + "**Edition** has 3 sentences. Define it in two and move the rules to its spec or ADR",
		"GLOSSARY.md:13:" + rule + "**Cell** has 2 sentences now. Remove it from web/lint/glossary-long.json",
		"GLOSSARY.md:18:" + rule + `**Tier** has no _In UI_ line. Add one before _Avoid_, or "_In UI_: none" for a term no screen shows`,
		"GLOSSARY.md:25:" + rule + "**Quality** has its _In UI_ line after _Avoid_. Move it above",
		"GLOSSARY.md:29:" + rule + `**Revision** has an empty _In UI_ line. Write the words a screen uses, or "none"`,
		"GLOSSARY.md:35:" + rule + "**Score** has 2 _In UI_ lines. Keep one",
		"web/lint/glossary-long.json:1:" + rule + `GLOSSARY.md has no entry "Hub". Remove it`,
	})
}

func TestProcessGlobals(t *testing.T) {
	const (
		stream = " is process-global; draw from the subsystem's seeded stream from its Node"
		logger = " is process-global; log through the *slog.Logger the Node hands the subsystem"
		config = " is process-global; read the value from the Node's Config"
		listen = " is process-global; bind through the Node so readiness reports the address"
		client = " is process-global; build an *http.Client from the Node's config"
		serve  = " is process-global; serve on a listener the Node binds"
		mux    = " is process-global; register an operation with api.Register"
	)
	assertFindings(t, check(t, "process-globals", fixtureRepo(t, "process-globals")), []string{
		"internal/media/media.go:4: [process-globals] package log" + logger,
		"internal/media/media.go:6: [process-globals] package math/rand" + stream,
		"internal/media/media.go:14: [process-globals] math/rand/v2.IntN" + stream,
		"internal/media/media.go:15: [process-globals] math/rand/v2.NewPCG" + stream,
		"internal/media/media.go:16: [process-globals] math/rand/v2.N" + stream,
		"internal/media/media.go:17: [process-globals] math/rand/v2.NewChaCha8" + stream,
		"internal/media/media.go:20: [process-globals] os.Getenv" + config,
		"internal/media/media.go:21: [process-globals] os.LookupEnv" + config,
		"internal/media/media.go:22: [process-globals] os.Environ" + config,
		"internal/media/media.go:24: [process-globals] log/slog.Info" + logger,
		"internal/media/media.go:25: [process-globals] log/slog.SetDefault" + logger,
		"internal/media/media.go:29: [process-globals] net.Listen" + listen,
		"internal/media/media.go:30: [process-globals] net.ListenPacket" + listen,
		"internal/media/media.go:31: [process-globals] net.ListenConfig" + listen,
		"internal/media/media.go:33: [process-globals] net/http.Get" + client,
		"internal/media/media.go:34: [process-globals] net/http.DefaultClient" + client,
		"internal/media/media.go:35: [process-globals] net/http.ListenAndServe" + serve,
		"internal/media/media.go:37: [process-globals] net/http.Handle" + mux,
		"internal/media/media.go:38: [process-globals] net/http.HandleFunc" + mux,
		"internal/media/media.go:39: [process-globals] net/http.DefaultServeMux" + mux,
		"internal/media/shadow.go:15: [process-globals] os.Getenv" + config,
		"internal/media/shadow.go:16: [process-globals] net/http.Post" + client,
		"internal/seed/seed.go:3: [process-globals] package math/rand" + stream,
	})
}

func TestInstallMarker(t *testing.T) {
	const (
		read  = " [install-marker] install.Read named outside its owners; ProcessEnv reads the marker once; use Env.Install"
		write = " [install-marker] install.Write named outside its owners; only whoever places a binary writes its marker"
	)
	assertFindings(t, check(t, "install-marker", fixtureRepo(t, "install-marker")), []string{
		"cmd/slipstream/main.go:5:" + write,
		"fakes/world/programs.go:7:" + read,
		"internal/node/launch.go:7:" + write,
		"internal/node/node.go:11:" + read,
		"internal/node/node.go:17:" + write,
		"internal/node/node.go:19:" + read,
		"internal/nodes/nodes.go:5:" + read,
		"internal/updates/adopt.go:7:" + write,
	})
}

func TestDesktopConfined(t *testing.T) {
	const linux = " in a file the Linux build compiles; constrain it to windows || darwin"
	assertFindings(t, check(t, "desktop-confined", fixtureRepo(t, "desktop-confined")), []string{
		"internal/api/api_test.go:3: [desktop-confined] imports the desktop package, which only internal/node/app.go imports",
		"internal/media/media.go:3: [desktop-confined] imports fyne.io/systray outside internal/node/internal/desktop",
		"internal/node/internal/desktop/menu.go:3: [desktop-confined] imports fyne.io/systray" + linux,
		"internal/node/internal/desktop/notwindows.go:8: [desktop-confined] imports fyne.io/systray/internal/generated/menu" + linux,
		"internal/node/run.go:6: [desktop-confined] imports the desktop package, which only internal/node/app.go imports",
	})
}

func TestAppMain(t *testing.T) {
	const only = " [app-main] imports %s; the trampoline imports only std and golang.org/x/sys"
	files := " [app-main] the trampoline holds only main.go, launch_windows.go, launch_darwin.go"
	assertFindings(t, check(t, "app-main", fixtureRepo(t, "app-main")), []string{
		"cmd/slipstream-app/helper.go:1:" + files,
		"cmd/slipstream-app/launch_windows.go:4:" + fmt.Sprintf(only, "C"),
		"cmd/slipstream-app/launch_windows.go:7:" + fmt.Sprintf(only, "github.com/example/shell"),
		"cmd/slipstream-app/main.go:6:" + fmt.Sprintf(only, "example.com/app/internal/buildinfo"),
		"cmd/slipstream-app/stub_amd64.s:1:" + files,
	})
}

func TestAppMainWithoutMain(t *testing.T) {
	repo := fixtureRepo(t, "app-main")
	cmd := exec.CommandContext(t.Context(), "git", "rm", "-q", "-r", "-f", "cmd/slipstream-app/main.go", "cmd/slipstream-app/helper.go", "cmd/slipstream-app/stub_amd64.s", "cmd/slipstream-app/launch_windows.go")
	cmd.Dir = repo.Root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git rm: %v\n%s", err, out)
	}
	assertFindings(t, check(t, "app-main", repo), []string{
		"cmd/slipstream-app/main.go:1: [app-main] does not exist",
	})
}

func TestConfigSections(t *testing.T) {
	assertFindings(t, check(t, "config-sections", fixtureRepo(t, "config-sections")), []string{
		"fakes/contenttypes/music/music.go:9: [config-sections] DefaultTimings is never called by internal/node/config.go; wire the section into node.Config",
		"internal/contenttypes/tv/tv.go:5: [config-sections] DefaultEndpoints is never called by internal/node/config.go; wire the section into node.Config",
		"internal/media/media.go:5: [config-sections] DefaultSettings is never called by internal/node/config.go; wire the section into node.Config",
		"internal/node/timings.go:9: [config-sections] engine.DefaultSettings called outside internal/node/config.go; read the section from the Node's Config",
		"internal/tmdb/client.go:3: [config-sections] DefaultEndpoints called outside internal/node/config.go; read the section from the Node's Config",
		"internal/torrent/engine/engine.go:9: [config-sections] DefaultTimings is never called by internal/node/config.go; wire the section into node.Config",
	})
}

func TestConfigWriter(t *testing.T) {
	assertFindings(t, check(t, "config-writer", fixtureRepo(t, "config-writer")), []string{
		"internal/node/settings.go:12: [config-writer] WriteFile writes config.yaml; change keys through config.Edit",
		"internal/node/settings.go:15: [config-writer] Write writes config.yaml; change keys through config.Edit",
		"internal/node/settings.go:19: [config-writer] WriteFile writes config.yaml; change keys through config.Edit",
	})
}

func TestCredentialColumns(t *testing.T) {
	assertFindings(t, check(t, "credential-columns", fixtureRepo(t, "credential-columns")), []string{
		"internal/archive/schema/00001_archive.sql:4: [credential-columns] archive_feed.token holds a credential in plain text; seal it as token_sealed or keep only its digest as token_hash",
		"internal/vault/schema/00001_vault.sql:4: [credential-columns] vault_login.password holds a credential in plain text; seal it as password_sealed or keep only its digest as password_hash",
		"internal/vault/schema/00002_vault_cookie.sql:2: [credential-columns] vault_login.tracker_cookie holds a credential in plain text; seal it as tracker_cookie_sealed or keep only its digest as tracker_cookie_hash",
	})
}

func TestMigrationVersions(t *testing.T) {
	repo := fixtureRepo(t, "migration-versions")
	untracked := filepath.Join(repo.Root, "internal", "library", "schema", "00003_untracked.sql")
	if err := os.WriteFile(untracked, []byte("-- +goose Down\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertFindings(t, check(t, "migration-versions", repo), []string{
		"internal/library/schema/00002_library_tags.sql:1: [migration-versions] version 2 is also 00002_library_genres.sql",
		"internal/library/schema/00004_library_rename.sql:1: [migration-versions] version 4 follows 2; version 3 is missing",
		"internal/library/schema/00005_library_down.sql:4: [migration-versions] -- +goose Down found; migrations are forward-only (ADR 0015)",
		"internal/library/schema/00006_Library-Size.sql:1: [migration-versions] name must be NNNNN_slug.sql",
		"internal/library/schema/6_library_size.sql:1: [migration-versions] name must be NNNNN_slug.sql",
		"internal/media/schema/00002_media_late.sql:1: [migration-versions] version 2 follows 0; version 1 is missing",
	})
}

func TestQueryOrder(t *testing.T) {
	assertFindings(t, check(t, "query-order", fixtureRepo(t, "query-order")), []string{
		"internal/library/queries/library.sql:4: [query-order] ListWorks returns many rows without a top-level ORDER BY",
		"internal/library/queries/library.sql:15: [query-order] AnyWork uses LIMIT without a top-level ORDER BY",
		"internal/library/queries/library.sql:18: [query-order] ListRecentWorks returns many rows without a top-level ORDER BY",
		"internal/library/queries/library.sql:23: [query-order] ListRankedWorks returns many rows without a top-level ORDER BY",
		"internal/library/queries/library.sql:42: [query-order] ListFirstWorks returns many rows without a top-level ORDER BY",
		"internal/library/queries/library.sql:42: [query-order] ListFirstWorks uses LIMIT without a top-level ORDER BY",
	})
}

func TestSQLConfined(t *testing.T) {
	const statement = " outside generated queries; add the statement to queries/*.sql"
	const outside = " outside internal/storage and generated queries"
	assertFindings(t, check(t, "sql-confined", fixtureRepo(t, "sql-confined")), []string{
		"internal/media/late_header.go:5: [sql-confined] import database/sql" + outside,
		"internal/media/media.go:7: [sql-confined] import github.com/pressly/goose/v3" + outside,
		"internal/media/media.go:8: [sql-confined] import modernc.org/sqlite/lib" + outside,
		"internal/media/media.go:17: [sql-confined] PrepareContext" + statement,
		"internal/media/media.go:19: [sql-confined] QueryContext" + statement,
		"internal/media/mock.go:5: [sql-confined] import database/sql" + outside,
		"internal/media/mock.go:7: [sql-confined] ExecContext" + statement,
		"internal/storage/example/clip/clip.go:15: [sql-confined] ExecContext" + statement,
		"internal/storage/storagetest/audit.go:3: [sql-confined] import database/sql" + outside,
	})
}

func TestSqlcGenerated(t *testing.T) {
	const (
		typedID = " give the column a typed id override in sqlc.yaml"
		at      = " _at columns map to storage.Time"
		outside = " generated output outside <owner>/internal/db; set out: internal/db in the owner's sqlc.yaml"
	)
	assertFindings(t, check(t, "sqlc-generated", fixtureRepo(t, "sqlc-generated")), []string{
		"internal/library/db/models.go:1: [sqlc-generated]" + outside,
		"internal/library/internal/db/models.go:15: [sqlc-generated]" + typedID,
		"internal/library/internal/db/models.go:16: [sqlc-generated]" + typedID,
		"internal/library/internal/db/models.go:17: [sqlc-generated]" + typedID,
		"internal/library/internal/db/models.go:18: [sqlc-generated]" + typedID,
		"internal/library/internal/db/models.go:21: [sqlc-generated]" + at,
		"internal/library/internal/db/models.go:22: [sqlc-generated]" + at,
		"internal/library/internal/db/models.go:23: [sqlc-generated]" + at,
		"internal/library/internal/db/models.go:24: [sqlc-generated]" + at,
		"internal/library/internal/db/works.sql.go:20: [sqlc-generated]" + typedID,
		"internal/media/internal/db/models.go:1: [sqlc-generated]" + outside,
		"internal/media/internal/db/models.go:8: [sqlc-generated]" + at,
	})
}

func TestHumaConfined(t *testing.T) {
	const outside = " huma imported outside internal/api; register operations with api.Register"
	assertFindings(t, check(t, "huma-confined", fixtureRepo(t, "huma-confined")), []string{
		"fakes/web/web.go:3: [huma-confined]" + outside,
		"internal/api/apitest/walk.go:3: [huma-confined]" + outside,
		"internal/nodes/nodes_test.go:3: [huma-confined]" + outside,
		"internal/nodes/nodesapi/routes.go:6: [huma-confined]" + outside,
	})
}

func TestRegexp2Confined(t *testing.T) {
	const outside = " regexp2 imported outside internal/regex; compile with regex.Compile"
	assertFindings(t, check(t, "regexp2-confined", fixtureRepo(t, "regexp2-confined")), []string{
		"cmd/arr-sync/tables.go:6: [regexp2-confined]" + outside,
		"internal/cardigann/template.go:3: [regexp2-confined]" + outside,
	})
}

func TestMailConfined(t *testing.T) {
	const outside = " go-mail imported outside internal/mail; send through a mail.Sender"
	assertFindings(t, check(t, "mail-confined", fixtureRepo(t, "mail-confined")), []string{
		"fakes/smtp/smtp_test.go:3: [mail-confined]" + outside,
		"internal/identity/emails.go:6: [mail-confined]" + outside,
		"internal/mail/mailtest/mailtest.go:3: [mail-confined]" + outside,
	})
}

func TestPortsConfined(t *testing.T) {
	const (
		kit   = " imported by a port, which imports only internal/ports/port and the families under internal/ports/internal"
		sends = " used by a port; send through the port.Indexer the framework passes"
	)
	assertFindings(t, check(t, "ports-confined", fixtureRepo(t, "ports-confined")), []string{
		"internal/indexers/indexers.go:4: [ports-confined] internal/ports/all imported by internal/indexers, which reads ports only through port.Catalog",
		"internal/ports/hdbits/hdbits.go:7: [ports-confined] internal/cardigann imported by a port; a port reaches the Node through internal/ports/port",
		"internal/ports/hdbits/hdbits.go:9: [ports-confined] internal/ports/norbits" + kit,
		"internal/ports/hdbits/hdbits.go:11: [ports-confined] internal/searching imported by a port; a port reaches the Node through internal/ports/port",
		"internal/ports/hdbits/hdbits.go:17: [ports-confined] net/http.Client" + sends,
		"internal/ports/hdbits/hdbits.go:18: [ports-confined] net.Dialer" + sends,
		"internal/ports/hdbits/hdbits.go:21: [ports-confined] net/http.Get" + sends,
		"internal/ports/internal/gazelle/gazelle.go:5: [ports-confined] net/http.NewRequest" + sends,
		"internal/ports/norbits/norbits.go:3: [ports-confined] internal/ports/all" + kit,
		"internal/ports/port/port.go:4: [ports-confined] internal/ports/all imported by internal/ports/port, which no port may depend on",
		"internal/searching/native.go:3: [ports-confined] internal/ports/port imported by the Node's searching; it runs ports through Config.Native",
	})
}

func TestSides(t *testing.T) {
	const (
		store = "; a job carries what the Node needs"
		wire  = " [sides] the generated search service imported outside the Node runtime; call it through searching.Remote"
	)
	assertFindings(t, check(t, "sides", fixtureRepo(t, "sides")), []string{
		"internal/grabs/search.go:4:" + wire,
		"internal/indexers/job.go:3:" + wire,
		"internal/searching/internal/torznab/torznab.go:3: [sides] internal/storage imported by the Node's searching" + store,
		"internal/searching/jobs_test.go:5: [sides] internal/storage/storagetest imported by the Node's searching" + store,
		"internal/searching/store.go:4: [sides] internal/indexers imported by the Node's searching" + store,
		"internal/searching/store.go:5: [sides] internal/searching/internal/db imported by the Node's searching" + store,
		"internal/searching/store.go:6: [sides] internal/storage imported by the Node's searching" + store,
	})
}

func TestTargetsApplyConfined(t *testing.T) {
	const outside = " targets.Apply outside internal/files; save a Change with files.Change, which refills the Works it touches"
	assertFindings(t, check(t, "targets-apply-confined", fixtureRepo(t, "targets-apply-confined")), []string{
		"internal/files/filestest/filestest.go:5: [targets-apply-confined]" + outside,
		"internal/targetsapi/profiles.go:12: [targets-apply-confined]" + outside,
	})
}

func TestWebauthnConfined(t *testing.T) {
	const outside = " go-webauthn imported outside internal/identity/passkey; run ceremonies through passkey.Ceremonies"
	assertFindings(t, check(t, "webauthn-confined", fixtureRepo(t, "webauthn-confined")), []string{
		"internal/identity/passkey/passkeytest/passkeytest.go:3: [webauthn-confined]" + outside,
		"internal/identity/passkeys.go:6: [webauthn-confined]" + outside,
		"internal/identityapi/passkeys.go:3: [webauthn-confined]" + outside,
	})
}

func TestDensityRetired(t *testing.T) {
	const retired = " [density-retired] density retired with the kit; use the phone: variant or useShell()"
	assertFindings(t, check(t, "density-retired", fixtureRepo(t, "density-retired")), []string{
		"web/src/shell/frame.tsx:1:" + retired,
		"web/src/shell/frame.tsx:3:" + retired,
		"web/src/styles.css:2:" + retired,
		"web/src/ui/row.tsx:2:" + retired,
	})
}

func TestKitMaterials(t *testing.T) {
	const material = " [kit-materials] data-role is the kit's material attribute; name this attribute after what it holds"
	assertFindings(t, check(t, "kit-materials", fixtureRepo(t, "kit-materials")), []string{
		"web/src/diagram/art.tsx:1:" + material,
		"web/src/diagram/art.tsx:2:" + material,
		"web/src/diagram/diagram.css:2:" + material,
	})
}

func TestRoutesPlacement(t *testing.T) {
	assertFindings(t, check(t, "routes-placement", fixtureRepo(t, "routes-placement")), []string{
		"internal/nodes/nodes.go:6: [routes-placement] api.RegisterStream outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:13: [routes-placement] api.Register outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:19: [routes-placement] api.Register outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:22: [routes-placement] api.Register outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:24: [routes-placement] api.RegisterStream outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:27: [routes-placement] api.Register outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:28: [routes-placement] api.RegisterStream outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:29: [routes-placement] api.Register outside <owner>api.Routes",
		"internal/nodes/nodesapi/routes.go:35: [routes-placement] api.Register outside <owner>api.Routes",
		"internal/tmdb/api/routes.go:6: [routes-placement] api.Register outside <owner>api.Routes",
	})
}

func TestSurfaceWired(t *testing.T) {
	assertFindings(t, check(t, "surface-wired", fixtureRepo(t, "surface-wired")), []string{
		"internal/nodes/nodes.go:16: [surface-wired] nodes.ChangedEvent is not listed in surface.Events",
		"internal/nodes/nodes.go:19: [surface-wired] nodes.RemovedEvent is not listed in surface.Events",
		"internal/nodes/nodesapi/routes.go:3: [surface-wired] nodesapi.Routes is never mounted in internal/node/surface",
	})
}

func TestSurfaceWiredWithoutSurface(t *testing.T) {
	repo := fixtureRepo(t, "surface-wired")
	if err := os.RemoveAll(filepath.Join(repo.Root, "internal", "node")); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "git", "add", "-A")
	cmd.Dir = repo.Root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	assertFindings(t, check(t, "surface-wired", repo), []string{
		"internal/identity/identity.go:7: [surface-wired] identity.SessionsChangedEvent is not listed in surface.Events",
		"internal/identity/identityapi/routes.go:3: [surface-wired] identityapi.Routes is never mounted in internal/node/surface",
		"internal/live/liveapi/routes.go:3: [surface-wired] liveapi.Routes is never mounted in internal/node/surface",
		"internal/nodes/nodes.go:15: [surface-wired] nodes.ListedEvent is not listed in surface.Events",
		"internal/nodes/nodes.go:16: [surface-wired] nodes.ChangedEvent is not listed in surface.Events",
		"internal/nodes/nodes.go:19: [surface-wired] nodes.RemovedEvent is not listed in surface.Events",
		"internal/nodes/nodesapi/routes.go:3: [surface-wired] nodesapi.Routes is never mounted in internal/node/surface",
	})
}

func TestLinkConfined(t *testing.T) {
	const (
		connect = " [link-confined] connectrpc.com/connect imported outside the Node link; call the service through its rpc descriptor"
		link    = " [link-confined] internal/link imported outside the Node runtime; call the service through its rpc descriptor"
	)
	assertFindings(t, check(t, "link-confined", fixtureRepo(t, "link-confined")), []string{
		"fakes/world/world.go:4:" + connect,
		"internal/node/node.go:4:" + connect,
		"internal/node/node.go:11: [link-confined] nodev1connect.RegisterSyncServiceHandler called outside the Node link; call the service through its rpc descriptor",
		"internal/node/surface/surface.go:3:" + link,
		"internal/role/roletest/roletest.go:6:" + link,
		"internal/search/client.go:12:" + connect,
		"internal/search/client.go:17: [link-confined] linkv1connect.NewLinkServiceClient called outside the Node link; call the service through its rpc descriptor",
		"internal/search/search_test.go:6:" + connect,
		"internal/search/transport.go:4: [link-confined] github.com/libp2p/go-yamux/v5 imported outside the Node link; call the service through its rpc descriptor",
		"internal/search/transport.go:5: [link-confined] golang.org/x/net/http2 imported outside the Node link; call the service through its rpc descriptor",
		"internal/search/transport.go:7:" + link,
	})
}

func TestRoleDefsWired(t *testing.T) {
	assertFindings(t, check(t, "role-defs-wired", fixtureRepo(t, "role-defs-wired")), []string{
		"internal/converting/converting.go:5: [role-defs-wired] internal/converting.Def is not held in internal/node",
		"internal/downloading/downloading.go:5: [role-defs-wired] internal/downloading.Def is not served in internal/node",
		"internal/fetching/fetching.go:6: [role-defs-wired] role downloading is declared twice",
		"internal/fetching/fetching.go:7: [role-defs-wired] internal/fetching.Named names its Role without a role constant",
		"internal/moving/moving.go:5: [role-defs-wired] internal/moving.Def is not served in internal/node's startController",
		"internal/relaying/relaying.go:5: [role-defs-wired] internal/relaying.Def is not held in internal/node's heldRoles",
		"internal/sharing/sharing.go:5: [role-defs-wired] internal/sharing.Def names its Role without a role constant",
	})
}

func TestFakesWired(t *testing.T) {
	assertFindings(t, check(t, "fakes-wired", fixtureRepo(t, "fakes-wired")), []string{
		"fakes/contenttypes/movie/moviemeta/moviemeta.go:5: [fakes-wired] fakes/contenttypes/movie/moviemeta.Fake is not listed in fakes/world",
		"fakes/contenttypes/movie/posters/posters.go:1: [fakes-wired] fakes/contenttypes/movie/posters declares no var Fake fake.Spec",
		"fakes/tmdb/doc.go:3: [fakes-wired] fakes/tmdb declares no var Fake fake.Spec",
		"fakes/torznab/torznab.go:7: [fakes-wired] fakes/torznab.Fake is not listed in fakes/world",
		"fakes/tracker/tracker_windows.go:5: [fakes-wired] fakes/tracker declares var Fake fake.Spec more than once",
	})
}

func TestOfflineFakes(t *testing.T) {
	assertFindings(t, check(t, "offline-fakes", fixtureRepo(t, "offline-fakes")), []string{
		"docs/offline-boundaries.md:5: [offline-fakes] row 1 names fake-tmdb, which no fake.Spec in fakes/world has",
		"docs/offline-boundaries.md:6: [offline-fakes] row 2 names package fakes/gone, which holds no tracked file",
		"docs/offline-boundaries.md:9: [offline-fakes] row 5 has 4 cells, expected 6",
		"fakes/world/fakes.go:12: [offline-fakes] fake.Spec tmdb is listed in fakes/world but no row of docs/offline-boundaries.md names it",
		"fakes/world/fakes.go:15: [offline-fakes] the Name of fakes/dyn.Fake is not a string literal or constant",
	})
}

func TestConformanceSuites(t *testing.T) {
	assertFindings(t, check(t, "conformance-suites", fixtureRepo(t, "conformance-suites")), []string{
		"fakes/music/music.go:7: [conformance-suites] conformance/musicbrainz declares no func Run",
		"fakes/music/music.go:7: [conformance-suites] conformance/musicbrainz/online_test.go is missing or not built only under //go:build online",
		"fakes/music/music.go:7: [conformance-suites] no test in fakes/music calls conformance/musicbrainz.Run",
		"fakes/other/other.go:7: [conformance-suites] fake.OnlineSuite takes a string literal naming its suite under conformance/",
		"fakes/radarr/radarr.go:5: [conformance-suites] conformance/radarr declares no func Run",
		"fakes/radarr/radarr.go:5: [conformance-suites] conformance/radarr/online_test.go is missing or not built only under //go:build online",
		"fakes/radarr/radarr.go:5: [conformance-suites] no test in fakes/radarr calls conformance/radarr.Run",
	})
}

func TestDeadlineWaits(t *testing.T) {
	const (
		until    = " in the end-to-end tier; wait on a condition with worldtest.Until or on a record with events.Wait"
		context  = " in the end-to-end tier; take the context from worldtest.Context"
		unlinked = " without an issue link; a flaky test gets an issue first"
	)
	assertFindings(t, check(t, "deadline-waits", fixtureRepo(t, "deadline-waits")), []string{
		"cmd/fakeworld/fakeworld_test.go:9: [deadline-waits] time.Sleep" + until,
		"conformance/tmdb/online_test.go:8: [deadline-waits] t.Skip" + unlinked,
		"e2e/first_run_test.go:10: [deadline-waits] time.Sleep" + until,
		"e2e/first_run_test.go:11: [deadline-waits] time.After" + until,
		"e2e/first_run_test.go:12: [deadline-waits] context.Background" + context,
		"e2e/first_run_test.go:13: [deadline-waits] context.TODO" + context,
		"e2e/first_run_test.go:14: [deadline-waits] (*testing.T).Context" + context,
		"e2e/first_run_test.go:16: [deadline-waits] t.Skip" + unlinked,
		"e2e/first_run_test.go:17: [deadline-waits] t.Skipf" + unlinked,
		"e2e/first_run_test.go:20: [deadline-waits] t.Skip" + unlinked,
		"e2e/first_run_test.go:21: [deadline-waits] t.SkipNow" + unlinked,
		"e2e/first_run_test.go:22: [deadline-waits] (*testing.T).Context" + context,
		"e2e/first_run_test.go:26: [deadline-waits] (*testing.B).Context" + context,
		"e2e/first_run_test.go:31: [deadline-waits] tb.Skip" + unlinked,
		"e2e/helpers.go:10: [deadline-waits] time.NewTicker" + until,
		"e2e/helpers.go:13: [deadline-waits] (*testing.T).Context" + context,
		"e2e/helpers.go:14: [deadline-waits] time.Tick" + until,
		"fakes/events/log.go:5: [deadline-waits] time.Sleep" + until,
		"fakes/world/world.go:9: [deadline-waits] time.NewTimer" + until,
		"fakes/world/world.go:10: [deadline-waits] time.AfterFunc" + until,
		"fakes/world/world.go:12: [deadline-waits] context.Background" + context,
		"fakes/world/worldtest/launch.go:5: [deadline-waits] time.Sleep" + until,
	})
}

func TestWebLayout(t *testing.T) {
	const (
		route   = " signed-in pages live under web/src/routes/_app/ or web/src/routes/portal/; a public route is listed in web-layout"
		browser = " browser tests live under web/e2e/"
		comp    = " web tests live under web/src/; browser tests are web/e2e/*.spec.ts"
		apart   = " web/harness/ imports nothing from web/src/ or web/e2e/"
	)
	assertFindings(t, check(t, "web-layout", fixtureRepo(t, "web-layout")), []string{
		"web/e2e/x.test.ts:1: [web-layout]" + comp,
		"web/harness/bin/sign-in.ts:2: [web-layout]" + apart,
		"web/harness/manifest.ts:4: [web-layout]" + apart,
		"web/harness/routes/index.ts:1: [web-layout] web/harness/ is a library and holds no routes",
		"web/harness/sign-in.spec.ts:1: [web-layout]" + browser,
		"web/harness/sign-in.test.ts:1: [web-layout]" + comp,
		"web/src/app.tsx:3: [web-layout] the app never imports web/harness/",
		"web/src/routes/admin/users.tsx:1: [web-layout]" + route,
		"web/src/routes/movies.tsx:1: [web-layout]" + route,
		"web/src/routes/portals/home.tsx:1: [web-layout]" + route,
		"web/src/routes/setup.test.ts:1: [web-layout]" + route,
		"web/src/x.spec.ts:1: [web-layout]" + browser,
		"web/x.test.tsx:1: [web-layout]" + comp,
	})
}

func TestContentTypeConfined(t *testing.T) {
	const (
		facet   = "; ask its facet instead"
		surface = "internal/node/surface/surface.go:6: [content-type-confined] surface depends on internal/contenttype; the API document must not vary with registered Content Types"
	)
	assertFindings(t, check(t, "content-type-confined", fixtureRepo(t, "content-type-confined")), []string{
		"internal/contenttypes/book/book.go:7: [content-type-confined] contenttype.Define takes the Content Type id as a string literal",
		"internal/contenttypes/tv/tv.go:5: [content-type-confined] Content Type tv imports Content Type movie; Content Types never import each other",
		"internal/library/types.go:5: [content-type-confined] contenttype.Define outside a Content Type package",
		surface,
		"internal/search/plan.go:7: [content-type-confined] core imports fakes/contenttypes/music; reach a Content Type through its facet",
		"internal/search/plan.go:13: [content-type-confined] identifier music names Content Type music",
		"internal/works/api.go:3: [content-type-confined] identifier musicTracks names Content Type music",
		"internal/works/api.go:5: [content-type-confined] identifier HTTPMovieClient names Content Type movie",
		"internal/works/api.go:7: [content-type-confined] identifier tv_shows names Content Type tv",
		"internal/works/api.go:9: [content-type-confined] identifier musicTracks names Content Type music",
		"internal/works/tree.go:5: [content-type-confined] core names Content Type music" + facet,
		"internal/works/tree.go:7: [content-type-confined] core names Content Type tv" + facet,
		"internal/works/works_test.go:7: [content-type-confined] core names Content Type tv" + facet,
		"web/src/works/badge.tsx:4: [content-type-confined] core names Content Type music" + facet,
		"web/src/works/kinds.ts:4: [content-type-confined] core names Content Type movie" + facet,
		"web/src/works/kinds.ts:4: [content-type-confined] core names Content Type music" + facet,
		"web/src/works/kinds.ts:4: [content-type-confined] core names Content Type tv" + facet,
		"web/src/works/kinds.ts:6: [content-type-confined] core names Content Type movie" + facet,
		"web/src/works/kinds.ts:6: [content-type-confined] core names Content Type tv" + facet,
		"web/src/works/kinds.ts:7: [content-type-confined] core names Content Type tv" + facet,
	})
}

func TestMainsMatch(t *testing.T) {
	const extra = "cmd/slipstream-e2e/flags.go:1: [mains-match] a main holds only main.go"
	cases := []struct {
		name    string
		e2eMain string
		want    []string
	}{
		{
			name: "differs",
			want: []string{
				extra,
				"cmd/slipstream-e2e/main.go:11: [mains-match] differs from cmd/slipstream/main.go beyond registering test Content Types",
			},
		},
		{
			name: "registers music",
			e2eMain: "package main\n\nimport (\n\t\"os\"\n\n\tm \"example.com/app/fakes/contenttypes/music\"\n\t\"example.com/app/internal/node\"\n)\n\n" +
				"func main() {\n\tos.Exit(node.Main(os.Args, m.Def))\n}\n",
			want: []string{extra},
		},
		{
			name:    "registers nothing",
			e2eMain: "package main\n\nimport (\n\t\"os\"\n\n\t\"example.com/app/internal/node\"\n)\n\nfunc main() {\n\tos.Exit(node.Main(os.Args))\n}\n",
			want: []string{
				extra,
				"cmd/slipstream-e2e/main.go:1: [mains-match] registers no test Content Type",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := fixtureRepo(t, "mains-match")
			if tc.e2eMain != "" {
				if err := os.WriteFile(filepath.Join(repo.Root, "cmd", "slipstream-e2e", "main.go"), []byte(tc.e2eMain), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			assertFindings(t, check(t, "mains-match", repo), tc.want)
		})
	}
}

func TestMainsMatchWithoutE2EMain(t *testing.T) {
	repo := fixtureRepo(t, "mains-match")
	cmd := exec.CommandContext(t.Context(), "git", "rm", "-q", "-r", "-f", "cmd/slipstream-e2e")
	cmd.Dir = repo.Root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git rm: %v\n%s", err, out)
	}
	assertFindings(t, check(t, "mains-match", repo), []string{
		"cmd/slipstream-e2e/main.go:1: [mains-match] does not exist",
	})
}

func TestVendorSynced(t *testing.T) {
	const resync = "; never edit a vendored copy, re-run scripts/vendor-anatomy"
	assertFindings(t, check(t, "vendor-synced", fixtureRepo(t, "vendor-synced")), []string{
		"web/vendor/kit/VENDORED.md:1: [vendor-synced] differs from .claude/skills/kit/VENDORED.md" + resync,
		"web/vendor/kit/kit/edited.mjs:1: [vendor-synced] differs from .claude/skills/kit/kit/edited.mjs" + resync,
		"web/vendor/kit/kit/extra.mjs:1: [vendor-synced] has no counterpart at .claude/skills/kit/kit/extra.mjs" + resync,
	})
}

func TestSubtitlesPure(t *testing.T) {
	const imported = " imported by a pure package; its caller does the IO and passes the result"
	assertFindings(t, check(t, "subtitles-pure", fixtureRepo(t, "subtitles-pure")), []string{
		"internal/media/speech/frames/frames.go:5: [subtitles-pure] time.Until in a pure package; take the time from the caller",
		"internal/subtitles/timing/align.go:5: [subtitles-pure] math/rand/v2" + imported,
		"internal/subtitles/timing/align.go:6: [subtitles-pure] net/http" + imported,
		"internal/subtitles/timing/align.go:10: [subtitles-pure] example.com/app/internal/storage" + imported,
		"internal/subtitles/timing/align.go:14: [subtitles-pure] os.Open in a pure package; only os error values are allowed",
		"internal/subtitles/timing/align.go:21: [subtitles-pure] time.Now in a pure package; take the time from the caller",
		"internal/subtitles/timing/align.go:21: [subtitles-pure] time.Since in a pure package; take the time from the caller",
	})
}

func TestSubtitlingSides(t *testing.T) {
	const holder = " imported by the Subtitles Role's holder side; each call carries what the holder needs"
	assertFindings(t, check(t, "subtitling-sides", fixtureRepo(t, "subtitling-sides")), []string{
		"internal/providers/subdl/subdl.go:3: [subtitling-sides] internal/subtitles/internal/db" + holder,
		"internal/subtitling/holder.go:4: [subtitling-sides] internal/storage" + holder,
		"internal/subtitling/holder.go:5: [subtitling-sides] internal/subtitles" + holder,
	})
}

func TestNetfactsSides(t *testing.T) {
	const node = " imported by a Node's network facts; take what a Node needs from the call or the intent"
	assertFindings(t, check(t, "netfacts-sides", fixtureRepo(t, "netfacts-sides")), []string{
		"internal/netfacts/gateway/gateway.go:3: [netfacts-sides] internal/nodes" + node,
		"internal/netfacts/netfacts.go:4: [netfacts-sides] internal/reachability" + node,
	})
}

func TestSidecarWriter(t *testing.T) {
	const outside = " outside the Keeper and the map drain; write rows for the Keeper to settle"
	assertFindings(t, check(t, "sidecar-writer", fixtureRepo(t, "sidecar-writer")), []string{
		"internal/subtitles/hook.go:6: [sidecar-writer] cfg.Storage called" + outside,
		"internal/subtitles/hook.go:6: [sidecar-writer] st.SidecarCalls" + outside,
		"internal/subtitles/other/maps.go:5: [sidecar-writer] storing.SidecarCallsOf" + outside,
	})
}

func TestOneWriter(t *testing.T) {
	const builder = " used outside decidein.go:runInput, decidein.go:rssInput, waits.go:waitInput; build it with runInput, rssInput, waitInput or rerunInput"
	assertFindings(t, check(t, "one-writer", fixtureRepo(t, "one-writer")), []string{
		"internal/grabs/decidein.go:11: [one-writer] decisionIn" + builder,
		"internal/grabs/dispatch.go:6: [one-writer] PaceDue used outside finish.go; pace the row through finishRun",
		"internal/grabs/dispatch.go:7: [one-writer] CancelLane used outside cancelqueue.go; cancel through CancelQueued",
		"internal/grabs/failures.go:7: [one-writer] afterFailure used outside failures.go:ruleOf; read a Code's rule with ruleOf",
		"internal/relaying:1: [one-writer] SetServed is used nowhere; update the one-writer table",
		"internal/subtitles/manual.go:5: [one-writer] stateOf used outside state.go:Outcome, manual.go:fileView; read a want's State through Outcome",
	})
}
