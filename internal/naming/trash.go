package naming

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/internal/formats"
)

// FromTRaSH is a TRaSH Guides folder and file template of app as
// SlipStream's. The folder's ({Release Year}) becomes {(Release Year)}, so
// a missing year prints nothing. A movie file's edition token, Radarr's
// {Edition Tags} read as {Edition}, moves to right after the " - " that
// follows the folder name, and {Target} follows it. An episode file gets
// " - {Edition} {Target}" before its first release or media token. Every
// other token stays as TRaSH Guides writes it.
func FromTRaSH(app formats.Dialect, folder, file string) (string, string, error) {
	folder = strings.ReplaceAll(folder, "({Release Year})", "{(Release Year)}")
	t, err := Parse(file)
	if err != nil {
		return "", "", err
	}
	switch app {
	case formats.Radarr:
		file, err = filmFromTRaSH(folder, t)
	case formats.Sonarr:
		file = episodeFromTRaSH(t)
	default:
		err = fmt.Errorf("TRaSH Guides has no %s naming", app)
	}
	return folder, file, err
}

var editionKeys = []Key{KeyOf("Edition Tags"), KeyOf("Edition"), KeyOf("Edition Tag")}

func filmFromTRaSH(folder string, t Template) (string, error) {
	text, edition := t.text, "{Edition Tag}"
	if i := slices.IndexFunc(t.parts, func(p part) bool { r, ok := p.(*ref); return ok && slices.Contains(editionKeys, r.key) }); i >= 0 {
		r := t.parts[i].(*ref)
		edition = editionOf(r)
		before, after := text[:r.at], text[r.at+len(r.text):]
		if strings.HasSuffix(before, " ") {
			after = strings.TrimPrefix(after, " ")
		}
		text = before + after
	}
	rest, ok := strings.CutPrefix(text, folder)
	if !ok {
		return "", errors.New("the file template doesn't start with the folder template")
	}
	rest = strings.TrimPrefix(rest, dash)
	if rest != "" && !strings.HasPrefix(rest, " ") {
		rest = " " + rest
	}
	return folder + dash + edition + " {Target}" + rest, nil
}

// editionOf is Radarr's edition token as SlipStream's: Plex's
// {edition-{Edition Tags}} as {Edition Tag}, and {Edition Tags} as
// {Edition} with its prefix and suffix.
func editionOf(r *ref) string {
	if r.tag == editionTag {
		return "{Edition Tag}"
	}
	if r.key == KeyOf("Edition Tags") {
		return strings.Replace(r.text, r.name, "Edition", 1)
	}
	return r.text
}

func episodeFromTRaSH(t Template) string {
	for _, p := range t.parts {
		if r, ok := p.(*ref); ok && isFact(r) {
			before := t.text[:r.at]
			trimmed := strings.TrimRight(before, " ")
			return trimmed + dash + "{Edition} {Target}" + before[len(trimmed):] + t.text[r.at:]
		}
	}
	return t.text + dash + "{Edition} {Target}"
}

// isFact reports that r is one of the core's release or media tokens.
func isFact(r *ref) bool {
	for i := range core {
		if core[i].key == r.key {
			return core[i].Group == GroupRelease || core[i].Group == GroupMedia
		}
	}
	return false
}
