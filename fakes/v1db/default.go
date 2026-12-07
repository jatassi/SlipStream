package v1db

import "time"

// Default is a v1 install with one of each thing the import reads: the
// Admin login and a second admin, Members (an address username, a
// disabled one, limits of NULL, 0, a number and one above 100), current and
// legacy quality profiles, api_key, a Transmission client, Prowlarr, Plex,
// an enabled Email connection, Member connections of a sending and a
// never-sending provider, Requests in every status and entity with
// follows, and two Works under movies and tv, the root folders' paths.
func Default(movies, tv string) Description {
	at := func(days int) time.Time {
		return time.Date(2026, 3, 2, 15, 11, 12, 123456700, time.UTC).AddDate(0, 0, days)
	}
	reset := time.Date(2026, 3, 9, 5, 0, 0, 0, time.UTC)
	none, five, many := 0, 5, 150
	return Description{
		Settings: map[string]string{
			"api_key":                      "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			"portal_jwt_secret":            "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210",
			"requests_portal_enabled":      "true",
			"requests_default_movie_quota": "4",
			"default_root_folder_movie":    "1",
			"default_root_folder_tv":       "2",
		},
		Users: []User{
			{Username: "admin", Admin: true, Created: at(-400)},
			{Username: "maya@example.com", Created: at(-300),
				Limits: []Limit{{Module: ModuleMovie, Reset: reset}, {Module: ModuleTV, Quota: &none, Reset: reset}},
				Connections: []Connection{
					{Type: "discord", Name: "Maya's Discord", Enabled: true, OnAvailable: true, OnApproved: true, OnDenied: true,
						Settings: map[string]any{"webhookUrl": "https://discord.example/api/webhooks/1/maya-secret", "username": "SlipStream", "includePosters": true}},
					{Type: "ntfy", Name: "Maya's ntfy", Enabled: true, OnAvailable: true,
						Settings: map[string]any{"serverUrl": "https://ntfy.example", "topic": "maya", "password": "ntfy-secret", "priority": 3}},
				}},
			{Username: "theo", Disabled: true, Created: at(-200),
				Limits: []Limit{{Module: ModuleMovie, Quota: &five, Used: 2, Profile: "HD", Reset: reset}}},
			{Username: "june", AutoApprove: true, Created: at(-100),
				Limits: []Limit{{Module: ModuleMovie, Quota: &many, Reset: reset}}},
			{Username: "deputy", Admin: true, Created: at(-50)},
		},
		Profiles: []Profile{
			{Name: "HD", Module: ModuleMovie, Cutoff: 11, Allowed: []int{9, 10, 11}, Upgrades: true, Strategy: "balanced",
				HDR: Attr{Mode: "preferred", Values: []string{"DV", "HDR10"}}},
			{Name: "Any", Module: ModuleMovie, Cutoff: 10, Allowed: []int{4, 5, 6, 8, 9, 10}, AutoApprove: true, Strategy: "aggressive",
				Video: Attr{Mode: "notAllowed", Values: []string{"AV1"}}, Legacy: true},
			{Name: "HD", Module: ModuleTV, Cutoff: 10, Allowed: []int{8, 9, 10}, Upgrades: true, Strategy: "resolution_only"},
		},
		Roots: []Root{
			{Name: "Movies", Path: movies, Module: ModuleMovie, FreeSpace: 4 << 40},
			{Name: "Shows", Path: tv, Module: ModuleTV, FreeSpace: 2 << 40},
		},
		Movies: []Movie{
			{Title: "The Quiet Orchard", Year: 2019, TMDB: 900001, IMDB: "tt9000001", Root: "Movies", Folder: "The Quiet Orchard (2019)",
				Profile: "HD", Monitored: true, Status: "available", Released: at(-2500), Added: at(-350),
				Files: []File{{Name: "The Quiet Orchard (2019) - Bluray-1080p.mkv", Size: 8 << 30, Quality: 11, Imported: at(-349)}}},
			{Title: "Paper Lanterns", Year: 2021, TMDB: 900002, Root: "Movies", Folder: "Paper Lanterns (2021)",
				Profile: "Any", Monitored: true, Status: "missing", Released: at(-1800), AddedBy: "maya@example.com", Added: at(-20)},
		},
		Series: []Series{
			{Title: "Harbor Lights", Year: 2024, TVDB: 800001, TMDB: 700001, Root: "Shows", Folder: "Harbor Lights (2024)",
				Profile: "HD", Monitored: true, Production: "continuing", Added: at(-330),
				Seasons: []Season{
					{Number: 1, Monitored: true, Episodes: []Episode{
						{Number: 1, Title: "Low Tide", Aired: at(-700), Monitored: true, Status: "available",
							File: &File{Name: "Season 01/Harbor Lights - S01E01 - Low Tide.mkv", Size: 2 << 30, Quality: 10, Imported: at(-320)}},
						{Number: 2, Title: "Breakwater", Aired: at(-693), Monitored: true, Status: "available",
							File: &File{Name: "Season 01/Harbor Lights - S01E02 - Breakwater.mkv", Size: 2 << 30, Quality: 10, Imported: at(-320)}},
					}},
					{Number: 2, Monitored: true, Episodes: []Episode{
						{Number: 1, Title: "Fog Signal", Aired: at(-5), Monitored: true, Status: "missing"},
						{Number: 2, Title: "Undertow", Aired: at(30), Monitored: true, Status: "unreleased"},
					}},
				}},
		},
		Clients: []Client{
			{Name: "Transmission", Type: "transmission", Host: "192.168.1.20", Port: 9091, Username: "seed", Password: "transmission-secret",
				Category: "slipstream", URLBase: "/transmission/", Priority: 50, Enabled: true, Cleanup: "leave"},
		},
		Prowlarr: &Prowlarr{Enabled: true, URL: "http://192.168.1.20:9696", APIKey: "prowlarr-secret",
			Indexers: []ProwlarrIndexer{{ID: 3, Priority: 10, ContentType: "both"}, {ID: 7, Priority: 25, ContentType: "movies"}}},
		Notifications: []Notification{
			{Name: "Plex", Type: "plex", Enabled: true, Settings: map[string]any{
				"authToken": "plex-secret", "clientId": "v1-client", "serverId": "plex-server-1", "sectionIds": []int{1, 2},
				"pathMappings": []map[string]string{}, "updateLibrary": true, "usePartialRefresh": true,
			}, Events: map[string]bool{"import": true, "upgrade": true, "movie:deleted": true, "tv:deleted": true}},
			{Name: "Email", Type: "email", Enabled: true, Settings: map[string]any{
				"server": "smtp.example", "port": 587, "useTLS": true, "encryption": "preferred", "username": "mailer",
				"password": "smtp-secret", "from": "slipstream@example.com", "to": "admin@example.com", "useHtml": true,
			}, Events: map[string]bool{"grab": true, "import": true, "health_issue": true, "app_update": true}, HealthWarnings: true},
		},
		Requests: []Request{
			{By: "maya@example.com", Entity: EntityMovie, Status: StatusPending, TMDB: 900003, Title: "North of Nowhere", Year: 2025, Created: at(-3), Followers: []string{"june"}},
			{By: "maya@example.com", Entity: EntitySeries, Status: StatusApproved, TVDB: 800001, Title: "Harbor Lights", Year: 2024, Seasons: []int{1, 2}, Future: true,
				ApprovedBy: "admin", Approved: at(-329), Created: at(-331)},
			{By: "theo", Entity: EntitySeason, Status: StatusDenied, TVDB: 800002, Title: "Saltmarsh", Year: 2022, Season: 1, Seasons: []int{1},
				DeniedReason: "Not on this server", Created: at(-150)},
			{By: "june", Entity: EntityEpisode, Status: StatusSearching, TVDB: 800001, Title: "Harbor Lights", Year: 2024, Season: 2, Episode: 1,
				Approved: at(-4), Created: at(-4)},
			{By: "june", Entity: EntityMovie, Status: StatusDownloading, TMDB: 900002, Title: "Paper Lanterns", Year: 2021,
				Approved: at(-20), Created: at(-20), Followers: []string{"maya@example.com"}},
			{By: "maya@example.com", Entity: EntitySeason, Status: StatusFailed, TVDB: 800001, Title: "Harbor Lights", Year: 2024, Season: 2, Seasons: []int{2},
				ApprovedBy: "deputy", Approved: at(-6), Created: at(-7)},
			{By: "admin", Entity: EntityMovie, Status: StatusAvailable, TMDB: 900001, Title: "The Quiet Orchard", Year: 2019,
				ApprovedBy: "admin", Approved: at(-350), Created: at(-350), Followers: []string{"maya@example.com", "theo"}},
		},
	}
}
