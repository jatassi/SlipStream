package e2e

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"github.com/jatassi/slipstream/fakes/world"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/encode"
)

const heatRemux = "Heat.1995.2160p.UHD.BluRay.REMUX.HEVC.TrueHD.5.1-FKW"

type adjustedFile struct {
	Path     string `json:"path"`
	Adjusted *struct {
		Did struct {
			Added []string `json:"added"`
		} `json:"did"`
	} `json:"adjusted"`
	Grab *struct {
		ID string `json:"id"`
	} `json:"grab"`
	Media struct {
		Audio []fileAudio `json:"audio"`
	} `json:"media"`
}

type fileAudio struct {
	Codec    string  `json:"codec"`
	Channels int     `json:"channels"`
	Language *string `json:"language"`
	Default  bool    `json:"default"`
	Title    string  `json:"title"`
}

type historyRow struct {
	ID    int    `json:"id"`
	Kind  string `json:"kind"`
	Links struct {
		Grab *string `json:"grab"`
	} `json:"links"`
}

// TestADownloadIsAdjustedWhileItsTorrentSeeds launches the adjust
// Scenario, whose 2160p HDR Target adds a stereo track after download,
// and grabs Heat's remux with TrueHD 5.1 as its main track. The release
// binary hard-links the download into the library, adjusts the library
// file with the real tools, and swaps the adjusted file in, while the
// download's file keeps the bytes it downloaded and its torrent seeds.
func TestADownloadIsAdjustedWhileItsTorrentSeeds(t *testing.T) {
	t.Parallel()
	run := worldtest.Launch(t, "adjust")
	m, a := run.Manifest(), api(t, run)
	first := decode(t, "addWork", a.Admin("home", http.MethodPost, "/api/v1/works", `{"contentType":"movie","key":"9000301","preset":"all"}`), &added{})
	var work tree
	decodeRaw(t, first.Work, &work)
	a.Searched(work.ID, "", 1)

	var file adjustedFile
	worldtest.Until(t, "Heat's 2160p HDR file is adjusted", func() (bool, error) {
		var l struct {
			Files []adjustedFile `json:"files"`
		}
		decode(t, "listWorkFiles", a.Admin("home", http.MethodGet, "/api/v1/works/"+work.ID+"/files", ""), &l)
		i := slices.IndexFunc(l.Files, func(f adjustedFile) bool { return f.Adjusted != nil })
		if i >= 0 {
			file = l.Files[i]
		}
		return i >= 0, nil
	})
	stereo := slices.IndexFunc(file.Media.Audio, func(a fileAudio) bool { return a.Title == encode.StereoTitle })
	if stereo < 0 || !slices.Equal(file.Adjusted.Did.Added, []string{"stereo"}) || file.Grab == nil {
		t.Fatalf("the adjusted file is %+v, want an added stereo track from Heat's Grab", file)
	}
	if s := file.Media.Audio[stereo]; s.Codec != "aac" || s.Channels != 2 || s.Language == nil || *s.Language != "en" || s.Default {
		t.Fatalf("the added track is %+v, want AAC stereo in English, not default", s)
	}

	placedBy := grabImportPlacedBy(t, a, file.Grab.ID)
	if placedBy != "link" {
		t.Fatalf("the Grab's Import placed its file by %q, want link", placedBy)
	}
	downloaded := downloadedFile(t, m, heatRemux+".mkv")
	if _, err := world.MatchRelease(m, downloaded, heatRemux); err != nil {
		t.Fatalf("the download's file changed: %v", err)
	}
	library, err := os.Stat(filepath.Join(m.MediaDir, "movies", filepath.FromSlash(file.Path)))
	if err != nil {
		t.Fatal(err)
	}
	if was, err := os.Stat(downloaded); err != nil || os.SameFile(was, library) {
		t.Fatalf("the library file is the download's (%v), want the adjusted file in its place", err)
	}
	var torrents struct {
		Rows []torrentRow `json:"rows"`
	}
	decode(t, "listTorrents", a.Admin("home", http.MethodGet, "/api/v1/torrents", ""), &torrents)
	if !slices.Equal(torrents.Rows, []torrentRow{{Name: heatRemux + ".mkv", State: "seeding", NodeID: m.Nodes[0].NodeID}}) {
		t.Fatalf("listTorrents = %+v, want Heat seeding on home", torrents.Rows)
	}
}

// grabImportPlacedBy is how the Import of grab's download placed its one
// file, as its History entry reads.
func grabImportPlacedBy(t *testing.T, a *worldtest.API, grab string) string {
	t.Helper()
	var l struct {
		Entries []historyRow `json:"entries"`
	}
	decode(t, "listHistory", a.Admin("home", http.MethodGet, "/api/v1/history", ""), &l)
	i := slices.IndexFunc(l.Entries, func(e historyRow) bool {
		return e.Kind == "imported" && e.Links.Grab != nil && *e.Links.Grab == grab
	})
	if i < 0 {
		t.Fatalf("listHistory = %+v, want the Grab's Import", l.Entries)
	}
	var entry struct {
		Files []struct {
			PlacedBy string `json:"placedBy"`
		} `json:"files"`
	}
	decode(t, "getHistoryEntry", a.Admin("home", http.MethodGet, "/api/v1/history/"+strconv.Itoa(l.Entries[i].ID)+"?zone=UTC", ""), &entry)
	if len(entry.Files) != 1 {
		t.Fatalf("getHistoryEntry lists %+v, want one file", entry.Files)
	}
	return entry.Files[0].PlacedBy
}

// downloadedFile is the path of the file named name under the downloads
// of m's one Node.
func downloadedFile(t *testing.T, m world.Manifest, name string) string {
	t.Helper()
	var found string
	err := filepath.WalkDir(m.Nodes[0].DataDir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Name() == name {
			found = path
		}
		return err
	})
	if err != nil || found == "" {
		t.Fatalf("home's data dir holds no %s: %v", name, err)
	}
	return found
}
