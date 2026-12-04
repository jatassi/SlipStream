package main

import (
	"bytes"
	"context"
	"crypto/sha1" //nolint:gosec // G505: a fake commit sha only needs to look like git's
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"time"
)

// trashEditKind is what one scripted edit does to snapshot A.
type trashEditKind int

const (
	// replaceOnce replaces the one Old in File with New.
	replaceOnce trashEditKind = iota
	// removeFormat deletes the format File and drops every reference to
	// its trash_id from the files of its app, as TRaSH Guides does.
	removeFormat
	// renameFormat renames the format File from Old to New with its
	// trash_id kept, and every reference to it by name.
	renameFormat
)

type trashEdit struct {
	What     string
	Kind     trashEditKind
	File     string
	Old, New string
}

// trashNextEdits derive fake-trash's snapshot B from the pin, one of each
// change a check must handle. A pin move that breaks one fails arr-sync
// with the edit's What.
var trashNextEdits = []trashEdit{
	{What: "a release-group regex edited", File: "docs/json/radarr/cf/web-tier-01.json", Old: `"^(ABBIE)$"`, New: `"^(ABBIE|ABBiE)$"`},
	{What: "a format removed", Kind: removeFormat, File: "docs/json/radarr/cf/hd-bluray-tier-03.json"},
	{What: "a format renamed with its id kept", Kind: renameFormat, File: "docs/json/radarr/cf/web-tier-02.json", Old: "WEB Tier 02", New: "WEB Tier 02 (Streaming)"},
	{What: "a score changed", File: "docs/json/radarr/cf/hd-bluray-tier-01.json", Old: `"default": 1800,`, New: `"default": 1850,`},
	{What: "a quality size changed", File: "docs/json/radarr/quality-size/movie.json", Old: "\"quality\": \"Bluray-1080p\",\n      \"min\": 50.8,", New: "\"quality\": \"Bluray-1080p\",\n      \"min\": 52.4,"},
	{What: "a naming template changed", File: "docs/json/radarr/naming/radarr-naming.json", Old: `"standard": "{Movie CleanTitle} {(Release Year)} - {{Edition Tags}} {[MediaInfo 3D]}`, New: `"standard": "{Movie CleanTitle} {(Release Year)} - {{Edition Tags}} `},
}

// trashNext writes fake-trash's snapshot B: the pin with trashNextEdits
// applied, committed a day after it, as B's index and the blobs the pin
// lacks. It returns how many files B changes, adds or removes.
func trashNext(ctx context.Context, t *tree, p pins, co checkout) (int, error) {
	t.own(p.Trash.Next)
	a, blobs, err := trashFiles(ctx, co)
	if err != nil {
		return 0, err
	}
	files := map[string][]byte{}
	for file, sha := range a.Paths {
		files[file] = blobs[sha]
	}
	for _, e := range trashNextEdits {
		if err := e.apply(files); err != nil {
			return 0, fmt.Errorf("snapshot B, %s: %w", e.What, err)
		}
	}
	b := trashIndex{Commit: nextCommit(a.Commit), Date: a.Date.Add(24 * time.Hour), Paths: map[string]string{}}
	added := map[string][]byte{}
	for file, content := range files {
		sha := blobSHA(content)
		b.Paths[file] = sha
		if _, ok := blobs[sha]; !ok {
			added[sha] = content
		}
	}
	archive, err := tarball(b, added)
	if err != nil {
		return 0, err
	}
	license, err := co.read(co.License)
	if err != nil {
		return 0, err
	}
	t.add(path.Join(p.Trash.Next, "next.tar.gz"), archive)
	t.add(path.Join(p.Trash.Next, "LICENSE"), license)
	t.add(path.Join(p.Trash.Next, "VENDORED.md"), vendored(co, "`next.tar.gz` is fake-trash's snapshot B: TRaSH Guides' JSON at the commit above with `trashNextEdits` in `cmd/arr-sync/trashnext.go` applied, in the snapshot store's layout. It holds B's index and only the blobs the bundled snapshot A lacks."))
	changed := 0
	for file := range a.Paths {
		if b.Paths[file] != a.Paths[file] {
			changed++
		}
	}
	return changed, nil
}

// nextCommit is snapshot B's commit sha, which no real commit has.
func nextCommit(a string) string {
	sum := sha1.Sum([]byte("fake-trash snapshot B after " + a)) //nolint:gosec // G401: see the import
	return hex.EncodeToString(sum[:])
}

func (e trashEdit) apply(files map[string][]byte) error {
	src, ok := files[e.File]
	if !ok {
		return fmt.Errorf("the pin has no %s", e.File)
	}
	switch e.Kind {
	case replaceOnce:
		if n := bytes.Count(src, []byte(e.Old)); n != 1 {
			return fmt.Errorf("%s holds %q %d times, not once", e.File, e.Old, n)
		}
		files[e.File] = bytes.Replace(src, []byte(e.Old), []byte(e.New), 1)
	case removeFormat:
		return removeTrashFormat(files, e.File)
	case renameFormat:
		old, err := json.Marshal(e.Old)
		if err != nil {
			return fmt.Errorf("quote %s: %w", e.Old, err)
		}
		renamed, err := json.Marshal(e.New)
		if err != nil {
			return fmt.Errorf("quote %s: %w", e.New, err)
		}
		if !bytes.Contains(src, append([]byte(`"name": `), old...)) {
			return fmt.Errorf("%s isn't named %s", e.File, old)
		}
		for _, file := range appFiles(files, e.File) {
			files[file] = bytes.ReplaceAll(files[file], old, renamed)
		}
	}
	return nil
}

// appFiles are the paths of the app file belongs to, sorted.
func appFiles(files map[string][]byte, file string) []string {
	prefix := strings.Join(strings.SplitN(file, "/", 4)[:3], "/") + "/"
	return slices.DeleteFunc(slices.Sorted(maps.Keys(files)), func(f string) bool { return !strings.HasPrefix(f, prefix) })
}

// removeTrashFormat deletes the format at file and drops its trash_id
// from every quality profile's formatItems and every group's
// custom_formats in its app. A file it changes is written back with sorted
// keys and two-space indents.
func removeTrashFormat(files map[string][]byte, file string) error {
	var f struct {
		ID string `json:"trash_id"`
	}
	if err := json.Unmarshal(files[file], &f); err != nil || f.ID == "" {
		return fmt.Errorf("%s has no trash_id: %w", file, err)
	}
	delete(files, file)
	for _, other := range appFiles(files, file) {
		if !bytes.Contains(files[other], []byte(`"`+f.ID+`"`)) {
			continue
		}
		dec := json.NewDecoder(bytes.NewReader(files[other]))
		dec.UseNumber()
		var doc map[string]any
		if err := dec.Decode(&doc); err != nil {
			return fmt.Errorf("read %s: %w", other, err)
		}
		if items, ok := doc["formatItems"].(map[string]any); ok {
			maps.DeleteFunc(items, func(_ string, id any) bool { return id == f.ID })
		}
		if list, ok := doc["custom_formats"].([]any); ok {
			doc["custom_formats"] = slices.DeleteFunc(list, func(e any) bool {
				m, ok := e.(map[string]any)
				return ok && m["trash_id"] == f.ID
			})
		}
		var out bytes.Buffer
		enc := json.NewEncoder(&out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(doc); err != nil {
			return fmt.Errorf("write %s: %w", other, err)
		}
		if bytes.Contains(out.Bytes(), []byte(`"`+f.ID+`"`)) {
			return fmt.Errorf("%s still names %s somewhere arr-sync doesn't drop it from", other, f.ID)
		}
		files[other] = out.Bytes()
	}
	return nil
}
