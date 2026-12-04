package trash

import "strings"

// namingFields are the naming field the templates under each of a TRaSH
// naming file's sections set: the folder, a level or a file variant. A
// section is the prefix of its templates' keys in Guide.Naming.
var namingFields = map[App]map[string]string{
	Radarr: {"folder.": "folder", "file.": "file.standard"},
	Sonarr: {
		"series.": "folder", "season.": "levels.1",
		"episodes.standard.": "file.standard", "episodes.daily.": "file.daily", "episodes.anime.": "file.absolute",
	},
}

// NamingField is the naming field the template under key of app's
// Guide.Naming sets, and false for a template SlipStream has no field for.
func NamingField(app App, key string) (string, bool) {
	for section, field := range namingFields[app] {
		if strings.HasPrefix(key, section) {
			return field, true
		}
	}
	return "", false
}
