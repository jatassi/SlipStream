package scenario

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/role"
)

func singleMachine() Scenario {
	return Scenario{
		Name:        "single-machine",
		Description: "One Node set up as the Controller with the first Admin created through the Setup code.",
		Seed:        "single-machine",
		Admin:       &Admin{Email: "ada@example.test", DisplayName: "Ada Okafor", PIN: "2468"},
		Nodes:       []Node{{Name: "home", Setup: SetupController}},
		Timings:     node.TimingsBlock{Node: node.Timings{StopDeadline: 15 * time.Second}},
		TMDB:        quietOrchard(),
		Releases:    quietOrchardReleases(),
		Tracker:     Tracker{Interval: 5 * time.Second},
		Library:     movieLibrary(),
	}
}

func quietOrchardReleases() []Release {
	return []Release{
		{Name: "The.Quiet.Orchard.2021.1080p.WEB-DL.H264-FKW", TMDBID: 9000001, Video: &Video{Width: 1920, Height: 1080, Seconds: 6}, Seeders: 12, Seeded: true, AdvertisedSize: 8804682957},
		{Name: "The.Quiet.Orchard.2021.720p.WEB-DL.H264-FKW", TMDBID: 9000001, Video: &Video{Width: 1280, Height: 720, Seconds: 6}, Seeders: 40, AdvertisedSize: 4724464026},
	}
}

func movieLibrary() *Library {
	return &Library{
		StorageLevels: &LibraryLevels{},
		Roots:         []LibraryRoot{{ContentType: "movie", Folder: "movies"}},
		Indexers:      []LibraryIndexer{{Name: "Fixture Site", Kind: "torznab", Site: "torznab"}},
	}
}

func quietOrchard() *TMDB {
	return &TMDB{Movies: []TMDBMovie{{ID: 9000001, IMDbID: "tt9000001", Title: "The Quiet Orchard", Released: "2021-04-16", Runtime: 104 * time.Minute}}}
}

func TestLoadLeavesUnsetTimingsZero(t *testing.T) {
	got, err := Load("single-machine")
	if err != nil {
		t.Fatal(err)
	}
	if want := singleMachine(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Load(single-machine) = %+v, want %+v", got, want)
	}
}

func TestLoadReadsTheHomeScenario(t *testing.T) {
	got, err := Load("home")
	if err != nil {
		t.Fatal(err)
	}
	want := Scenario{
		Name:        "home",
		Description: "Two Nodes. The Controller home holds every Role but Acquire and Relaying. The Worker seedbox pairs by Join Code and holds Searching and Downloading. A leecher from outside connects in to the seedbox once it runs the 1080p release, so the seedbox's listen port reads reachable. Grace joins as a Member by Signup link, and fakes/smtp is the email setting. The media dir holds shelf-movies and shelf-series, a library on disk no root names, for an Admin to add as roots: Work folders tagged with an id, named by title and year, ambiguous and unknown, a sample, bonus features, a loose file, episodes numbered S02E05 and 2x05 in season folders and flat, an episode the series lacks, and every HDR format.",
		Seed:        "home",
		Admin:       &Admin{Email: "ada@example.test", DisplayName: "Ada Okafor", PIN: "2468"},
		Members:     []Member{{Email: "grace@example.test", DisplayName: "Grace Hopper", PIN: "1357"}},
		Mail:        true,
		Nodes: []Node{
			{Name: "home", Setup: SetupController, Roles: []role.Name{role.Storage, role.Converting, role.Subtitles, role.Metadata, role.MediaServerLink, role.Notifying, role.Serving}},
			{Name: "seedbox", Setup: SetupJoin, Roles: []role.Name{role.Searching, role.Downloading}},
		},
		Timings:  node.TimingsBlock{Node: node.Timings{StopDeadline: 15 * time.Second}},
		TMDB:     &TMDB{Movies: append(quietOrchard().Movies, shelfMovies...)},
		TVDB:     shelfSeries(),
		Releases: quietOrchardReleases(),
		Tracker:  Tracker{Interval: 5 * time.Second},
		Leecher:  &Leecher{Node: "seedbox", Release: "The.Quiet.Orchard.2021.1080p.WEB-DL.H264-FKW"},
		Library:  movieLibrary(),
	}
	folders := got.Library.Folders
	got.Library.Folders = nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Load(home) = %+v, want %+v", got, want)
	}
	shelves := map[string][]string{}
	hdr := map[string]bool{}
	for _, f := range folders {
		for _, m := range f.Files {
			shelves[f.Folder] = append(shelves[f.Folder], m.Path)
			hdr[m.Video.HDR] = true
		}
	}
	wantShelves := map[string][]string{
		"shelf-movies": {
			"Lanterns at Low Tide (2016) {tmdb-9000101}/Lanterns at Low Tide (2016).mkv",
			"Saltmarsh Radio (2018)/Saltmarsh Radio (2018).mkv",
			"Saltmarsh Radio (2018)/Saltmarsh Radio (2018)-sample.mkv",
			"Saltmarsh Radio (2018)/Featurettes/Making Saltmarsh Radio.mkv",
			"Nightfall/Nightfall.mkv",
			"Grandma's 80th Birthday (2019)/Grandma's 80th Birthday (2019).mkv",
			"Copper Kettle (2012).mkv",
		},
		"shelf-series": {
			"The Tin Signal [tvdbid-9100201]/Season 01/The Tin Signal - S01E01.mkv",
			"The Tin Signal [tvdbid-9100201]/Season 02/The Tin Signal - S02E05.mkv",
			"The Tin Signal [tvdbid-9100201]/Season 02/The Tin Signal - S02E06.mkv",
			"Brass Meridian (2015)/Brass Meridian - 2x05.mkv",
			"Brass Meridian (2015)/Brass Meridian - S03E09.mkv",
		},
	}
	if !reflect.DeepEqual(shelves, wantShelves) {
		t.Errorf("home's folders hold %v, want %v", shelves, wantShelves)
	}
	if len(hdr) != len(HDRKinds) {
		t.Errorf("home's folders have HDR %v, want each of %v", hdr, HDRKinds)
	}
}

var shelfMovies = []TMDBMovie{
	{ID: 9000101, IMDbID: "tt9000101", Title: "Lanterns at Low Tide", Released: "2016-09-09", Runtime: 118 * time.Minute},
	{ID: 9000102, IMDbID: "tt9000102", Title: "Saltmarsh Radio", Released: "2018-05-25", Runtime: 97 * time.Minute},
	{ID: 9000103, IMDbID: "tt9000103", Title: "Nightfall", Released: "1998-10-30", Runtime: 91 * time.Minute},
	{ID: 9000104, IMDbID: "tt9000104", Title: "Nightfall", Released: "2014-10-17", Runtime: 109 * time.Minute},
	{ID: 9000105, IMDbID: "tt9000105", Title: "Copper Kettle", Released: "2012-02-03", Runtime: 88 * time.Minute},
}

func shelfSeries() *TVDB {
	return &TVDB{Series: []TVDBSeries{
		{ID: 9100201, Name: "The Tin Signal", Status: "continuing", Seasons: []TVDBSeason{
			{Number: 1, Episodes: []TVDBEpisode{{ID: 9120101, Number: 1, Name: "Static", Aired: "2019-01-07"}, {ID: 9120102, Number: 2, Name: "Carrier Wave", Aired: "2019-01-14"}}},
			{Number: 2, Episodes: []TVDBEpisode{{ID: 9120205, Number: 5, Name: "Dead Air", Aired: "2020-02-03"}, {ID: 9120206, Number: 6, Name: "Sign Off", Aired: "2020-02-10"}}},
		}},
		{ID: 9100202, Name: "Brass Meridian", Status: "ended", Seasons: []TVDBSeason{
			{Number: 1, Episodes: []TVDBEpisode{{ID: 9220101, Number: 1, Name: "Noon", Aired: "2015-03-02"}}},
			{Number: 2, Episodes: []TVDBEpisode{{ID: 9220205, Number: 5, Name: "Longitude", Aired: "2016-03-28"}}},
		}},
	}}
}

func TestLoadRefusesANameOutsideTheCatalog(t *testing.T) {
	_, err := Load("office")
	if want := "scenario office is not in the catalog (adjust, auto-search, busy-feed, catalog-sites, cgnat-home, conversion, dead-controller, external-clients, external-kinds, fault-loop, first-run, five-indexers-one-late, full-backups-folder, gone-with-rss, handover, hold, home, hostile-worker, imports, indexers, limited-tracker, low-space-warning, low-space, magnets, manual-search, media-servers, moves, movies, music, offline-destination, pack-beats-singles, packs, playback, ported-sites, remote-cgnat, remote-double-nat, remote-ipv6-igd2, remote-ipv6-only, remote-ipv6, remote-mappable, remote-nat66, remote-nptv6, remote-open, remote-own-proxy, remote-relay-move, remote-relay, remote-single-machine, remote-vpn, repair, requests, restore-in-place-after-grab, scale, seedbox-nas, seeding-routing, seeding, series-files-scale, series-scale, series, serving, showcase, single-machine, sizes, subtitles, targets, torrents, update-backup-fails, update-everywhere, update-pulled, update-rollback, update-trial-fails, update-worker-fails)"; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %s", err, want)
	}
}

func thirtyTwoNodes() string {
	names := make([]string, 32)
	for i := range names {
		names[i] = "{name: n" + strconv.Itoa(i) + "}"
	}
	return strings.Join(names, ", ")
}

func TestParseRefuses(t *testing.T) {
	cases := []struct {
		name, yaml, want string
	}{
		{
			"unknown key",
			"seed: x\nnodes: [{name: home, setup: none}]\nfavourite: 1\n",             //nolint:misspell // an unknown key is the point
			"scenario x: line 3: field favourite not found in type scenario.Scenario", //nolint:misspell // an unknown key is the point
		},
		{
			"unknown timings key",
			"seed: x\nnodes: [{name: home, setup: none}]\ntimings:\n  node:\n    stop_dedline: 5s\n",
			"scenario x: line 5: field stop_dedline not found in type node.Timings",
		},
		{
			"duplicate key",
			"seed: x\nnodes: [{name: home, setup: none}]\nseed: y\n",
			`scenario x: line 3: mapping key "seed" already defined at line 1`,
		},
		{
			"setup outside the closed set",
			"seed: x\nnodes:\n  - name: home\n    setup: relay\n",
			`scenario x: line 4: setup "relay" is not one of none, controller, join`,
		},
		{
			"name in the file",
			"name: other\nseed: x\nnodes: [{name: home, setup: none}]\n",
			"scenario x: line 1: field name not found in type scenario.Scenario",
		},
		{
			"duration that is not one",
			"seed: x\nnodes: [{name: home, setup: none}]\ntimings: {node: {stop_deadline: soon}}\n",
			"scenario x: line 3: cannot unmarshal !!str `soon` into time.Duration",
		},
		{
			"advertised size without a unit",
			"seed: x\nnodes: [{name: home, setup: none}]\nreleases: [{name: A, tmdb_id: 1, video: {width: 2, height: 2, seconds: 1}, advertised_size: 8.2}]\n",
			`scenario x: line 3: size "8.2" is not a number and a unit such as 8.2GiB`,
		},
		{
			"node name",
			"seed: x\nnodes: [{name: Home_1, setup: none}]\n",
			`scenario x: node name "Home_1" does not match ^[a-z][a-z0-9-]{0,15}$`,
		},
		{
			"pin",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"12a4\"}\nnodes: [{name: home, setup: controller}]\n",
			`scenario x: admin pin "12a4" is not four digits`,
		},
		{
			"members without an admin",
			"seed: x\nmembers: [{email: grace@example.test, display_name: Grace, pin: \"1357\"}]\nnodes: [{name: home, setup: none}]\n",
			"scenario x: members are set, but no admin issues their Signup links",
		},
		{
			"mail without an admin",
			"seed: x\nmail: true\nnodes: [{name: home, setup: none}]\n",
			"scenario x: mail is set, but no admin saves it",
		},
		{
			"notify without an admin",
			"seed: x\nnotify: [discord]\nnodes: [{name: home, setup: none}]\n",
			"scenario x: notify is set, but no admin adds the connections",
		},
		{
			"notify of a provider SlipStream has none of",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnotify: [matrix]\nnodes: [{name: home, setup: controller}]\n",
			"scenario x: notify matrix is not a provider",
		},
		{
			"notify of one provider twice",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnotify: [discord, slack, discord]\nnodes: [{name: home, setup: controller}]\n",
			"scenario x: notify lists discord twice",
		},
		{
			"notify of email without mail",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnotify: [email]\nnodes: [{name: home, setup: controller}]\n",
			"scenario x: notify lists email, so mail is required",
		},
		{
			"member email used twice",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nmembers: [{email: Ada@Example.test, display_name: Ada Again, pin: \"1357\"}]\nnodes: [{name: home, setup: controller}]\n",
			"scenario x: member email Ada@Example.test is used twice",
		},
		{
			"member pin",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nmembers: [{email: grace@example.test, display_name: Grace, pin: \"135\"}]\nnodes: [{name: home, setup: controller}]\n",
			`scenario x: member grace@example.test pin "135" is not four digits`,
		},
		{
			"requests the library can't hold",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\n" +
				"members: [{email: sam@example.test, display_name: Sam, pin: \"1357\", requests: {limits: {movie: 101, series: 1}}}]\n" +
				"nodes: [{name: home, setup: controller}]\n" +
				"tmdb: {movies: [{id: 1, imdb_id: tt0000001, title: A}]}\n" +
				"library:\n  roots: [{content_type: movie, folder: movies}]\n" +
				"requests: [{by: lin@example.test, content_type: movie, key: \"2\"}, {by: sam@example.test, content_type: series, key: \"1\"}]\n",
			"scenario x: member sam@example.test request limit for movie is 101; a limit is 0 to 100\n" +
				"scenario x: member sam@example.test has a request limit for series, which no library root holds\n" +
				"scenario x: request 1 is by lin@example.test, who isn't a member\n" +
				"scenario x: request 1 asks for movie 2, which the catalog doesn't list\n" +
				"scenario x: request 2 asks for a series, which no library root holds\n" +
				"scenario x: request 2 asks for series 1, which the catalog doesn't list",
		},
		{
			"request followers",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\n" +
				"members: [{email: sam@example.test, display_name: Sam, pin: \"1357\"}, {email: lin@example.test, display_name: Lin, pin: \"9753\"}]\n" +
				"nodes: [{name: home, setup: controller}]\n" +
				"tmdb: {movies: [{id: 1, imdb_id: tt0000001, title: A}]}\n" +
				"library:\n  roots: [{content_type: movie, folder: movies}]\n" +
				"requests: [{by: sam@example.test, content_type: movie, key: \"1\", followers: [Sam@example.test, kim@example.test, lin@example.test, LIN@example.test]}]\n",
			"scenario x: request 1 is followed by Sam@example.test, who made it\n" +
				"scenario x: request 1 is followed by kim@example.test, who isn't a member\n" +
				"scenario x: request 1 lists follower LIN@example.test twice",
		},
		{
			"member connections",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\n" +
				"members:\n" +
				"  - email: sam@example.test\n    display_name: Sam\n    pin: \"1357\"\n" +
				"    connections:\n" +
				"      - {provider: email}\n" +
				"      - {provider: discord}\n" +
				"      - {provider: discord}\n" +
				"      - {provider: pushover, host: \"http://192.168.1.20\"}\n" +
				"      - {provider: webhook, host: \"http://hooks.example.test/x\"}\n" +
				"      - {provider: gotify, host: \"ftp://192.168.1.20\"}\n" +
				"nodes: [{name: home, setup: controller}]\n",
			"scenario x: member sam@example.test connection email is not a provider a Member adds\n" +
				"scenario x: member sam@example.test has two connections named Discord\n" +
				"scenario x: member sam@example.test connection Pushover has a host, and Pushover's address is fixed\n" +
				`scenario x: member sam@example.test connection Webhook host "http://hooks.example.test/x" is not an http or https URL with an IP address` + "\n" +
				`scenario x: member sam@example.test connection Gotify host "ftp://192.168.1.20" is not an http or https URL with an IP address`,
		},
		{
			"ready wait",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller}]\n" +
				"request_settings: {ready_wait: 25h}\n",
			"scenario x: request_settings is set, and no library seeds the Requests\n" +
				"scenario x: request_settings ready_wait is 25h0m0s; it is whole minutes from 0 to 24h0m0s",
		},
		{
			"ready wait between minutes",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller}]\n" +
				"library:\n  roots: [{content_type: movie, folder: movies}]\n" +
				"request_settings: {ready_wait: 90s}\n",
			"scenario x: request_settings ready_wait is 1m30s; it is whole minutes from 0 to 24h0m0s",
		},
		{
			"two controllers",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller}, {name: work, setup: controller}]\n",
			"scenario x: nodes home, work are all controller; a Scenario has at most one",
		},
		{
			"admin without a controller",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: none}]\n",
			"scenario x: admin is set, but no node is controller",
		},
		{
			"controller without an admin",
			"seed: x\nnodes: [{name: home, setup: controller}]\n",
			"scenario x: node home is controller, so admin is required",
		},
		{
			"join without an earlier controller",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: box, setup: join}, {name: home, setup: controller}]\n",
			"scenario x: node box is join, so an earlier node must be controller",
		},
		{
			"tmdb movie",
			"seed: x\nnodes: [{name: home, setup: none}]\ntmdb:\n  movies:\n    - {id: 0, imdb_id: nm1, title: \"\", released: 2021-4-16, runtime: 90s}\n    - {id: 0, imdb_id: tt0000001, title: Again, released: 2021-02-30, runtime: 90m}\n",
			"scenario x: tmdb movie \"\" has id 0; ids start at 1\n" +
				"scenario x: tmdb movie 0 imdb_id \"nm1\" is not tt and seven or more digits\n" +
				"scenario x: tmdb movie 0 has no title\n" +
				"scenario x: tmdb movie 0 released \"2021-4-16\" is not YYYY-MM-DD\n" +
				"scenario x: tmdb movie 0 runtime 1m30s is not whole minutes\n" +
				"scenario x: tmdb movie \"Again\" has id 0; ids start at 1\n" +
				"scenario x: tmdb movie 0 is listed twice\n" +
				"scenario x: tmdb movie 0 released \"2021-02-30\" is not YYYY-MM-DD",
		},
		{
			"series ids that disagree",
			"seed: x\nnodes: [{name: home, setup: none}]\n" +
				"tmdb: {series: [{id: 10, tvdb: 1, name: A}, {id: 20, tvdb: 3, name: B}]}\n" +
				"tvdb: {series: [{id: 1, name: A, status: ended, tmdb: 11}, {id: 2, name: B, status: ended, tmdb: 20}]}\n",
			"scenario x: tmdb series 10 names tvdb series 1, which names tmdb series 11\n" +
				"scenario x: tvdb series 2 names tmdb series 20, which names tvdb series 3",
		},
		{
			"tmdb recorded artwork",
			"seed: x\nnodes: [{name: home, setup: none}]\ntmdb:\n  movies:\n    - id: 1\n      imdb_id: tt0000001\n      title: A\n      runtime: 90m\n" +
				"      images:\n        - {shape: poster, path: /n0tSt0red.jpg, width: 500, height: 750}\n        - {shape: logo, path: /a_b.png}\n" +
				"        - {shape: backdrop, path: /n0tSt0red.png, width: 1280}\n        - {shape: backdrop, width: 1280, height: 720}\n" +
				"      credits:\n        cast: [{id: 2, name: B, profile: /n0tSt0red.jpg}]\n        crew: [{id: 3, name: C, department: Directing, job: Director, profile: n0Slash.jpg}]\n",
			"scenario x: tmdb movie 1 image /n0tSt0red.jpg is not in fakes/internal/artwork/files\n" +
				"scenario x: tmdb movie 1 image \"/a_b.png\" is not a TMDB file path such as /abc123.jpg\n" +
				"scenario x: tmdb movie 1 image /n0tSt0red.png has width 1280 and height 0; set both or neither\n" +
				"scenario x: tmdb movie 1 image /n0tSt0red.png is not in fakes/internal/artwork/files\n" +
				"scenario x: tmdb movie 1 backdrop image has a size and no path\n" +
				"scenario x: tmdb movie 1 profile /n0tSt0red.jpg is not in fakes/internal/artwork/files\n" +
				"scenario x: tmdb movie 1 profile \"n0Slash.jpg\" is not a TMDB file path such as /abc123.jpg",
		},
		{
			"roles on an Unclaimed node",
			"seed: x\nnodes: [{name: home, setup: none, roles: [searching]}]\n",
			"scenario x: node home has roles, but only controller and join nodes hold Roles",
		},
		{
			"a challenge solver on a node outside searching",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller, roles: [storage], challenge_solver: true}]\n",
			"scenario x: node home has a challenge solver, but doesn't hold searching",
		},
		{
			"a role twice",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller, roles: [searching, storage, searching]}]\n",
			"scenario x: node home holds role searching twice",
		},
		{
			"a role that is not one",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller, roles: [acquire]}]\n",
			`scenario x: node home role "acquire" isn't a Role`,
		},
		{
			"two relaying nodes",
			"seed: x\nadmin: {email: ada@example.test, display_name: Ada, pin: \"2468\"}\nnodes: [{name: home, setup: controller, roles: [relaying]}, {name: box, setup: join, roles: [relaying]}]\n",
			"scenario x: nodes home, box all hold relaying; at most one Node does",
		},
		{
			"names used twice",
			"seed: x\nnodes: [{name: home}, {name: home}]\n",
			"scenario x: node name home is used twice",
		},
		{
			"no nodes",
			"seed: x\nnodes: []\n",
			"scenario x: has 0 nodes; a Scenario has 1 to 31",
		},
		{
			"an unknown key in a fault rule and its query",
			"seed: x\nnodes: [{name: home}]\nfaults:\n  - id: a\n    target: tmdb\n    fault: hang\n    count: 2\n    after: {kind: cue, nodes: home}\n",
			"scenario x: line 7: field count not found in type fault.Rule\n" +
				"scenario x: line 8: field nodes not found in type events.Query",
		},
		{
			"a fault the grammar refuses",
			"seed: x\nnodes: [{name: home}]\nfaults:\n  - {id: a, target: tmdb, fault: throttle=fast}\n",
			`scenario x: line 4: rule "a": fault throttle=fast: rate "fast" needs /s`,
		},
		{
			"fault rules without an id, twice the same or without a fault",
			"seed: x\nnodes: [{name: home}]\nfaults:\n  - {target: tmdb, fault: hang}\n  - {id: a, target: tmdb, fault: reset}\n  - {id: a, target: tmdb}\n",
			"scenario x: fault 1 has no id\n" +
				"scenario x: fault id a is used twice\n" +
				"scenario x: fault a names no fault",
		},
		{
			"download clients",
			"seed: x\nnodes:\n  - name: box\n    setup: none\n    download_clients: [{kind: utorrent, version: \"3.6\"}, {kind: deluge, version: \"2.1\", username: ada}]\n" +
				"  - name: home\n    setup: controller\n    download_clients:\n" +
				"      - {kind: transmission, pair: true, grabs_to: true}\n      - {kind: transmission, version: \"4.1\", grabs_to: true}\n" +
				"admin: {email: a@example.test, display_name: A, pin: \"1234\"}\n",
			"scenario x: node box has download clients, but doesn't hold downloading\n" +
				"scenario x: node box download client kind \"utorrent\" is not one of [qbittorrent transmission deluge rtorrent]\n" +
				"scenario x: node box deluge download client has a username, which Deluge doesn't take\n" +
				"scenario x: node box has download clients, and no library adds them\n" +
				"scenario x: node home transmission download client names no version\n" +
				"scenario x: node home transmission download client pairs its folder, but names none\n" +
				"scenario x: node home has two transmission download clients; the world adds at most one of each kind\n" +
				"scenario x: node home sends its New Grabs to 2 download clients; at most one\n" +
				"scenario x: node home has download clients, and no library adds them",
		},
		{
			"media servers",
			"seed: x\nnodes:\n  - name: home\n    setup: controller\n    media_servers: [{kind: plex, name: P, sign_in: key, roots: [{folder: films}], runs_on: attic, custom: [plex.example.test]}]\n" +
				"  - name: den\n    setup: join\n    media_servers: [{kind: kodi, name: K}, {kind: plex, name: Q, users: [grace]}]\n" +
				"  - name: nas\n    setup: join\n    roles: [storage, media-server-link]\n    media_servers: [{kind: jellyfin, name: J, runs_on: nas, mapping: mapped, plex_pass: off, published: [\"https://jf.example.test\"]}]\n" +
				"admin: {email: a@example.test, display_name: A, pin: \"1234\"}\n" +
				"library: {roots: [{content_type: movie, folder: movies}]}\n",
			"scenario x: media server P signs in with key, but Plex signs in only with the plex.tv PIN\n" +
				"scenario x: media server P runs on attic, which isn't a Node\n" +
				"scenario x: media server P publishes \"plex.example.test\", which isn't an http or https URL with a host\n" +
				"scenario x: media server P holds root films, which the library doesn't name\n" +
				"scenario x: media server P holds no library root\n" +
				"scenario x: node den reaches media servers, but doesn't hold media-server-link\n" +
				"scenario x: node den media server kind \"kodi\" is not one of [plex jellyfin emby]\n" +
				"scenario x: node den reaches a second plex; the world plays at most one of each kind\n" +
				"scenario x: media server Q lists users, which only Jellyfin and Emby take\n" +
				"scenario x: media server Q holds no library root\n" +
				"scenario x: media server J sets custom, mapping, ipv6 or plex_pass, which only Plex takes\n" +
				"scenario x: media server J holds no library root",
		},
		{
			"media server libraries",
			"seed: x\nnodes:\n  - name: home\n    setup: controller\n" +
				"    media_servers: [{kind: plex, name: P, roots: [{folder: movies, library: Mixed}, {folder: tv, library: Mixed}]}]\n" +
				"admin: {email: a@example.test, display_name: A, pin: \"1234\"}\n" +
				"library: {roots: [{content_type: movie, folder: movies}, {content_type: series, folder: tv}]}\n",
			"scenario x: media server P puts roots of movie and series in library Mixed; a library holds one Content Type",
		},
		{
			"media server plays",
			"seed: x\nnodes:\n  - name: home\n    setup: controller\n    media_servers:\n" +
				"      - kind: plex\n        name: P\n        unlisted: [movies/B/b.mkv]\n        plays:\n" +
				"          - {player: {name: TV, key: tv}, user: u, file: movies/A/a.mkv, version: movies/A/b.mkv, video: direct, audio: direct, subtitles: none}\n" +
				"          - {player: {name: TV, key: \"\"}, user: u, file: films/c.mkv, video: copy, audio: direct, subtitles: shown, count: 51}\n" +
				"          - {player: {name: TV, key: tv}, user: u, file: movies/A/a.mkv, video: direct, audio: direct, subtitles: none, reasons: [VideoCodecNotSupported], hardware: true}\n" +
				"      - kind: jellyfin\n        name: J\n        plays:\n" +
				"          - {player: {name: TV, key: tv}, user: u, file: movies/A/a.mkv, version: movies/A/b.mkv, video: direct, audio: direct, subtitles: none}\n" +
				"          - {player: {name: TV, key: tv}, user: u, file: movies/A/a.mkv, version: movies/C/c.mkv, video: transcode, audio: direct, subtitles: burned, received: {height: 720}, count: 50}\n" +
				"          - {player: {name: TV, key: tv}, user: u, file: movies/A/a.mkv, version: shelf/d.mkv, video: transcode, audio: transcode, subtitles: none, count: 50}\n" +
				"admin: {email: a@example.test, display_name: A, pin: \"1234\"}\n" +
				"library:\n  roots: [{content_type: movie, folder: movies}]\n  folders:\n" +
				"    - folder: movies\n      files:\n" +
				"        - {path: A/a.mkv, video: {width: 64, height: 64, seconds: 1, hdr: sdr}}\n" +
				"        - {path: C/c.mkv, video: {width: 64, height: 64, seconds: 1, hdr: sdr}}\n" +
				"    - folder: shelf\n      files: [{path: d.mkv, video: {width: 64, height: 64, seconds: 1, hdr: sdr}}]\n",
			"scenario x: media server P leaves out movies/B/b.mkv, which no library folder holds\n" +
				"scenario x: media server P play of movies/A/a.mkv names a version, which only Jellyfin and Emby take\n" +
				"scenario x: media server P play of films/c.mkv names a file no library folder holds\n" +
				"scenario x: media server P play of films/c.mkv names no player key\n" +
				`scenario x: media server P play of films/c.mkv plays video "copy", audio "direct" and subtitles "shown"; video and audio are direct, transcode or none, subtitles none, direct or burned` + "\n" +
				"scenario x: media server P play of films/c.mkv plays 51 times; it plays 1 to 50\n" +
				"scenario x: media server P play of movies/A/a.mkv gives reasons, hardware or received facts, but no stream transcodes\n" +
				"scenario x: media server J play of movies/A/a.mkv names version movies/A/b.mkv, which no library folder holds\n" +
				"scenario x: media server J play of movies/A/a.mkv names version movies/C/c.mkv, which isn't in its folder\n" +
				"scenario x: media server J play of movies/A/a.mkv names version shelf/d.mkv, which isn't in its folder\n" +
				"scenario x: media server J plays 101 sessions at once; one look keeps 100",
		},
		{
			"member access",
			"seed: x\nnodes:\n  - name: home\n    setup: controller\n" +
				"    media_servers: [{kind: plex, name: P, show_to_members: true}, {kind: jellyfin, name: J}, {kind: emby, name: E, show_to_members: true}]\n" +
				"admin: {email: a@example.test, display_name: A, pin: \"1234\"}\n" +
				"plex_accounts: [{username: noor, email: noor@example.test}]\n" +
				"members:\n" +
				"  - {email: b@example.test, display_name: B, pin: \"1111\", access: [{server: P, state: waiting}, {server: J, state: active}]}\n" +
				"  - email: c@example.test\n    display_name: C\n    pin: \"2222\"\n    plex: {username: Noor, email: c@example.test}\n" +
				"    access: [{server: P, state: removed}, {server: E, state: shared}, {server: Z, state: offered}, {server: E, state: offered}, {server: P, state: gone}]\n" +
				"library: {roots: [{content_type: movie, folder: movies}]}\n",
			"scenario x: member b@example.test access to P is waiting, so plex is required\n" +
				"scenario x: member b@example.test has access to J, which isn't shown to members\n" +
				"scenario x: plex account Noor is listed twice\n" +
				"scenario x: member c@example.test access to P is removed, which only Jellyfin and Emby take\n" +
				"scenario x: member c@example.test access to E is shared, which only Plex takes\n" +
				"scenario x: member c@example.test has access to Z, which no node reaches\n" +
				"scenario x: member c@example.test lists access to E twice\n" +
				`scenario x: member c@example.test access to P is "gone", not one of [offered waiting shared active removed]` + "\n" +
				"scenario x: member c@example.test lists access to P twice",
		},
		{
			"automatic search out of range",
			"seed: x\nadmin: {email: a@example.test, display_name: A, pin: \"1234\"}\nnodes: [{name: home, setup: controller}]\n" +
				"library:\n  roots: [{content_type: movie, folder: movies}]\n" +
				"  targets: [{name: HD, tiers: [[webdl-1080p]], cutoff: webdl-1080p, hold: 192h}, {name: Soon, tiers: [[webdl-1080p]], cutoff: webdl-1080p, hold: 90s}]\n" +
				"  indexers: [{name: A, kind: torznab, site: torznab, searches_at_once: 11, limit: {count: 0, per: week}}]\n",
			"scenario x: library target HD holds 192h0m0s; a Hold is 0 to 7 days in whole minutes\n" +
				"scenario x: library target Soon holds 1m30s; a Hold is 0 to 7 days in whole minutes\n" +
				"scenario x: library indexer A has searches_at_once 11; it is 1 to 10, or 0 for the default\n" +
				"scenario x: library indexer A has a limit of 0 per \"week\"; it is 1 to 100000 per hour or day",
		},
		{
			"a feed played on a site that isn't Torznab",
			"seed: x\nadmin: {email: a@example.test, display_name: A, pin: \"1234\"}\nnodes: [{name: home, setup: controller}]\n" +
				"library:\n  roots: [{content_type: movie, folder: movies}]\n" +
				"  indexers: [{name: B, kind: rss, site: brook, tracker: Brook, media: [movie], no_paging: true}]\n",
			"scenario x: library indexer B sets how its feed lists uploads, which only a Torznab Indexer's site plays",
		},
		{
			"a v1 database outside the world's folder",
			"seed: x\nnodes: [{name: home}]\n" +
				"v1:\n  node: home\n  path: ../slipstream.db\n  roots: [{name: Movies, content_type: movie, folder: shelf}]\n  people: [{username: admin, admin: true}]\n",
			`scenario x: v1 path "../slipstream.db" is not a relative path of '/' separated names inside the world's folder`,
		},
		{
			"a v1 install whose rows name what it lacks",
			"seed: x\nnodes: [{name: home}]\n" +
				"v1:\n  node: den\n  roots: [{name: Movies, content_type: movie, folder: shelf}]\n" +
				"  movies: [{id: 7, root: Shows, folder: Seven (2001)}]\n" +
				"  people: [{username: maya}]\n  requests: [{by: theo, content_type: series, id: 8, status: pending}]\n",
			"scenario x: v1 is on node den, which the Scenario doesn't list\n" +
				"scenario x: v1 movie 7 is in root Shows, which v1 doesn't list\n" +
				"scenario x: v1 movie 7 isn't in the catalog\n" +
				"scenario x: v1 has no admin among its people\n" +
				"scenario x: v1 request 1 is by theo, who isn't in v1's people\n" +
				"scenario x: v1 request 1 asks for series 8, which the catalog doesn't list",
		},
		{
			"thirty-two nodes",
			"seed: x\nnodes: [" + thirtyTwoNodes() + "]\n",
			"scenario x: has 32 nodes; a Scenario has 1 to 31",
		},
		{
			"two problems at once",
			"seed: x\nnodes: [{name: Home}, {name: Home}]\n",
			"scenario x: node name \"Home\" does not match ^[a-z][a-z0-9-]{0,15}$\n" +
				"scenario x: node name \"Home\" does not match ^[a-z][a-z0-9-]{0,15}$\n" +
				"scenario x: node name Home is used twice",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse("x", []byte(c.yaml))
			if err == nil || err.Error() != c.want {
				t.Fatalf("err = %v, want %s", err, c.want)
			}
		})
	}
}

func TestAScenarioReadsItsAutomaticSearchSwitchesHoldsAndIndexerPacing(t *testing.T) {
	s, err := Parse("x", []byte("seed: x\nadmin: {email: a@example.test, display_name: A, pin: \"1234\"}\nnodes: [{name: home, setup: controller}]\n"+
		"library:\n  automatic_search: {backlog_search: false}\n  roots: [{content_type: movie, folder: movies}]\n"+
		"  targets: [{name: HD, tiers: [[webdl-1080p]], cutoff: webdl-1080p, hold: 2h}]\n"+
		"  indexers: [{name: A, kind: torznab, site: torznab, searches_at_once: 4, limit: {count: 2, per: hour}, uploads: 250, no_paging: true, always_late: true}]\n"))
	if err != nil {
		t.Fatal(err)
	}
	a, ix := s.Library.AutomaticSearch, s.Library.Indexers[0]
	if a == nil || a.BacklogSearch == nil || *a.BacklogSearch || a.RSSSync != nil {
		t.Errorf("automatic_search = %+v, want Backlog search off and RSS sync unset", a)
	}
	if got := s.Library.Targets[0].Hold; got != 2*time.Hour {
		t.Errorf("hold = %s, want 2h", got)
	}
	if ix.SearchesAtOnce != 4 || ix.Limit == nil || *ix.Limit != (LibraryLimit{Count: 2, Per: "hour"}) {
		t.Errorf("indexer = %+v, want 4 searches at once and a limit of 2 an hour", ix)
	}
	if ix.Uploads != 250 || !ix.NoPaging || !ix.AlwaysLate {
		t.Errorf("indexer = %+v, want 250 uploads on a feed that doesn't page and is always late", ix)
	}
}

func TestHashOfABuiltScenarioMatchesTheFile(t *testing.T) {
	loaded, err := Load("single-machine")
	if err != nil {
		t.Fatal(err)
	}
	built := singleMachine()
	if loaded.Hash() != built.Hash() {
		t.Fatalf("built hash %s, loaded hash %s", built.Hash(), loaded.Hash())
	}
	built.Timings.Node.StopDeadline = 6 * time.Second
	if loaded.Hash() == built.Hash() {
		t.Fatalf("a different stop_deadline kept hash %s", built.Hash())
	}
}

func TestYAMLReadsBackAsTheSameScenario(t *testing.T) {
	s := singleMachine()
	want := `description: One Node set up as the Controller with the first Admin created through the Setup code.
seed: single-machine
admin:
  email: ada@example.test
  display_name: Ada Okafor
  pin: "2468"
nodes:
  - name: home
    setup: controller
timings:
  node:
    stop_deadline: 15s
tmdb:
  movies:
    - id: 9000001
      imdb_id: tt9000001
      title: The Quiet Orchard
      released: "2021-04-16"
      runtime: 1h44m0s
releases:
  - name: The.Quiet.Orchard.2021.1080p.WEB-DL.H264-FKW
    tmdb_id: 9000001
    video:
      width: 1920
      height: 1080
      seconds: 6
    seeders: 12
    seeded: true
    advertised_size: 8.2GiB
  - name: The.Quiet.Orchard.2021.720p.WEB-DL.H264-FKW
    tmdb_id: 9000001
    video:
      width: 1280
      height: 720
      seconds: 6
    seeders: 40
    advertised_size: 4.4GiB
tracker:
  interval: 5s
library:
  storage_levels:
    warn_below: 0B
    error_below: 0B
  roots:
    - content_type: movie
      folder: movies
  indexers:
    - name: Fixture Site
      kind: torznab
      site: torznab
`
	if got := string(s.YAML()); got != want {
		t.Fatalf("YAML() =\n%s\nwant\n%s", got, want)
	}
	back, err := Parse("single-machine", s.YAML())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("read back %+v, want %+v", back, s)
	}
}

func TestYAMLWritesOnlyTheTimingsAScenarioSets(t *testing.T) {
	s := singleMachine()
	s.Timings.Live = live.Timings{Retry: 2 * time.Second}
	back, err := Parse(s.Name, s.YAML())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("read back %+v, want %+v", back, s)
	}
	want := "timings:\n  node:\n    stop_deadline: 15s\n  live:\n    retry: 2s\n"
	if got := string(s.YAML()); !strings.Contains(got, want+"tmdb:\n") {
		t.Fatalf("YAML() =\n%s\nwant it to hold\n%s", got, want)
	}
}

// TestFaultsLiveOnlyInTheFaultsBlock keeps every fault in the one
// vocabulary: no key beneath the Scenario but its faults block names one.
func TestFaultsLiveOnlyInTheFaultsBlock(t *testing.T) {
	var private []string
	var walk func(t reflect.Type, path string)
	walk = func(t reflect.Type, path string) {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct {
			return
		}
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("yaml"), ",")
			if name == "" || name == "-" {
				continue
			}
			key := strings.TrimPrefix(path+"."+name, ".")
			if key == "faults" {
				continue
			}
			if slices.ContainsFunc(strings.Split(name, "_"), func(w string) bool { return strings.HasPrefix(w, "fault") }) {
				private = append(private, key)
			}
			walk(f.Type, key)
		}
	}
	walk(reflect.TypeFor[Scenario](), "")
	if private != nil {
		t.Fatalf("scenario keys %v name faults outside the faults block; write them as fault rules", private)
	}
}
