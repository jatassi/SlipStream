package trash

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/works"
)

// Variant is whose file names TRaSH Guides' templates are for: its
// default, or a Media Server's.
type Variant string

const (
	DefaultNames Variant = "default"
	Plex         Variant = "plex"
	Jellyfin     Variant = "jellyfin"
	Emby         Variant = "emby"
)

// Variants are every Variant, in the order a list offers them.
func Variants() []Variant { return []Variant{DefaultNames, Plex, Jellyfin, Emby} }

// VariantFor is the Variant for the linked Media Servers' kinds: one
// kind's own, Jellyfin's for several, which every server reads, and the
// default for none.
func VariantFor(kinds []link.KindName) Variant {
	switch len(kinds) {
	case 0:
		return DefaultNames
	case 1:
		return Variant(kinds[0])
	}
	return Jellyfin
}

// namingKeys are the TRaSH Guides naming keys v sets for app, by naming
// field. Movies take the -tmdb variants, since every movie has a TMDB id
// here. TV takes the -tvdb series folder, and its episodes and seasons
// always take default: Sonarr's episode templates have no server variant.
func namingKeys(app App, v Variant) map[string]string {
	if app == Radarr {
		if v == DefaultNames {
			return map[string]string{"folder": "folder.default", "file.standard": "file.standard"}
		}
		return map[string]string{"folder": "folder." + string(v) + "-tmdb", "file.standard": "file." + string(v) + "-tmdb"}
	}
	folder := "series.default"
	if v != DefaultNames {
		folder = "series." + string(v) + "-tvdb"
	}
	return map[string]string{
		"folder": folder, "levels.1": "season.default",
		"file.standard": "episodes.standard.default", "file.daily": "episodes.daily.default", "file.absolute": "episodes.anime.default",
	}
}

// patchOf is the naming save that sets key to v, a template as canonical
// JSON, or to its default when v is nil.
func patchOf(key NamingKey, v json.RawMessage) setting.Patch {
	if v == nil {
		v = json.RawMessage("null")
	}
	return setting.Patch{string(key.ContentType) + ".naming." + key.Field: v}
}

// ErrNoTRaSH is a Content Type that reads no TRaSH Guides data.
var ErrNoTRaSH = errors.New("the Content Type reads no TRaSH Guides data")

// FileName is one template a file names save sets.
type FileName struct {
	Field    string
	Template string
}

// SetFileNames sets ct's folder and file templates to TRaSH Guides' for
// v, or for the linked Media Servers' kinds when v is nil, through
// naming's save and its check, and tracks each. It answers the templates
// it sets.
func (t *Trash) SetFileNames(ctx context.Context, by identity.Admin, ct works.TypeID, v *Variant, m files.Mode) ([]FileName, files.Impact, error) {
	w, err := t.read(ctx)
	if err != nil {
		return nil, files.Impact{}, err
	}
	snap, err := t.Current(ctx)
	if err != nil {
		return nil, files.Impact{}, err
	}
	p := newPlanner(w, snap)
	names, err := p.fileNames(t, ct, v)
	if err != nil {
		return nil, files.Impact{}, err
	}
	impact, err := t.Save(ctx, by, p.plan, m, nil)
	return names, impact, err
}

func (p *planner) fileNames(t *Trash, ct works.TypeID, v *Variant) ([]FileName, error) {
	app, ok := t.AppOf(ct)
	if !ok {
		return nil, ErrNoTRaSH
	}
	variant := VariantFor(p.w.servers)
	if v != nil {
		variant = *v
	}
	keys := namingKeys(app, variant)
	s := Step{names: []namingSave{{contentType: ct, patch: setting.Patch{}}}}
	var out []FileName
	for _, field := range slices.Sorted(maps.Keys(keys)) {
		text, ok, err := namingTheirs(p.snap.Guide(app), keys[field], field)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("TRaSH Guides %s has no naming %s", p.snap.Commit, keys[field])
		}
		local := NamingKey{ContentType: ct, Field: field}
		tr := Tracking{ID: NewTrackingID()}
		if i := slices.IndexFunc(p.w.all, func(o Tracking) bool { return o.Key.Kind == NamingKind && o.Local.Naming == local }); i >= 0 {
			tr = p.w.all[i]
		}
		tr.Key, tr.Local, tr.Removed = Key{App: app, Kind: NamingKind, Upstream: keys[field]}, Local{Naming: local}, false
		value := canonical(text)
		maps.Copy(s.names[0].patch, patchOf(local, value))
		s.Keys = append(s.Keys, tr.Key)
		s.applied = append(s.applied, row{tracking: withBase(tr, Fields{"template": value}, p.snap.Commit)})
		out = append(out, FileName{Field: field, Template: text})
	}
	p.add(s)
	return out, nil
}
