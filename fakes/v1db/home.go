package v1db

import (
	"net/netip"
	"path/filepath"
	"time"
)

const (
	homeAPIKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	homeJWT    = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"
	homeHook   = "maya-hook-secret"
	homeClient = "transmission-secret"
	homeMail   = "smtp-secret"
)

// HomeSecrets are the secrets Home holds.
var HomeSecrets = []string{homeAPIKey, homeJWT, homeHook, homeClient, homeMail}

// Home is a v1 install over the home Scenario's shelves under media:
// four movies with folders there and one TMDB doesn't have, two series,
// a Member connection SlipStream can't write, a Request in every status
// and entity, and its mail server at mail with no sign-in. It holds
// HomeSecrets.
func Home(media string, mail netip.AddrPort) Description {
	at := func(days int) time.Time { return time.Date(2026, 3, 2, 15, 11, 12, 0, time.UTC).AddDate(0, 0, days) }
	movie := func(title string, year int, tmdb int64, folder, status string) Movie {
		return Movie{Title: title, Year: year, TMDB: tmdb, Root: "Movies", Folder: folder, Profile: "HD", Monitored: true, Status: status, Released: at(-3000), Added: at(-300)}
	}
	episode := func(n int, monitored bool) Episode {
		return Episode{Number: n, Aired: at(-2000), Monitored: monitored, Status: "available"}
	}
	return Description{
		Settings: map[string]string{"api_key": homeAPIKey, "portal_jwt_secret": homeJWT, "requests_portal_enabled": "true"},
		Users: []User{
			{Username: "admin", Admin: true, Created: at(-400)},
			{Username: "maya@example.test", Created: at(-300), Connections: []Connection{
				{Type: "discord", Name: "Maya's Discord", Enabled: true, OnAvailable: true, Settings: map[string]any{"webhookUrl": "https://discord.example/api/webhooks/1/" + homeHook}},
				{Type: "discord", Name: "Maya's broken Discord", Enabled: true, OnAvailable: true, Settings: map[string]any{"username": "SlipStream"}},
			}},
			{Username: "theo", Disabled: true, Created: at(-200)},
			{Username: "june", AutoApprove: true, Created: at(-100)},
			{Username: "deputy", Admin: true, Created: at(-50)},
		},
		Profiles: []Profile{
			{Name: "HD", Module: ModuleMovie, Cutoff: 11, Allowed: []int{9, 10, 11}, Upgrades: true, Strategy: "balanced"},
			{Name: "HD", Module: ModuleTV, Cutoff: 10, Allowed: []int{8, 9, 10}, Upgrades: true, Strategy: "balanced"},
		},
		Roots: []Root{
			{Name: "Movies", Path: filepath.Join(media, "shelf-movies"), Module: ModuleMovie},
			{Name: "Shows", Path: filepath.Join(media, "shelf-series"), Module: ModuleTV},
		},
		Movies: []Movie{
			movie("Lanterns at Low Tide", 2016, 9000101, "Lanterns at Low Tide (2016) {tmdb-9000101}", "available"),
			movie("Saltmarsh Radio", 2018, 9000102, "Saltmarsh Radio (2018)", "available"),
			movie("Nightfall", 2014, 9000104, "Nightfall", "available"),
			movie("The Quiet Orchard", 2021, 9000001, "The Quiet Orchard (2021)", "missing"),
			movie("Lost Reel", 2001, 9000999, "Lost Reel (2001)", "missing"),
		},
		Series: []Series{
			{Title: "The Tin Signal", Year: 2019, TVDB: 9100201, Root: "Shows", Folder: "The Tin Signal [tvdbid-9100201]", Profile: "HD", Monitored: true,
				Production: "continuing", Added: at(-250), Seasons: []Season{
					{Number: 1, Monitored: true, Episodes: []Episode{episode(1, true), episode(2, false)}},
					{Number: 2, Monitored: true, Episodes: []Episode{episode(5, false), episode(6, true)}},
				}},
			{Title: "Brass Meridian", Year: 2015, TVDB: 9100202, Root: "Shows", Folder: "Brass Meridian (2015)", Profile: "HD", Monitored: true,
				Production: "ended", Added: at(-240), Seasons: []Season{{Number: 1, Monitored: true}, {Number: 2, Monitored: false}}},
		},
		Clients: []Client{
			{Name: "Transmission", Type: "transmission", Host: "192.168.1.20", Port: 9091, Username: "seed", Password: homeClient,
				Category: "slipstream", URLBase: "/transmission/", Enabled: true, Cleanup: "leave"},
		},
		Notifications: []Notification{
			{Name: "Email", Type: "email", Enabled: true, Settings: map[string]any{
				"server": mail.Addr().String(), "port": int(mail.Port()), "useTLS": false, "encryption": "never",
				"password": homeMail, "from": "slipstream@home.test", "to": "ada@example.test",
			}, Events: map[string]bool{"grab": true}},
		},
		Requests: []Request{
			{By: "maya@example.test", Entity: EntityMovie, Status: StatusPending, TMDB: 9000105, Title: "Copper Kettle", Year: 2012, Created: at(-3)},
			{By: "maya@example.test", Entity: EntitySeries, Status: StatusApproved, TVDB: 9100201, Title: "The Tin Signal", Year: 2019, Seasons: []int{1, 2},
				ApprovedBy: "admin", Approved: at(-200), Created: at(-201)},
			{By: "theo", Entity: EntityMovie, Status: StatusDenied, TMDB: 9000103, Title: "Nightfall", Year: 1998, Created: at(-150)},
			{By: "june", Entity: EntityMovie, Status: StatusSearching, TMDB: 9000001, Title: "The Quiet Orchard", Year: 2021,
				Approved: at(-4), Created: at(-4), Followers: []string{"maya@example.test"}},
			{By: "maya@example.test", Entity: EntityMovie, Status: StatusDownloading, TMDB: 9000102, Title: "Saltmarsh Radio", Year: 2018,
				Approved: at(-20), Created: at(-20)},
			{By: "maya@example.test", Entity: EntitySeason, Status: StatusFailed, TVDB: 9100202, Title: "Brass Meridian", Year: 2015, Season: 2, Seasons: []int{2},
				ApprovedBy: "deputy", Approved: at(-6), Created: at(-7)},
			{By: "deputy", Entity: EntityMovie, Status: StatusAvailable, TMDB: 9000101, Title: "Lanterns at Low Tide", Year: 2016,
				ApprovedBy: "deputy", Approved: at(-290), Created: at(-290)},
			{By: "maya@example.test", Entity: EntityEpisode, Status: StatusApproved, TVDB: 9100201, Title: "The Tin Signal", Year: 2019, Season: 2, Episode: 5,
				ApprovedBy: "admin", Approved: at(-10), Created: at(-10)},
		},
	}
}
