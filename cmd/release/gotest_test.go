package main

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func packages(paths ...string) []goPackage {
	pkgs := make([]goPackage, len(paths))
	for i, p := range paths {
		pkgs[i] = goPackage{path: p, tests: true}
	}
	return pkgs
}

// placed counts, by package, the shards that run it whole.
func placed(shards [][]goRun) map[string]int {
	count := map[string]int{}
	for _, runs := range shards {
		for _, r := range runs {
			if r.run != "" || r.skip != "" {
				continue
			}
			for _, p := range r.packages {
				count[p]++
			}
		}
	}
	return count
}

func TestPartitionPacksByTestFileSizeWithoutTimings(t *testing.T) {
	pkgs := []goPackage{
		{path: "cmd/release", tests: true, testBytes: 58},
		{path: "cmd/slipstream", tests: true, testBytes: 107},
		{path: "e2e", tests: true, testBytes: 329},
		{path: "fakes/tracker", tests: true, testBytes: 63},
		{path: "fakes/world/sim", tests: true, testBytes: 230},
		{path: "notests"},
	}
	shards := partition(pkgs, timings{}, 2, true)
	count := placed(shards)
	if len(count) != len(pkgs) || slices.ContainsFunc(slices.Collect(maps.Values(count)), func(n int) bool { return n != 1 }) {
		t.Fatalf("packages placed %v, want each of %d once", count, len(pkgs))
	}
	shardOf := map[string]int{}
	for i, runs := range shards {
		for _, r := range runs {
			for _, p := range r.packages {
				shardOf[p] = i + 1
			}
		}
	}
	if shardOf["e2e"] == shardOf["fakes/world/sim"] {
		t.Errorf("e2e and fakes/world/sim both run on shard %d of %v, want the two largest test files apart", shardOf["e2e"], shards)
	}
}

func TestPartitionPacksLongestFirst(t *testing.T) {
	for _, c := range []struct {
		name    string
		seconds map[string]float64
		pkgs    []string
		shards  int
		want    []string
	}{
		{"onto the emptiest shard", map[string]float64{"a": 10, "b": 6, "c": 5, "d": 4, "e": 3}, []string{"a", "b", "c", "d", "e"}, 2, []string{"a d", "b c e"}},
		{"listing a shard's longest package first", map[string]float64{"a": 1, "m": 5, "z": 10}, []string{"a", "m", "z"}, 1, []string{"z m a"}},
		{"weighing an unseen package as the mean", map[string]float64{"a": 9, "b": 3}, []string{"a", "b", "new"}, 2, []string{"a", "new b"}},
	} {
		past := timings{Packages: map[string]packageTimings{}}
		for p, secs := range c.seconds {
			past.Packages[p] = packageTimings{Seconds: secs}
		}
		var got []string
		for _, runs := range partition(packages(c.pkgs...), past, c.shards, true) {
			got = append(got, strings.Join(runs[0].packages, " "))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: shards = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestPartitionSplitsAHeavyPackageByItsTests(t *testing.T) {
	past := timings{Packages: map[string]packageTimings{
		"heavy": {Seconds: 90, Tests: map[string]float64{"TestA": 40, "TestB": 30, "TestC": 10, "TestD": 5, "TestE": 5}},
		"x":     {Seconds: 10},
		"y":     {Seconds: 10},
		"z":     {Seconds: 10},
	}}
	pkgs := packages("heavy", "x", "y", "z")
	shards := partition(pkgs, past, 3, true)
	if count := placed(shards); count["heavy"] != 0 || count["x"] != 1 || count["y"] != 1 || count["z"] != 1 {
		t.Fatalf("packages placed whole %v, want x, y and z once and heavy split", count)
	}
	parts := splitParts(t, shards)
	if len(parts) != 3 {
		t.Fatalf("heavy splits into %v, want 3 parts", parts)
	}
	for _, name := range append(slices.Collect(maps.Keys(past.Packages["heavy"].Tests)), "TestNew") {
		if n := timesRun(parts, name); n != 1 {
			t.Errorf("the parts of heavy run %s %d times, want once", name, n)
		}
	}
	if whole := partition(pkgs, past, 3, false); placed(whole)["heavy"] != 1 {
		t.Errorf("without splitTests heavy is placed %d times whole, want once", placed(whole)["heavy"])
	}
}

func TestPartitionSpreadsTestsTheTimingsHaveNotSeen(t *testing.T) {
	timed := map[string]float64{"TestA": 10, "TestB": 10, "TestC": 10, "TestD": 10}
	past := timings{Packages: map[string]packageTimings{"heavy": {Seconds: 40, Tests: timed}, "x": {Seconds: 1}}}
	pkgs := packages("heavy", "x")
	pkgs[0].testNames = []string{"TestA", "TestB", "TestC", "TestD", "TestN1", "TestN2", "TestN3", "TestN4"}
	parts := splitParts(t, partition(pkgs, past, 2, true))
	if len(parts) != 2 {
		t.Fatalf("heavy splits into %v, want 2 parts", parts)
	}
	for _, name := range pkgs[0].testNames {
		if n := timesRun(parts, name); n != 1 {
			t.Errorf("the parts of heavy run %s %d times, want once", name, n)
		}
	}
	for _, p := range parts {
		var fresh int
		for _, name := range pkgs[0].testNames[4:] {
			if timesRun([]goRun{p}, name) == 1 {
				fresh++
			}
		}
		if fresh != 2 {
			t.Errorf("part %v runs %d of the 4 untimed tests, want 2", p.args(), fresh)
		}
	}
}

func TestPartitionSplitsAPackageLongerThanAShardCanSpread(t *testing.T) {
	past := timings{CPUs: 4, Packages: map[string]packageTimings{
		"node": {Seconds: 144, Tests: map[string]float64{"TestA": 50, "TestB": 50, "TestC": 44}},
	}}
	pkgs := packages("node")
	for i := range 99 {
		p := fmt.Sprintf("p%02d", i)
		past.Packages[p] = packageTimings{Seconds: 4}
		pkgs = append(pkgs, goPackage{path: p, tests: true})
	}
	shards := partition(pkgs, past, 2, true)
	if count := runCounts(shards); count["node"] != 1 || placed(shards)["node"] != 0 {
		t.Errorf("node, 144 s of 540 on two 4-CPU shards, runs %v, want it split across both", shards)
	}
	if past.CPUs = 1; placed(partition(pkgs, past, 2, true))["node"] != 1 {
		t.Error("node, within one shard's share on one CPU, was split")
	}
}

func TestPartitionKeepsEachPartUnderTheLimit(t *testing.T) {
	limit := partLimit.Seconds()
	evenly := func(n int, each float64) map[string]float64 {
		tests := map[string]float64{}
		for i := range n {
			tests[fmt.Sprintf("Test%02d", i)] = each
		}
		return tests
	}
	for _, c := range []struct {
		name   string
		tests  map[string]float64
		timed  bool
		shards int
		parts  int
	}{
		{"past the limit over five shards, into more parts than shards", evenly(40, 0.19*limit), true, 5, 8},
		{"past the limit on one shard", evenly(4, 2*limit/3), true, 1, 4},
		{"with one test past the limit, which takes a part of its own", map[string]float64{"TestBig": 1.2 * limit, "TestA": 0.1 * limit, "TestB": 0.1 * limit, "TestC": 0.1 * limit}, true, 1, 2},
		{"weighed by its bytes, whole on one shard", evenly(4, 1), false, 1, 0},
	} {
		pkgs := packages("heavy", "x")
		pkgs[0].testNames = slices.Sorted(maps.Keys(c.tests))
		pkgs[0].testBytes, pkgs[1].testBytes = 1e9, 1
		past := timings{Packages: map[string]packageTimings{}}
		if c.timed {
			past.Packages["heavy"] = packageTimings{Seconds: sumOf(c.tests), Tests: c.tests}
			past.Packages["x"] = packageTimings{Seconds: 1}
		}
		parts := packageParts(partition(pkgs, past, c.shards, true))
		if len(parts) != c.parts {
			t.Errorf("heavy %s splits into %d parts %v, want %d", c.name, len(parts), parts, c.parts)
		}
		for _, name := range pkgs[0].testNames {
			if n := timesRun(parts, name); len(parts) > 0 && n != 1 {
				t.Errorf("heavy %s: its parts run %s %d times, want once", c.name, name, n)
			}
		}
		for _, p := range parts {
			seconds, runs := partWeight(p, c.tests)
			if seconds > limit && runs > 1 {
				t.Errorf("heavy %s: part %v weighs %.0f s over %d tests, want at most %.0f s or one test", c.name, p.args(), seconds, runs, limit)
			}
		}
	}
}

// packageParts lists the runs across shards that run part of a package.
func packageParts(shards [][]goRun) []goRun {
	var parts []goRun
	for _, runs := range shards {
		for _, r := range runs {
			if r.run != "" || r.skip != "" {
				parts = append(parts, r)
			}
		}
	}
	return parts
}

// partWeight sums the seconds of the tests a part runs, and counts them.
func partWeight(p goRun, tests map[string]float64) (seconds float64, runs int) {
	for name, s := range tests {
		if timesRun([]goRun{p}, name) == 1 {
			seconds += s
			runs++
		}
	}
	return seconds, runs
}

// splitParts lists the parts of split packages across shards, and fails
// the test when a shard runs two parts of one package.
func splitParts(t *testing.T, shards [][]goRun) []goRun {
	t.Helper()
	var parts []goRun
	for i, runs := range shards {
		seen := map[string]bool{}
		for _, r := range runs {
			if r.run == "" && r.skip == "" {
				continue
			}
			if seen[r.packages[0]] {
				t.Errorf("shard %d runs two parts of %s", i+1, r.packages[0])
			}
			seen[r.packages[0]] = true
			parts = append(parts, r)
		}
	}
	return parts
}

// timesRun counts the parts whose -run matches the test, or whose -skip
// does not.
func timesRun(parts []goRun, test string) int {
	n := 0
	for _, p := range parts {
		if p.run != "" && regexp.MustCompile(p.run).MatchString(test) || p.skip != "" && !regexp.MustCompile(p.skip).MatchString(test) {
			n++
		}
	}
	return n
}

func TestListGoPackagesSumsTheTestFiles(t *testing.T) {
	root, err := repoRoot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := listGoPackages(t.Context(), root, os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(root, "cmd", "release", "*_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	var want int64
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			t.Fatal(err)
		}
		want += info.Size()
	}
	i := slices.IndexFunc(pkgs, func(p goPackage) bool { return p.path == "github.com/jatassi/slipstream/cmd/release" })
	if i < 0 {
		t.Fatal("go list leaves out cmd/release")
	}
	if pkgs[i].testBytes != want {
		t.Errorf("cmd/release test files weigh %d bytes, want the %d its *_test.go files hold", pkgs[i].testBytes, want)
	}
	if !slices.Contains(pkgs[i].testNames, "TestListGoPackagesSumsTheTestFiles") {
		t.Errorf("cmd/release declares tests %v, want this one among them", pkgs[i].testNames)
	}
}

// TestGoAndE2ETiersRunEveryPackageOnce partitions the module's packages as
// the go and e2e tiers' shards do, for each shard count the lanes use,
// and checks that together they run every package exactly once.
func TestGoAndE2ETiersRunEveryPackageOnce(t *testing.T) {
	root, err := repoRoot(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	pkgs, err := listGoPackages(t.Context(), root, os.Environ())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "list", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Fields(string(out))

	var e2e, goTier []goPackage
	for _, p := range pkgs {
		if p.e2e {
			e2e = append(e2e, p)
		} else {
			goTier = append(goTier, p)
		}
	}
	for _, want := range []string{"cmd/fakeworld", "cmd/release", "cmd/slipstream", "e2e", "fakes/world"} {
		if !slices.ContainsFunc(e2e, func(p goPackage) bool { return p.path == "github.com/jatassi/slipstream/"+want }) {
			t.Errorf("the e2e tier leaves out %s, whose tests drive binaries through fakes/testbin", want)
		}
	}
	past := timings{Packages: map[string]packageTimings{}}
	for _, p := range pkgs {
		past.Packages[p.path] = packageTimings{Seconds: 1}
	}
	heavy := goTier[slices.IndexFunc(goTier, func(p goPackage) bool { return p.tests })].path
	past.Packages[heavy] = packageTimings{Seconds: 1e6, Tests: map[string]float64{"TestA": 1, "TestB": 1, "TestC": 1}}
	for n := 1; n <= 4; n++ {
		goShards := partition(goTier, past, n, true)
		count := runCounts(goShards)
		for p, c := range runCounts(partition(e2e, past, n, true)) {
			count[p] += c
		}
		if _, whole := placed(goShards)[heavy]; n > 1 && whole {
			t.Errorf("%d shards run %s whole, want it split by its tests", n, heavy)
		}
		if len(count) != len(all) || slices.ContainsFunc(all, func(p string) bool { return count[p] != 1 }) {
			t.Errorf("%d shards run packages %v, want each of %v once", n, count, all)
		}
	}
}

// runCounts counts, by package, the shards that run it whole, and once
// more for a package split across shards.
func runCounts(shards [][]goRun) map[string]int {
	count := placed(shards)
	split := map[string]bool{}
	for _, runs := range shards {
		for _, r := range runs {
			if r.run != "" || r.skip != "" {
				split[r.packages[0]] = true
			}
		}
	}
	for p := range split {
		count[p]++
	}
	return count
}

func TestLoadTimings(t *testing.T) {
	for _, c := range []struct {
		name   string
		files  map[string]string
		target string
		want   map[string]packageTimings
		cpus   int
	}{
		{
			"merges the target's shards",
			map[string]string{
				"linux-amd64-go-1.json":   `{"target":"linux-amd64","packages":{"p":{"seconds":3,"tests":{"TestA":2}}}}`,
				"linux-amd64-go-2.json":   `{"target":"linux-amd64","packages":{"p":{"seconds":4,"tests":{"TestB":3}},"q":{"seconds":1}}}`,
				"windows-amd64-go-1.json": `{"target":"windows-amd64","packages":{"p":{"seconds":90}}}`,
			},
			"linux-amd64",
			map[string]packageTimings{"p": {Seconds: 7, Tests: map[string]float64{"TestA": 2, "TestB": 3}}, "q": {Seconds: 1}},
			0,
		},
		{
			"fills a missing package and the CPUs from another target",
			map[string]string{
				"linux-amd64-e2e-1.json":   `{"target":"linux-amd64","cpus":4,"packages":{"e2e":{"seconds":866},"p":{"seconds":5}}}`,
				"windows-amd64-e2e-1.json": `{"target":"windows-amd64","cpus":2,"packages":{"e2e":{"seconds":999},"p":{"seconds":77},"q":{"seconds":3}}}`,
				"darwin-arm64-e2e-1.json":  `{"target":"darwin-arm64","packages":{"p":{"seconds":2}}}`,
			},
			"darwin-arm64",
			map[string]packageTimings{"e2e": {Seconds: 866}, "p": {Seconds: 2}, "q": {Seconds: 3}},
			4,
		},
		{
			"fills an unseen test from another target at this target's scale",
			map[string]string{
				"linux-amd64-browser-1.json":  `{"target":"linux-amd64","packages":{"browser":{"seconds":40,"tests":{"[webkit-phone] › a":10,"[webkit-phone] › slow":30}}}}`,
				"darwin-arm64-browser-2.json": `{"target":"darwin-arm64","packages":{"browser":{"seconds":20,"tests":{"[webkit-phone] › a":20}}}}`,
			},
			"darwin-arm64",
			map[string]packageTimings{"browser": {Seconds: 80, Tests: map[string]float64{"[webkit-phone] › a": 20, "[webkit-phone] › slow": 60}}},
			0,
		},
		{
			"grows a package by the tests it fills, at the package's own share of its tests' seconds",
			map[string]string{
				"linux-amd64-e2e-1.json":  `{"target":"linux-amd64","packages":{"sim":{"seconds":150,"tests":{"TestA":100,"TestB":100,"TestNew":400}}}}`,
				"darwin-arm64-e2e-1.json": `{"target":"darwin-arm64","packages":{"sim":{"seconds":100,"tests":{"TestA":200,"TestB":200}}}}`,
			},
			"darwin-arm64",
			map[string]packageTimings{"sim": {Seconds: 300, Tests: map[string]float64{"TestA": 200, "TestB": 200, "TestNew": 800}}},
			0,
		},
	} {
		dir := t.TempDir()
		for name, content := range c.files {
			writeTimings(t, dir, name, content)
		}
		got, err := loadTimings(dir, c.target)
		if err != nil {
			t.Fatal(err)
		}
		if fmt.Sprint(got.Packages) != fmt.Sprint(c.want) || got.CPUs != c.cpus {
			t.Errorf("%s: %s timings = %v on %d CPUs, want %v on %d", c.name, c.target, got.Packages, got.CPUs, c.want, c.cpus)
		}
	}
	if none, err := loadTimings(filepath.Join(t.TempDir(), "missing"), "linux-amd64"); err != nil || len(none.Packages) != 0 {
		t.Errorf("timings of a missing dir = %v, %v, want none", none, err)
	}
}

func TestPartitionSpreadsHeavyPackagesOnATargetWithoutTimings(t *testing.T) {
	dir := t.TempDir()
	writeTimings(t, dir, "linux-amd64-e2e-1.json", `{"target":"linux-amd64","cpus":4,"packages":{"e2e":{"seconds":866},"fakes/tracker":{"seconds":338},"fakes/world/sim":{"seconds":650},"a":{"seconds":5},"b":{"seconds":5},"c":{"seconds":5},"d":{"seconds":5}}}`)
	past, err := loadTimings(dir, "darwin-arm64")
	if err != nil {
		t.Fatal(err)
	}
	shards := partition(packages("a", "b", "c", "d", "e2e", "fakes/tracker", "fakes/world/sim"), past, 2, true)
	shardOf := map[string]int{}
	for i, runs := range shards {
		for _, r := range runs {
			for _, p := range r.packages {
				shardOf[p] = i + 1
			}
		}
	}
	if shardOf["e2e"] == shardOf["fakes/world/sim"] {
		t.Errorf("e2e and fakes/world/sim both run on shard %d of %v, want them apart", shardOf["e2e"], shards)
	}
}

// TestPartitionSplitsHeavyPackagesByTheirTestsWithoutTimings partitions
// the e2e tier as PR #708's merge checks did, with no timings, on 4 CPUs:
// a package that runs whole, as fakes/world/sim's 167 tests did in shard 2,
// outlasts go test's -timeout.
func TestPartitionSplitsHeavyPackagesByTheirTestsWithoutTimings(t *testing.T) {
	pkgs := []goPackage{
		{path: "e2e", tests: true, testBytes: 435882, testNames: testNames(121)},
		{path: "fakes/world/sim", tests: true, testBytes: 424642, testNames: testNames(167)},
		{path: "cmd/release", tests: true, testBytes: 98024, testNames: testNames(63)},
		{path: "fakes/tracker", tests: true, testBytes: 67111, testNames: testNames(24)},
		{path: "fakes/world/internal/proc", tests: true, testBytes: 1874, testNames: testNames(2)},
	}
	for _, n := range []int{2, 3, 4} {
		parts := map[string][]goRun{}
		for _, part := range splitParts(t, partition(pkgs, timings{CPUs: 4}, n, true)) {
			parts[part.packages[0]] = append(parts[part.packages[0]], part)
		}
		for _, heavy := range []string{"e2e", "fakes/world/sim"} {
			if len(parts[heavy]) != n {
				t.Errorf("%d shards: %s runs in %d parts, want %d", n, heavy, len(parts[heavy]), n)
			}
		}
		for _, p := range pkgs {
			for _, name := range p.testNames {
				if got := timesRun(parts[p.path], name); len(parts[p.path]) > 0 && got != 1 {
					t.Errorf("%d shards: the parts of %s run %s %d times, want once", n, p.path, name, got)
				}
			}
		}
	}
}

func testNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		names[i] = fmt.Sprintf("Test%03d", i)
	}
	return names
}

func writeTimings(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestGoTestLogPrintsWhatGoTestPrintsWithoutV(t *testing.T) {
	events := []string{
		`{"Action":"start","Package":"ok/pkg"}`,
		`{"Action":"run","Package":"ok/pkg","Test":"TestA"}`,
		`{"Action":"output","Package":"ok/pkg","Test":"TestA","Output":"=== RUN   TestA\n"}`,
		`{"Action":"output","Package":"ok/pkg","Test":"TestA","Output":"    a_test.go:1: chatter\n"}`,
		`{"Action":"pass","Package":"ok/pkg","Test":"TestA","Elapsed":1.5}`,
		`{"Action":"output","Package":"ok/pkg","Output":"PASS\n"}`,
		`{"Action":"output","Package":"ok/pkg","Output":"ok  \tok/pkg\t1.6s\n"}`,
		`{"Action":"pass","Package":"ok/pkg","Elapsed":1.6}`,
		`{"ImportPath":"bad/pkg [bad/pkg.test]","Action":"build-output","Output":"bad.go:1: syntax error\n"}`,
		`{"Action":"run","Package":"fail/pkg","Test":"TestB"}`,
		`{"Action":"output","Package":"fail/pkg","Test":"TestB","Output":"=== RUN   TestB\n"}`,
		`{"Action":"run","Package":"fail/pkg","Test":"TestB/sub"}`,
		`{"Action":"output","Package":"fail/pkg","Test":"TestB/sub","Output":"    b_test.go:9: boom\n"}`,
		`{"Action":"output","Package":"fail/pkg","Test":"TestB/sub","Output":"    --- FAIL: TestB/sub (0.10s)\n"}`,
		`{"Action":"fail","Package":"fail/pkg","Test":"TestB/sub","Elapsed":0.1}`,
		`{"Action":"output","Package":"fail/pkg","Test":"TestB","Output":"--- FAIL: TestB (0.20s)\n"}`,
		`{"Action":"fail","Package":"fail/pkg","Test":"TestB","Elapsed":0.2}`,
		`{"Action":"output","Package":"fail/pkg","Output":"FAIL\n"}`,
		`{"Action":"output","Package":"fail/pkg","Output":"FAIL\tfail/pkg\t0.3s\n"}`,
		`{"Action":"fail","Package":"fail/pkg","Elapsed":0.3}`,
		`not json from go test`,
	}
	var b strings.Builder
	log := newGoTestLog(&b)
	for _, e := range events {
		if _, err := log.Write([]byte(e + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	if err := log.flush(); err != nil {
		t.Fatal(err)
	}
	want := "ok  \tok/pkg\t1.6s\n" +
		"bad.go:1: syntax error\n" +
		"    b_test.go:9: boom\n    --- FAIL: TestB/sub (0.10s)\n" +
		"--- FAIL: TestB (0.20s)\n" +
		"FAIL\nFAIL\tfail/pkg\t0.3s\n" +
		"not json from go test\n"
	if b.String() != want {
		t.Errorf("printed\n%s\nwant\n%s", b.String(), want)
	}
	wantTimings := map[string]packageTimings{
		"ok/pkg":   {Seconds: 1.6, Tests: map[string]float64{"TestA": 1.5}},
		"fail/pkg": {Seconds: 0.3, Tests: map[string]float64{"TestB": 0.2}},
	}
	if fmt.Sprint(log.timings.Packages) != fmt.Sprint(wantTimings) {
		t.Errorf("timings = %v, want %v", log.timings.Packages, wantTimings)
	}
}

func TestGoTestLogWeighsEachTopLevelTest(t *testing.T) {
	events := []string{
		`{"Action":"pass","Package":"p","Test":"TestSuite/v1/a","Elapsed":30}`,
		`{"Action":"pass","Package":"p","Test":"TestSuite/v2/a","Elapsed":25}`,
		`{"Action":"pass","Package":"p","Test":"TestSuite/v1/b","Elapsed":15}`,
		`{"Action":"pass","Package":"p","Test":"TestSuite/v1","Elapsed":0}`,
		`{"Action":"pass","Package":"p","Test":"TestSuite/v2","Elapsed":0}`,
		`{"Action":"pass","Package":"p","Test":"TestSuite","Elapsed":0}`,
		`{"Action":"pass","Package":"p","Test":"TestSerial/a","Elapsed":4}`,
		`{"Action":"pass","Package":"p","Test":"TestSerial","Elapsed":5}`,
		`{"Action":"pass","Package":"p","Elapsed":60}`,
		`{"Action":"pass","Package":"q","Test":"TestDone","Elapsed":40}`,
		`{"Action":"output","Package":"q","Test":"TestDone","Output":"panic: test timed out after 25m0s\n"}`,
		`{"Action":"output","Package":"q","Test":"TestDone","Output":"\trunning tests:\n"}`,
		`{"Action":"output","Package":"q","Test":"TestDone","Output":"\t\tTestWalk (24m20s)\n"}`,
		`{"Action":"output","Package":"q","Test":"TestDone","Output":"\t\tTestWalk/a_day (5m0s)\n"}`,
		`{"Action":"output","Package":"q","Test":"TestDone","Output":"\n"}`,
		`{"Action":"fail","Package":"q","Elapsed":1500.4}`,
	}
	var printed strings.Builder
	log := newGoTestLog(&printed)
	for _, e := range events {
		if _, err := log.Write([]byte(e + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	want := map[string]map[string]float64{
		"p": {"TestSuite": 70, "TestSerial": 5},
		"q": {"TestDone": 40, "TestWalk": 1460},
	}
	for pkg, tests := range want {
		if got := log.timings.Packages[pkg].Tests; fmt.Sprint(got) != fmt.Sprint(tests) {
			t.Errorf("%s tests = %v, want %v", pkg, got, tests)
		}
	}
	if want := "running tests:\n\tTestWalk (24m20s)\n\tTestWalk/a_day (5m0s)\n"; !strings.Contains(printed.String(), want) {
		t.Errorf("printed\n%s\nwant it to list\n%s", printed.String(), want)
	}
}
