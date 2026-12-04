package trash

// namingFields are the naming field each TRaSH naming section's templates
// set: the folder, a level or a file variant.
var namingFields = map[App]map[string]string{
	Radarr: {"folder": "folder", "file": "file.standard"},
	Sonarr: {
		"series": "folder", "season": "levels.1",
		"episodes.standard": "file.standard", "episodes.daily": "file.daily", "episodes.anime": "file.absolute",
	},
}

// NamingField is the naming field app's naming section sets, and false for
// a section SlipStream has none for.
func NamingField(app App, section string) (string, bool) {
	f, ok := namingFields[app][section]
	return f, ok
}
