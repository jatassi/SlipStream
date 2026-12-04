// Package trash reads TRaSH Guides' data and translates it into
// SlipStream's: its quality profiles into Targets, its Custom Formats into
// formats, its naming templates into naming's. It reads a snapshot, one
// TRaSH Guides commit in the snapshot store's content-addressed layout.
package trash

import (
	"encoding/json"

	"github.com/jatassi/slipstream/internal/formats"
)

// App is the app a TRaSH Guides file was written for, named as
// formats.Dialect names it.
type App string

const (
	Radarr App = "radarr"
	Sonarr App = "sonarr"
)

// Apps is every app TRaSH Guides writes for.
func Apps() []App { return []App{Radarr, Sonarr} }

func (a App) Dialect() formats.Dialect { return formats.Dialect(a) }

// Kind is the kind of thing a Key names.
type Kind string

const (
	FormatKind Kind = "format"
	TargetKind Kind = "target"
	NamingKind Kind = "naming"
)

// Key names one upstream thing. Upstream is the trash_id, or for naming
// "<section>.<variant>", such as "file.plex-tmdb".
type Key struct {
	App      App
	Kind     Kind
	Upstream string
}

// Field names one tracked value, such as "name", "condition:HDR10",
// "score:<format trash_id>" or "size:webdl-1080p.min".
type Field string

// Fields is a thing's values in SlipStream's form, each as canonical JSON.
// A field missing from the map has no value: no such condition, or a score
// of 0.
type Fields map[Field]json.RawMessage
