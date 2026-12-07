package naming

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/formats"
)

// ungrouped are TRaSH's file templates that name a file without its Work
// or Item first, so SlipStream doesn't offer them.
var ungrouped = map[string]bool{"original": true, "p2p-scene": true}

func readTrash(t *testing.T, file string, into any) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, into); err != nil {
		t.Fatal(err)
	}
}

// kept are the refs of text as typed, but SlipStream's Edition, Target
// and Radarr's edition token, which FromTRaSH places.
func kept(t *testing.T, text string) []string {
	t.Helper()
	tpl, err := Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range tpl.parts {
		if r, ok := p.(*ref); ok && !slices.Contains(editionKeys, r.key) && r.key != KeyOf("Target") {
			out = append(out, r.text)
		}
	}
	return out
}

func fromTRaSH(t *testing.T, app formats.Dialect, folder, file string) (mappedFolder, mappedFile string) {
	t.Helper()
	mappedFolder, mappedFile, err := FromTRaSH(app, folder, file)
	if err != nil {
		t.Fatal(err)
	}
	return mappedFolder, mappedFile
}

// TestTrashFilmTemplatesPass is invariant 9 for movies: every offered
// pair of TRaSH folder and file passes the save check through FromTRaSH,
// keeps every TRaSH token and fails without the folder rewrite.
func TestTrashFilmTemplatesPass(t *testing.T) {
	var trash struct{ Folder, File map[string]string }
	readTrash(t, "testdata/trash/radarr/naming/radarr-naming.json", &trash)
	checked := 0
	for key, file := range trash.File {
		folderKey := strings.NewReplacer("-anime", "", "-edition-alt", "").Replace(key)
		if key == "standard" || ungrouped[key] {
			folderKey = "default"
		}
		folder, ok := trash.Folder[folderKey]
		if !ok {
			t.Fatalf("file template %q has no folder %q", key, folderKey)
		}
		if ungrouped[key] {
			if _, _, err := FromTRaSH(formats.Radarr, folder, file); err == nil {
				t.Errorf("%s: %q maps; want it refused", key, file)
			}
			continue
		}
		checked++
		mappedFolder, mappedFile := fromTRaSH(t, formats.Radarr, folder, file)
		imported := Settings{Templates: templates("folder", mappedFolder, "file.standard", mappedFile)}
		if got := problemsOf(t, filmDecl, imported); got != nil {
			t.Errorf("%s: %q problems = %q; want none", key, mappedFile, got)
		}
		if !slices.Equal(kept(t, mappedFile), kept(t, file)) {
			t.Errorf("%s: %q keeps %q of TRaSH's tokens %q", key, mappedFile, kept(t, mappedFile), kept(t, file))
		}
		imported.Templates["folder"] = &folder
		got := problemsOf(t, filmDecl, imported)
		if len(got) != 1 || got[0].Key != "file.standard" || !strings.HasPrefix(got[0].Sentence, `For the sample "Nothing known" with no release details, `) {
			t.Errorf("%s without the folder rewrite: problems = %q; want one on the sample with no year", key, got)
		}
	}
	if checked < 10 {
		t.Errorf("checked %d TRaSH film templates; the snapshot holds more", checked)
	}
}

func TestFromTRaSHPlacesTheEditionAndTarget(t *testing.T) {
	const facts = "{[MediaInfo 3D]}{[Custom Formats]}{[Quality Full]}{-Release Group}"
	for _, c := range []struct {
		app                  formats.Dialect
		folder, file         string
		wantFolder, wantFile string
	}{
		{
			formats.Radarr,
			"{Movie CleanTitle} ({Release Year}) {tmdb-{TmdbId}}",
			"{Movie CleanTitle} {(Release Year)} {tmdb-{TmdbId}} - {edition-{Edition Tags}} " + facts,
			"{Movie CleanTitle} {(Release Year)} {tmdb-{TmdbId}}",
			"{Movie CleanTitle} {(Release Year)} {tmdb-{TmdbId}} - {Edition Tag} {Target} " + facts,
		},
		{
			formats.Radarr,
			"{Movie CleanTitle} ({Release Year}) [tmdbid-{TmdbId}]",
			"{Movie CleanTitle} {(Release Year)} [tmdbid-{TmdbId}] - {{Edition Tags}} " + facts,
			"{Movie CleanTitle} {(Release Year)} [tmdbid-{TmdbId}]",
			"{Movie CleanTitle} {(Release Year)} [tmdbid-{TmdbId}] - {{Edition}} {Target} " + facts,
		},
		{
			formats.Radarr,
			"{Movie CleanTitle} ({Release Year})",
			"{Movie CleanTitle} {(Release Year)} " + facts,
			"{Movie CleanTitle} {(Release Year)}",
			"{Movie CleanTitle} {(Release Year)} - {Edition Tag} {Target} " + facts,
		},
		{
			formats.Sonarr,
			"{Series CleanTitleWithoutYear} {(Series Year)}",
			"{Series CleanTitleWithoutYear} - S{season:00}E{episode:00} - {Episode CleanTitle:90} " + facts,
			"{Series CleanTitleWithoutYear} {(Series Year)}",
			"{Series CleanTitleWithoutYear} - S{season:00}E{episode:00} - {Episode CleanTitle:90} - {Edition} {Target} " + facts,
		},
		{
			formats.Sonarr,
			"{Series Title}",
			"{Series Title} - S{season:00}E{episode:00} - {Quality Title}",
			"{Series Title}",
			"{Series Title} - S{season:00}E{episode:00} - {Edition} {Target} - {Quality Title}",
		},
	} {
		folder, file := fromTRaSH(t, c.app, c.folder, c.file)
		if folder != c.wantFolder || file != c.wantFile {
			t.Errorf("FromTRaSH(%s, %q, %q) =\n%q, %q\nwant\n%q, %q", c.app, c.folder, c.file, folder, file, c.wantFolder, c.wantFile)
		}
	}
}

// TestTrashEpisodeTemplatesPass is invariant 9 for TV, and settles where
// " - {Edition} {Target}" goes: before the first fact token after the
// episode block, in each of Sonarr's standard, daily and anime templates,
// under every series folder.
func TestTrashEpisodeTemplatesPass(t *testing.T) {
	var trash struct {
		Season   map[string]string
		Shows    map[string]string `json:"series"`
		Episodes map[string]map[string]string
	}
	readTrash(t, "testdata/trash/sonarr/naming/sonarr-naming.json", &trash)
	variants := map[string]string{"standard": "file.standard", "daily": "file.daily", "anime": "file.absolute"}
	checked := 0
	for name, folder := range trash.Shows {
		imported := Settings{Templates: templates("levels.1", trash.Season["default"])}
		for kind, field := range variants {
			file := trash.Episodes[kind]["default"]
			mappedFolder, mappedFile := fromTRaSH(t, formats.Sonarr, folder, file)
			imported.Templates["folder"] = ptr(mappedFolder)
			imported.Templates[field] = ptr(mappedFile)
			if !slices.Equal(kept(t, mappedFile), kept(t, file)) {
				t.Errorf("%s: %q keeps %q of TRaSH's tokens %q", kind, mappedFile, kept(t, mappedFile), kept(t, file))
			}
		}
		checked++
		if got := problemsOf(t, showDecl, imported); got != nil {
			t.Errorf("%s: problems = %q; want none", name, got)
		}
	}
	if checked < 5 {
		t.Errorf("checked %d TRaSH folders; the snapshot holds more", checked)
	}
	for kind, files := range trash.Episodes {
		for key, file := range files {
			if !ungrouped[key] {
				continue
			}
			_, mapped, err := FromTRaSH(formats.Sonarr, trash.Shows["default"], file)
			if err == nil && len(problemsOf(t, showDecl, Settings{Templates: templates(variants[kind], mapped)})) == 0 {
				t.Errorf("%s %s: %q passes; want it refused", kind, key, mapped)
			}
		}
	}
}
