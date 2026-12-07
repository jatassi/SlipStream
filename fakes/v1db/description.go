package v1db

import "time"

// Description is what a v1 install holds beyond its migrations. Rows refer
// to each other by name: a User by Username, a Root by Name, a Profile by
// Name within its Module, a Movie by TMDB and a Series by TVDB. A zero
// time or number is NULL.
type Description struct {
	// Settings are upserted into v1's settings table, such as api_key.
	Settings map[string]string
	// MinimumFileSizeMB is import_settings.minimum_file_size_mb; nil keeps
	// v1's 100.
	MinimumFileSizeMB *int
	Users             []User
	Profiles          []Profile
	Roots             []Root
	Movies            []Movie
	Series            []Series
	Clients           []Client
	Prowlarr          *Prowlarr
	Notifications     []Notification
	Requests          []Request
}

// Module is v1's module_type.
type Module string

const (
	ModuleMovie Module = "movie"
	ModuleTV    Module = "tv"
)

// User is a portal_users row: the Admin login, a second admin, or a Member.
// v1 writes every admin with auto_approve on.
type User struct {
	Username    string
	Admin       bool
	Disabled    bool
	AutoApprove bool
	Created     time.Time
	Limits      []Limit
	Connections []Connection
}

// Limit is a portal_user_module_settings row. A nil Quota uses the
// default, 0 is unlimited. Reset is period_start, which holds the next
// weekly reset.
type Limit struct {
	Module  Module
	Quota   *int
	Used    int
	Profile string
	Reset   time.Time
}

// Connection is a Member's user_notifications row.
type Connection struct {
	Type        string
	Name        string
	Settings    map[string]any
	Enabled     bool
	OnAvailable bool
	OnApproved  bool
	OnDenied    bool
}

// Profile is a quality_profiles row. Allowed and Cutoff are v1 quality ids
// (1-18). Legacy writes the attribute columns in the pre-items shape.
type Profile struct {
	Name            string
	Module          Module
	Cutoff          int
	Allowed         []int
	Upgrades        bool
	AutoApprove     bool
	Strategy        string
	CutoffOverrides bool
	HDR             Attr
	Video           Attr
	Audio           Attr
	Channels        Attr
	Legacy          bool
}

// Attr is one attribute column: Values all set to Mode (acceptable,
// preferred, required or notAllowed).
type Attr struct {
	Mode   string
	Values []string
}

// Root is a root_folders row. Path is stored as given: a Windows v1 keeps
// the backslashes filepath.Abs gave it.
type Root struct {
	Name      string
	Path      string
	Module    Module
	FreeSpace int64
}

// Movie is a movies row in Root's folder Folder.
type Movie struct {
	Title     string
	Year      int
	TMDB      int64
	IMDB      string
	Root      string
	Folder    string
	Profile   string
	Monitored bool
	Status    string
	Released  time.Time
	AddedBy   string
	Added     time.Time
	Files     []File
}

// File is a movie_files or episode_files row. Name is relative to its
// Work's folder and may hold a season folder. Quality is a v1 quality id.
type File struct {
	Name     string
	Size     int64
	Quality  int
	Imported time.Time
}

// Series is a series row with its seasons and episodes.
type Series struct {
	Title      string
	Year       int
	TVDB       int64
	TMDB       int64
	Root       string
	Folder     string
	Profile    string
	Monitored  bool
	Production string
	AddedBy    string
	Added      time.Time
	Seasons    []Season
}

type Season struct {
	Number    int
	Monitored bool
	Episodes  []Episode
}

type Episode struct {
	Number    int
	Title     string
	Aired     time.Time
	Monitored bool
	Status    string
	File      *File
}

// Client is a download_clients row.
type Client struct {
	Name        string
	Type        string
	Host        string
	Port        int
	Username    string
	Password    string
	APIKey      string
	Category    string
	URLBase     string
	SSL         bool
	Priority    int
	Enabled     bool
	ImportDelay int
	Cleanup     string
	SeedRatio   *float64
}

// Prowlarr is the prowlarr_config singleton and its per-indexer settings.
type Prowlarr struct {
	Enabled  bool
	URL      string
	APIKey   string
	Indexers []ProwlarrIndexer
}

// ProwlarrIndexer is keyed by Prowlarr's own indexer id. ContentType is
// movies, series or both.
type ProwlarrIndexer struct {
	ID          int
	Priority    int
	ContentType string
}

// Notification is an Admin notifications row; Plex is one with type plex.
type Notification struct {
	Name           string
	Type           string
	Enabled        bool
	Settings       map[string]any
	Events         map[string]bool
	HealthWarnings bool
}

// Entity is a Request's entity_type.
type Entity string

const (
	EntityMovie   Entity = "movie"
	EntitySeries  Entity = "series"
	EntitySeason  Entity = "season"
	EntityEpisode Entity = "episode"
)

// Status is a Request's status.
type Status string

const (
	StatusPending     Status = "pending"
	StatusApproved    Status = "approved"
	StatusDenied      Status = "denied"
	StatusSearching   Status = "searching"
	StatusDownloading Status = "downloading"
	StatusFailed      Status = "failed"
	StatusAvailable   Status = "available"
)

// Statuses are every Request status v1 stores.
var Statuses = []Status{StatusPending, StatusApproved, StatusDenied, StatusSearching, StatusDownloading, StatusFailed, StatusAvailable}

// Request is a requests row. A movie Request is keyed by TMDB, the rest by
// TVDB; media_id points at the library row with that id when there is one.
// An empty ApprovedBy is NULL, as v1 writes for an automatic approval.
type Request struct {
	By           string
	Entity       Entity
	Status       Status
	TMDB         int64
	TVDB         int64
	Title        string
	Year         int
	Season       int
	Episode      int
	Seasons      []int
	Future       bool
	DeniedReason string
	ApprovedBy   string
	Approved     time.Time
	Created      time.Time
	Followers    []string
}

type quality struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Source     string `json:"source"`
	Resolution int    `json:"resolution"`
	Weight     int    `json:"weight"`
}

type profileItem struct {
	Quality quality `json:"quality"`
	Allowed bool    `json:"allowed"`
}

// qualities is v1's fixed quality table; an id is its index plus one.
var qualities = []quality{
	{1, "SDTV", "tv", 480, 1},
	{2, "DVD", "dvd", 480, 2},
	{3, "WEBRip-480p", "webrip", 480, 3},
	{4, "HDTV-720p", "tv", 720, 4},
	{5, "WEBRip-720p", "webrip", 720, 5},
	{6, "WEBDL-720p", "webdl", 720, 6},
	{7, "Bluray-720p", "bluray", 720, 7},
	{8, "HDTV-1080p", "tv", 1080, 8},
	{9, "WEBRip-1080p", "webrip", 1080, 9},
	{10, "WEBDL-1080p", "webdl", 1080, 10},
	{11, "Bluray-1080p", "bluray", 1080, 11},
	{12, "Remux-1080p", "remux", 1080, 12},
	{13, "HDTV-2160p", "tv", 2160, 13},
	{14, "WEBRip-2160p", "webrip", 2160, 14},
	{15, "WEBDL-2160p", "webdl", 2160, 15},
	{16, "Bluray-2160p", "bluray", 2160, 16},
	{17, "Remux-2160p", "remux", 2160, 17},
	{18, "CAM", "cam", 0, 0},
}
