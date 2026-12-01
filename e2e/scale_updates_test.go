//go:build scale

package e2e

import (
	"flag"
	"io/fs"
	"maps"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

var (
	updateWorks    = flag.Int("scale.works", 5000, "Works in the Controller's library")
	updateTorrents = flag.Int("scale.torrents", 2000, "of those Works, how many have a release that RSS sync grabs and imports during the update")
	updateNodes    = flag.Int("scale.nodes", 10, "Nodes in the world, the Controller among them")
)

const torrentFirstID int64 = 9_100_001

// TestAnUpdateAtScale is the scale run of S57 (Updates and rollback), run
// on demand and never in CI:
//
//	go test -tags scale -run TestAnUpdateAtScale ./e2e/ -v -timeout 3h
//
// It launches update-everywhere with the scale Scenario's library, a
// release for each of -scale.torrents Works and the tarball Worker seedbox
// cloned up to -scale.nodes Nodes. Once RSS sync's grabs are importing it
// presses Update now. It reports each Node's quiesce, swap and start-up
// check from its update record, the jobs the preview named and the
// Controller's cache once every Node converged, and asserts only that
// every Node that updates itself ends on the new version with no record.
func TestAnUpdateAtScale(t *testing.T) {
	run := worldtest.LaunchScenario(t, scaleUpdates(t))
	a := api(t, run)

	if r := a.Admin("home", http.MethodPost, "/api/v1/tasks/rss-sync/runs", ""); r.Status != http.StatusAccepted {
		t.Fatalf("runTask rss-sync = %d %s, want 202", r.Status, r.Body)
	}
	worldtest.Until(t, "a Grab is importing", func() (bool, error) {
		return grabStages(t, a)["importing"] > 0, nil
	})

	if r := a.Admin("home", http.MethodPost, "/api/v1/updates/check", ""); r.Status != http.StatusAccepted {
		t.Fatalf("checkUpdates = %d %s, want 202", r.Status, r.Body)
	}
	var preview struct {
		Version string `json:"version"`
		Stops   []struct {
			Kind string `json:"kind"`
		} `json:"stops"`
	}
	worldtest.Until(t, "the check finds a version to install", func() (bool, error) {
		r := a.Admin("home", http.MethodGet, "/api/v1/updates/install/preview", "")
		if r.Status == http.StatusOK {
			decode(t, "previewUpdate", r, &preview)
		}
		return r.Status == http.StatusOK, nil
	})
	stops := map[string]int{}
	for _, s := range preview.Stops {
		stops[s.Kind]++
	}
	t.Logf("at Update now: Grabs by stage %v; the preview names %v", grabStages(t, a), stops)

	updating := selfUpdating(t, a)
	pressed := time.Now()
	body := `{"version":"` + preview.Version + `"}`
	if r := a.Admin("home", http.MethodPost, "/api/v1/updates/install", body); r.Status != http.StatusAccepted {
		t.Fatalf("installUpdate %s = %d %s, want 202", body, r.Status, r.Body)
	}

	last, ended := awaitRecordsEnd(t, updating)
	for _, n := range updating {
		at := last[n.Name].At
		t.Logf("%s: quiesce %s, swap %s, start-up check %s, %s after Update now",
			n.Name, between(at[lifecycle.Quiescing], at[lifecycle.Swapping]), between(at[lifecycle.Swapping], at[lifecycle.Trial]),
			between(at[lifecycle.Trial], ended[n.Name]), between(pressed, ended[n.Name]))
	}

	after := api(t, run)
	for _, row := range nodeRows(t, after) {
		if !slices.ContainsFunc(updating, func(n world.Node) bool { return n.Name == row.Name }) {
			continue
		}
		if row.Version == nil || *row.Version != preview.Version {
			t.Errorf("%s is on %v once its record ended, want %s", row.Name, row.Version, preview.Version)
		}
	}
	size, sets := cacheOf(t, after.Node("home").DataDir)
	t.Logf("the Controller's cache holds %d MiB in %v", size>>20, sets)
}

// scaleUpdates is update-everywhere with the scale Scenario's library and
// TMDB timings, -scale.torrents of its Works listed with a release each,
// and seedbox cloned until the world has -scale.nodes Nodes.
func scaleUpdates(t *testing.T) scenario.Scenario {
	t.Helper()
	s, err := scenario.Load("update-everywhere")
	if err != nil {
		t.Fatal(err)
	}
	big, err := scenario.Load("scale")
	if err != nil {
		t.Fatal(err)
	}
	s.Name = "scale-updates"
	s.Timings.TMDB, s.Timings.OMDb = big.Timings.TMDB, big.Timings.OMDb

	tmdb := scenario.TMDB{}
	if rest := *updateWorks - *updateTorrents; rest > 0 {
		tmdb.Generated = &scenario.TMDBGenerated{Count: rest, Seed: "scale-updates"}
	}
	pool := scenario.TMDBGenerated{Count: scenario.MaxGenerated, Seed: "scale-updates-torrents"}
	s.Releases = nil
	for i := 0; len(tmdb.Movies) < *updateTorrents; i++ {
		m := pool.Movie(i)
		if strings.ContainsFunc(m.Title, func(r rune) bool { return r > unicode.MaxASCII }) {
			continue
		}
		m.ID = torrentFirstID + int64(len(tmdb.Movies))
		m.IMDbID = "tt" + strconv.FormatInt(m.ID, 10)
		tmdb.Movies = append(tmdb.Movies, m)
		name := strings.Join(strings.Fields(m.Title), ".") + "." + m.Released[:4] + ".1080p.WEB-DL.H264-S" + strconv.Itoa(len(tmdb.Movies))
		s.Releases = append(s.Releases, scenario.Release{
			Name: name, TMDBID: m.ID, Video: &scenario.Video{Width: 1920, Height: 1080, Seconds: 2}, Seeders: 3, Seeded: true,
		})
	}
	s.TMDB = &tmdb
	library := *big.Library
	library.Indexers = []scenario.LibraryIndexer{{Name: "Fixture Site", Kind: "torznab", Site: "torznab"}}
	s.Library = &library

	seedbox := slices.IndexFunc(s.Nodes, func(n scenario.Node) bool { return n.Name == "seedbox" })
	if seedbox < 0 {
		t.Fatal("update-everywhere has no seedbox to clone")
	}
	for k := 2; len(s.Nodes) < *updateNodes; k++ {
		n := s.Nodes[seedbox]
		n.Name = "seedbox-" + strconv.Itoa(k)
		s.Nodes = append(s.Nodes, n)
	}
	return s
}

// awaitRecordsEnd reads each Node's update record every poll until every
// one has ended, answering the last record each wrote and when it ended.
func awaitRecordsEnd(t *testing.T, updating []world.Node) (last map[string]*lifecycle.Update, ended map[string]time.Time) {
	t.Helper()
	last, ended = map[string]*lifecycle.Update{}, map[string]time.Time{}
	worldtest.Until(t, "every Node's update record ends", func() (bool, error) {
		for _, n := range updating {
			if _, done := ended[n.Name]; done {
				continue
			}
			op, ok, err := lifecycle.Dir{Path: n.DataDir, Retry: backups.DefaultTimings().WindowsRetry}.Read()
			if err != nil {
				return false, err
			}
			if u, isUpdate := op.(*lifecycle.Update); isUpdate {
				last[n.Name] = u
			} else if !ok && last[n.Name] != nil {
				ended[n.Name] = time.Now()
			}
		}
		return len(ended) == len(updating), nil
	})
	return last, ended
}

type updateRow struct {
	Name    string  `json:"name"`
	Version *string `json:"version"`
	OS      string  `json:"os"`
	Arch    string  `json:"arch"`
	Install string  `json:"install"`
}

func nodeRows(t *testing.T, a *worldtest.API) []updateRow {
	t.Helper()
	var view struct {
		Nodes []updateRow `json:"nodes"`
	}
	return decode(t, "getUpdates", a.Admin("home", http.MethodGet, "/api/v1/updates", ""), &view).Nodes
}

// selfUpdating is every Node but the Docker ones, which a person updates
// by pulling the image, logging the platforms the Controller serves.
func selfUpdating(t *testing.T, a *worldtest.API) []world.Node {
	t.Helper()
	var out []world.Node
	platforms := map[string]int{}
	for _, row := range nodeRows(t, a) {
		platforms[row.OS+"/"+row.Arch+" "+row.Install]++
		if row.Install != "docker" {
			out = append(out, a.Node(row.Name))
		}
	}
	t.Logf("%d Nodes by platform: %v", len(out), platforms)
	return out
}

func grabStages(t *testing.T, a *worldtest.API) map[string]int {
	t.Helper()
	var list struct {
		Grabs []grabView `json:"grabs"`
	}
	decode(t, "listGrabs", a.Admin("home", http.MethodGet, "/api/v1/grabs", ""), &list)
	stages := map[string]int{}
	for _, g := range list.Grabs {
		stages[g.Stage]++
	}
	return stages
}

// cacheOf is the bytes under dataDir's updates folder and its version
// sets.
func cacheOf(t *testing.T, dataDir string) (size int64, sets []string) {
	t.Helper()
	seen := map[string]bool{}
	root := filepath.Join(dataDir, "updates")
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			t.Fatal(err)
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		size += info.Size()
		if top, _, _ := strings.Cut(filepath.ToSlash(rel), "/"); top != "files" {
			seen[top] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return size, slices.Sorted(maps.Keys(seen))
}

func between(from, to time.Time) string {
	if from.IsZero() || to.IsZero() {
		return "not reached"
	}
	return to.Sub(from).Round(time.Millisecond).String()
}
