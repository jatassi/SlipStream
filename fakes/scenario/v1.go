package scenario

import (
	"cmp"
	"io/fs"
	"net/netip"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/fakes/v1db"
	"github.com/jatassi/slipstream/internal/torrent/clients"
)

// V1 is a SlipStream v1 0.10.1 install on one Node, which the world writes
// as v1's database before any Node starts, for the first setup step that
// brings it in.
type V1 struct {
	Node string `jsonschema:"required" yaml:"node"`
	// Path is the database file inside the world's v1 folder, '/'
	// separated. Empty puts it where v1 keeps it by default on the Node's
	// OS, so the Node suggests it.
	Path string `yaml:"path,omitempty"`
	// Roots are v1's root folders, each written under the media dir with
	// its files before any Node starts.
	Roots  []V1Root `jsonschema:"required,minItems=1" yaml:"roots"`
	Movies []V1Work `yaml:"movies,omitempty"`
	Series []V1Work `yaml:"series,omitempty"`
	// People are v1's users, the first admin the Admin who signs in to v1.
	People   []V1Person  `jsonschema:"required,minItems=1" yaml:"people"`
	Requests []V1Request `yaml:"requests,omitempty"`
	// Mail is v1's Email connection, sending through fakes/smtp with no
	// sign-in, which becomes SlipStream's mail server.
	Mail bool `yaml:"mail,omitempty"`
	// DownloadClient is v1's download client, at the v1 Node's front for
	// the fake of its kind, which plays it as it plays a Node's own.
	DownloadClient *DownloadClient `yaml:"download_client,omitempty"`
}

// V1Root is a v1 root folder at Folder in the media dir. A Work folder in
// it that no movie or series names is a stray folder.
type V1Root struct {
	Name        string      `jsonschema:"required"                                   yaml:"name"`
	ContentType string      `jsonschema:"required,enum=movie,enum=series"            yaml:"content_type"`
	Folder      string      `jsonschema:"required,pattern=^[a-z0-9][a-z0-9._-]*$" yaml:"folder"`
	Files       []MediaFile `yaml:"files,omitempty"`
}

// V1Work is a v1 movie by its TMDB id or series by its TVDB id, in Folder
// of the root named Root. Its title and year come from the catalog.
type V1Work struct {
	ID     int64  `jsonschema:"required,minimum=1" yaml:"id"`
	Root   string `jsonschema:"required"           yaml:"root"`
	Folder string `jsonschema:"required"           yaml:"folder"`
}

// V1Person is a v1 user. A username that is an address is the email the
// person comes over with.
type V1Person struct {
	Username string `jsonschema:"required" yaml:"username"`
	Admin    bool   `yaml:"admin,omitempty"`
	Disabled bool   `yaml:"disabled,omitempty"`
}

// V1Request is a v1 Request for a whole movie or series in the catalog.
type V1Request struct {
	By          string `jsonschema:"required"                                                                                           yaml:"by"`
	ContentType string `jsonschema:"required,enum=movie,enum=series"                                                                    yaml:"content_type"`
	ID          int64  `jsonschema:"required,minimum=1"                                                                                 yaml:"id"`
	Status      string `jsonschema:"required,enum=pending,enum=approved,enum=denied,enum=searching,enum=downloading,enum=failed,enum=available" yaml:"status"`
}

var v1Modules = map[string]v1db.Module{"movie": v1db.ModuleMovie, "series": v1db.ModuleTV}

func (s Scenario) checkV1(add func(format string, args ...any)) {
	v := s.V1
	if v == nil {
		return
	}
	if !slices.ContainsFunc(s.Nodes, func(n Node) bool { return n.Name == v.Node }) {
		add("v1 is on node %s, which the Scenario doesn't list", v.Node)
	}
	if v.Path != "" && (!fs.ValidPath(v.Path) || v.Path == ".") {
		add("v1 path %q is not a relative path of '/' separated names inside the world's folder", v.Path)
	}
	v.checkRoots(add)
	for _, w := range v.Movies {
		v.checkWork(add, s, "movie", w)
	}
	for _, w := range v.Series {
		v.checkWork(add, s, "series", w)
	}
	v.checkPeople(add)
	if c := v.DownloadClient; c != nil {
		node := Node{Name: v.Node, Setup: SetupController, DownloadClients: []DownloadClient{*c}}
		node.checkClients(add)
		if i := slices.IndexFunc(s.Nodes, func(n Node) bool { return n.Name == v.Node }); i >= 0 &&
			slices.ContainsFunc(s.Nodes[i].DownloadClients, func(o DownloadClient) bool { return o.Kind == c.Kind }) {
			add("v1's %s download client is on node %s, which has its own", c.Kind, v.Node)
		}
	}
	for i, r := range v.Requests {
		what := "v1 request " + strconv.Itoa(i+1)
		if !slices.ContainsFunc(v.People, func(p V1Person) bool { return p.Username == r.By }) {
			add("%s is by %s, who isn't in v1's people", what, r.By)
		}
		if !s.catalogHas(r.ContentType, strconv.FormatInt(r.ID, 10)) {
			add("%s asks for %s %d, which the catalog doesn't list", what, r.ContentType, r.ID)
		}
	}
}

func (v V1) checkRoots(add func(format string, args ...any)) {
	var names, folders []string
	for _, r := range v.Roots {
		switch {
		case slices.Contains(names, r.Name):
			add("v1 has two roots named %s", r.Name)
		case slices.Contains(folders, r.Folder):
			add("v1 has two roots in folder %s", r.Folder)
		case !folderName.MatchString(r.Folder):
			add("v1 root %s folder %q does not match %s", r.Name, r.Folder, folderName)
		}
		names, folders = append(names, r.Name), append(folders, r.Folder)
		if len(r.Files) > 0 {
			Library{Folders: []LibraryFolder{{Folder: r.Folder, Files: r.Files}}}.checkFolders(add)
		}
	}
}

func (v V1) checkWork(add func(format string, args ...any), s Scenario, t string, w V1Work) {
	what := "v1 " + t + " " + strconv.FormatInt(w.ID, 10)
	i := slices.IndexFunc(v.Roots, func(r V1Root) bool { return r.Name == w.Root })
	switch {
	case i < 0:
		add("%s is in root %s, which v1 doesn't list", what, w.Root)
	case v.Roots[i].ContentType != t:
		add("%s is in root %s, which holds %s", what, w.Root, v.Roots[i].ContentType)
	}
	if !fs.ValidPath(w.Folder) || w.Folder == "." || strings.ContainsAny(w.Folder, unportable) {
		add("%s folder %q is not a relative path of '/' separated names without %s", what, w.Folder, unportable)
	}
	if !s.catalogHas(t, strconv.FormatInt(w.ID, 10)) {
		add("%s isn't in the catalog", what)
	}
}

func (v V1) checkPeople(add func(format string, args ...any)) {
	if !slices.ContainsFunc(v.People, func(p V1Person) bool { return p.Admin }) {
		add("v1 has no admin among its people")
	}
	for i, p := range v.People {
		if slices.ContainsFunc(v.People[:i], func(o V1Person) bool { return strings.EqualFold(o.Username, p.Username) }) {
			add("v1 lists person %s twice", p.Username)
		}
	}
}

// v1Epoch is when the v1 install's rows were written, relative to which
// each row's dates fall.
var v1Epoch = time.Date(2026, 3, 2, 15, 11, 12, 0, time.UTC)

// Description is the v1 install as v1db writes it, its roots under media,
// its Email connection at mail and its download client at client. The
// world's media files are a few kilobytes, so v1 imported files of any
// size.
func (v V1) Description(s Scenario, media string, mail, client netip.AddrPort) v1db.Description {
	at := func(days int) time.Time { return v1Epoch.AddDate(0, 0, days) }
	admin := v.People[slices.IndexFunc(v.People, func(p V1Person) bool { return p.Admin })].Username
	anySize := 0
	d := v1db.Description{Settings: map[string]string{"requests_portal_enabled": "true"}, MinimumFileSizeMB: &anySize}
	for i, p := range v.People {
		d.Users = append(d.Users, v1db.User{Username: p.Username, Admin: p.Admin, AutoApprove: p.Admin, Disabled: p.Disabled, Created: at(i - 400)})
	}
	for _, r := range v.Roots {
		d.Roots = append(d.Roots, v1db.Root{Name: r.Name, Path: filepath.Join(media, r.Folder), Module: v1Modules[r.ContentType]})
	}
	for _, t := range []string{"movie", "series"} {
		d.Profiles = append(d.Profiles, v1db.Profile{Name: "HD", Module: v1Modules[t], Cutoff: 10, Allowed: []int{9, 10, 11}, Upgrades: true, Strategy: "balanced"})
	}
	for _, w := range v.Movies {
		m, _ := s.TMDB.Movie(w.ID)
		status := "missing"
		if v.holds(w) {
			status = "available"
		}
		d.Movies = append(d.Movies, v1db.Movie{Title: m.Title, Year: year(m.Released), TMDB: w.ID, IMDB: m.IMDbID, Root: w.Root, Folder: w.Folder,
			Profile: "HD", Monitored: true, Status: status, AddedBy: admin, Added: at(-300)})
	}
	for _, w := range v.Series {
		d.Series = append(d.Series, v1Series(s, w, admin, at(-250)))
	}
	for i, r := range v.Requests {
		d.Requests = append(d.Requests, v1Request(s, r, at(i-30)))
	}
	if v.Mail {
		d.Notifications = append(d.Notifications, v1db.Notification{Name: "Email", Type: "email", Enabled: true, Settings: map[string]any{
			"server": mail.Addr().String(), "port": int(mail.Port()), "useTLS": false, "encryption": "never",
			"from": "slipstream@v1.example.test", "to": "admin@v1.example.test",
		}, Events: map[string]bool{"grab": true}})
	}
	if c := v.DownloadClient; c != nil {
		d.Clients = append(d.Clients, v1Client(*c, client))
	}
	return d
}

// v1Client is c as v1 stored it, at at.
func v1Client(c DownloadClient, at netip.AddrPort) v1db.Client {
	out := v1db.Client{Name: cmp.Or(c.Name, clients.Kind(c.Kind).Facts().Name), Type: c.Kind, Host: at.Addr().String(), Port: int(at.Port()),
		Username: c.Username, Password: c.Password, Category: c.Label, Enabled: true, Cleanup: "leave", ImportDelay: int(c.ImportDelay / time.Second)}
	if c.Kind == string(clients.Transmission) {
		out.URLBase = "/transmission/"
	}
	return out
}

// holds is whether any of the root's files lies in w's folder.
func (v V1) holds(w V1Work) bool {
	i := slices.IndexFunc(v.Roots, func(r V1Root) bool { return r.Name == w.Root })
	return slices.ContainsFunc(v.Roots[i].Files, func(f MediaFile) bool { return strings.HasPrefix(f.Path, w.Folder+"/") })
}

func v1Series(s Scenario, w V1Work, admin string, added time.Time) v1db.Series {
	c, _ := s.TVDB.Find(w.ID)
	sr := v1db.Series{Title: c.Name, TVDB: w.ID, TMDB: c.TMDB, Root: w.Root, Folder: w.Folder, Profile: "HD", Monitored: true,
		Production: c.Status, AddedBy: admin, Added: added}
	for _, se := range c.Seasons {
		season := v1db.Season{Number: se.Number, Monitored: se.Number > 0}
		for _, e := range se.Episodes {
			aired, _ := time.Parse(time.DateOnly, e.Aired)
			if sr.Year == 0 && se.Number > 0 && !aired.IsZero() {
				sr.Year = aired.Year()
			}
			season.Episodes = append(season.Episodes, v1db.Episode{Number: e.Number, Title: e.Name, Aired: aired, Monitored: season.Monitored, Status: "missing"})
		}
		sr.Seasons = append(sr.Seasons, season)
	}
	return sr
}

func v1Request(s Scenario, r V1Request, created time.Time) v1db.Request {
	out := v1db.Request{By: r.By, Status: v1db.Status(r.Status), Created: created}
	if r.ContentType == "movie" {
		m, _ := s.TMDB.Movie(r.ID)
		out.Entity, out.TMDB, out.Title, out.Year = v1db.EntityMovie, r.ID, m.Title, year(m.Released)
	} else {
		c, _ := s.TVDB.Find(r.ID)
		out.Entity, out.TVDB, out.Title = v1db.EntitySeries, r.ID, c.Name
	}
	if r.Status != string(v1db.StatusPending) && r.Status != string(v1db.StatusDenied) {
		out.Approved = created
	}
	return out
}

func year(date string) int {
	y, _, _ := strings.Cut(date, "-")
	n, _ := strconv.Atoi(y)
	return n
}
