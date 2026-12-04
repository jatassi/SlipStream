package trash

import (
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/trash/internal/upstream"
)

// qualities are each app's quality names, each by the quality SlipStream
// reads a release of it as: its Quality.cs source, modifier and resolution
// through the parser's own quality reading.
var qualities = map[App]map[string]release.Quality{
	Radarr: readAs(upstream.RadarrQualities),
	Sonarr: readAs(upstream.SonarrQualities),
}

func readAs(qs []upstream.Quality) map[string]release.Quality {
	m := map[string]release.Quality{}
	for _, q := range qs {
		if read, ok := release.QualityAs(q.Origin, q.Modifier, q.Resolution); ok {
			m[q.Name] = read
		}
	}
	return m
}

// QualityOf is the quality SlipStream reads a release of app's quality
// name as, and false for a name it has none for, such as Unknown.
func QualityOf(app App, name string) (release.Quality, bool) {
	q, ok := qualities[app][name]
	return q, ok
}
