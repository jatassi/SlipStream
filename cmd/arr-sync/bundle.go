package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha1" //nolint:gosec // G505: git names a blob by its SHA-1
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const bundleFile = "snapshot.tar.gz"

// trashIndex is commits/<commit>.json in the snapshot layout: each path
// metadata.json lists, and metadata.json and LICENSE, by git blob sha.
type trashIndex struct {
	Commit string            `json:"commit"`
	Date   time.Time         `json:"date"`
	Paths  map[string]string `json:"paths"`
}

// trashBundle writes the snapshot every release bundles, in the snapshot
// store's content-addressed layout, with TRaSH's license beside it, and
// returns how many files it holds.
func trashBundle(ctx context.Context, t *tree, p pins, co checkout) (int, error) {
	t.own(p.Trash.Bundle)
	index, blobs, err := trashFiles(ctx, co)
	if err != nil {
		return 0, err
	}
	archive, err := tarball(index, blobs)
	if err != nil {
		return 0, err
	}
	license, err := co.read(co.License)
	if err != nil {
		return 0, err
	}
	t.add(path.Join(p.Trash.Bundle, bundleFile), archive)
	t.add(path.Join(p.Trash.Bundle, "LICENSE"), license)
	t.add(path.Join(p.Trash.Bundle, "VENDORED.md"), vendored(co, "`"+bundleFile+"` is TRaSH Guides' JSON at the commit above, in the layout of SlipStream's snapshot store: `commits/<commit>.json` maps each path `metadata.json` lists, and `metadata.json` and `LICENSE`, to its git blob sha, and `blobs/<sha>` holds each file verbatim. Every release embeds it."))
	return len(index.Paths), nil
}

// trashFiles reads the pinned commit's tree and every file the snapshot
// holds, each checked against its git blob sha.
func trashFiles(ctx context.Context, co checkout) (trashIndex, map[string][]byte, error) {
	date, err := co.git(ctx, "log", "-1", "--format=%cI")
	if err != nil {
		return trashIndex{}, nil, err
	}
	at, err := time.Parse(time.RFC3339, date)
	if err != nil {
		return trashIndex{}, nil, fmt.Errorf("%s commit date %q: %w", co.Name, date, err)
	}
	listed, err := trashListed(co)
	if err != nil {
		return trashIndex{}, nil, err
	}
	tree, err := co.git(ctx, "ls-tree", "-r", "-z", "HEAD")
	if err != nil {
		return trashIndex{}, nil, err
	}
	index := trashIndex{Commit: co.Commit, Date: at.UTC(), Paths: map[string]string{}}
	blobs := map[string][]byte{}
	for entry := range strings.SplitSeq(tree, "\x00") {
		meta, file, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if !ok || len(fields) != 3 || fields[1] != "blob" || !listed(file) {
			continue
		}
		b, err := co.read(file)
		if err != nil {
			return trashIndex{}, nil, err
		}
		if sum := blobSHA(b); sum != fields[2] {
			return trashIndex{}, nil, fmt.Errorf("%s %s hashes to %s, and git names it %s", co.Name, file, sum, fields[2])
		}
		index.Paths[file], blobs[fields[2]] = fields[2], b
	}
	return index, blobs, nil
}

// trashListed answers whether a path is in the snapshot: metadata.json,
// LICENSE, or under a path metadata.json lists.
func trashListed(co checkout) (func(string) bool, error) {
	b, err := co.read("metadata.json")
	if err != nil {
		return nil, err
	}
	var meta struct {
		Paths map[string]map[string][]string `json:"json_paths"`
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return nil, fmt.Errorf("%s metadata.json: %w", co.Name, err)
	}
	roots := []string{"metadata.json", co.License}
	for _, kinds := range meta.Paths {
		for _, paths := range kinds {
			roots = append(roots, paths...)
		}
	}
	return func(file string) bool {
		return slices.ContainsFunc(roots, func(r string) bool { return file == r || strings.HasPrefix(file, r+"/") })
	}, nil
}

func blobSHA(b []byte) string {
	h := sha1.New() //nolint:gosec // G401: git names a blob by its SHA-1
	h.Write(fmt.Appendf(nil, "blob %d\x00", len(b)))
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

// tarball is the index and those of its blobs that blobs holds, as a
// gzipped tar whose bytes depend only on them, so a rerun at the same pin
// writes the same file.
func tarball(index trashIndex, blobs map[string][]byte) ([]byte, error) {
	indexJSON, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("write the snapshot index: %w", err)
	}
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("compress the snapshot: %w", err)
	}
	tw := tar.NewWriter(gz)
	add := func(name string, b []byte) error {
		h := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(b)), ModTime: index.Date, Typeflag: tar.TypeReg, Format: tar.FormatUSTAR}
		if err := tw.WriteHeader(h); err != nil {
			return fmt.Errorf("write %s into the snapshot: %w", name, err)
		}
		if _, err := tw.Write(b); err != nil {
			return fmt.Errorf("write %s into the snapshot: %w", name, err)
		}
		return nil
	}
	if err := add("commits/"+index.Commit+".json", append(indexJSON, '\n')); err != nil {
		return nil, err
	}
	written := map[string]bool{}
	for _, file := range slices.Sorted(maps.Keys(index.Paths)) {
		sha := index.Paths[file]
		b, ok := blobs[sha]
		if written[sha] || !ok {
			continue
		}
		written[sha] = true
		if err := add("blobs/"+sha, b); err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, fmt.Errorf("close the snapshot: %w", err)
	}
	if err := gz.Close(); err != nil {
		return nil, fmt.Errorf("close the snapshot: %w", err)
	}
	return buf.Bytes(), nil
}

// trashFloors writes TRaSH's quality sizes file of p.Trash.Floors as the
// release parser's table of floors by quality name, in MiB per minute.
func trashFloors(t *tree, p pins, co checkout) (int, error) {
	b, err := co.read(p.Trash.Floors)
	if err != nil {
		return 0, err
	}
	var sizes struct {
		Qualities []struct {
			Quality string  `json:"quality"`
			Min     float64 `json:"min"`
		} `json:"qualities"`
	}
	if err := json.Unmarshal(b, &sizes); err != nil {
		return 0, fmt.Errorf("%s %s: %w", co.Name, p.Trash.Floors, err)
	}
	var body strings.Builder
	body.WriteString("package upstream\n\n// TrashFloors are TRaSH Guides' minimum quality sizes by quality name.\nvar TrashFloors = map[string]float64{\n")
	for _, q := range sizes.Qualities {
		fmt.Fprintf(&body, "\t%q: %s,\n", q.Quality, strconv.FormatFloat(q.Min, 'g', -1, 64))
	}
	body.WriteString("}\n")
	out, err := goFile([]checkout{co}, []string{p.Trash.Floors}, body.String())
	if err != nil {
		return 0, err
	}
	t.add(path.Join(p.Trash.ReadersOwner, "internal/upstream/zz_trash_floors.go"), out)
	return len(sizes.Qualities), nil
}

// upstreamQuality reads one quality of Quality.cs: its name, source,
// resolution and, in Radarr, modifier.
var upstreamQuality = regexp.MustCompile(`new Quality\(\s*\d+,\s*"([^"]+)",\s*QualitySource\.(\w+),\s*(\d+)(?:,\s*Modifier\.(\w+))?\s*\)`)

// qualitySources read each app's QualitySource as release facts: its
// origin and the modifier it carries.
var qualitySources = map[string]map[string][2]string{
	"radarr": {
		"UNKNOWN": {"0", "0"}, "CAM": {"release.OriginCAM", "0"}, "TELESYNC": {"release.OriginTelesync", "0"},
		"TELECINE": {"release.OriginTelecine", "0"}, "WORKPRINT": {"release.OriginWorkprint", "0"}, "DVD": {"release.OriginDVD", "0"},
		"TV": {"release.OriginTV", "0"}, "WEBDL": {"release.OriginWEBDL", "0"}, "WEBRIP": {"release.OriginWEBRip", "0"}, "BLURAY": {"release.OriginBluray", "0"},
	},
	"sonarr": {
		"Unknown": {"0", "0"}, "Television": {"release.OriginTV", "0"}, "TelevisionRaw": {"release.OriginTV", "release.ModRawHD"},
		"Web": {"release.OriginWEBDL", "0"}, "WebRip": {"release.OriginWEBRip", "0"}, "DVD": {"release.OriginDVD", "0"},
		"Bluray": {"release.OriginBluray", "0"}, "BlurayRaw": {"release.OriginBluray", "release.ModRemux"},
	},
}

var (
	qualityModifiers = map[string]string{
		"NONE": "0", "REGIONAL": "release.ModRegional", "SCREENER": "release.ModScreener", "RAWHD": "release.ModRawHD",
		"BRDISK": "release.ModBRDisk", "REMUX": "release.ModRemux",
	}
	qualityResolutions = map[string]string{
		"0": "0", "360": "release.R360p", "480": "release.R480p", "540": "release.R540p", "576": "release.R576p",
		"720": "release.R720p", "1080": "release.R1080p", "2160": "release.R2160p",
	}
)

const trashQualityTypes = `package upstream

import "github.com/jatassi/slipstream/internal/release"

// Quality is one of Radarr's or Sonarr's qualities, by its name, as the
// release facts its Quality.cs gives it.
type Quality struct {
	Name       string
	Origin     release.Origin
	Modifier   release.Modifier
	Resolution release.Resolution
}

var (
`

// trashQualities writes each app's qualities as release facts, read from
// its Quality.cs, and returns how many it wrote.
func trashQualities(t *tree, p pins, cos map[string]checkout) (int, error) {
	var b strings.Builder
	b.WriteString(trashQualityTypes)
	var sources []checkout
	var files []string
	n := 0
	for _, f := range p.Trash.Qualities {
		co := cos[f.From]
		sources = append(sources, co)
		if !slices.Contains(files, f.File) {
			files = append(files, f.File)
		}
		src, err := co.read(f.File)
		if err != nil {
			return 0, err
		}
		fmt.Fprintf(&b, "\t%s = []Quality{\n", goIdent(f.From, "qualities"))
		for line := range strings.Lines(string(src)) {
			code, _, _ := strings.Cut(line, "//")
			m := upstreamQuality.FindStringSubmatch(code)
			if m == nil {
				continue
			}
			source, okSource := qualitySources[f.From][m[2]]
			res, okRes := qualityResolutions[m[3]]
			modifier, okMod := source[1], m[4] == ""
			if !okMod {
				modifier, okMod = qualityModifiers[m[4]]
			}
			if !okSource || !okRes || !okMod {
				return 0, fmt.Errorf("%s %s: quality %q has source %s, resolution %s and modifier %q, which arr-sync can't read as release facts", co.Name, f.File, m[1], m[2], m[3], m[4])
			}
			fmt.Fprintf(&b, "\t\t{%q, %s, %s, %s},\n", m[1], source[0], modifier, res)
			n++
		}
		b.WriteString("\t}\n")
	}
	b.WriteString(")\n")
	out, err := goFile(sources, files, b.String())
	if err != nil {
		return 0, err
	}
	t.add(path.Join(p.Trash.QualitiesOwner, "internal/upstream/zz_qualities.go"), out)
	return n, nil
}
