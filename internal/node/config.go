package node

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/downloading"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/housekeeping"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/media"
	mslink "github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/metadata"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/netfacts"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/node/internal/config"
	"github.com/jatassi/slipstream/internal/node/internal/logs"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/notifying"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/providers/gestdown"
	"github.com/jatassi/slipstream/internal/providers/omdb"
	"github.com/jatassi/slipstream/internal/providers/plextv"
	"github.com/jatassi/slipstream/internal/providers/subdl"
	"github.com/jatassi/slipstream/internal/providers/subsource"
	"github.com/jatassi/slipstream/internal/providers/tmdb"
	"github.com/jatassi/slipstream/internal/providers/tvdb"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/relaying"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/serving"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/subtitles"
	"github.com/jatassi/slipstream/internal/subtitling"
	"github.com/jatassi/slipstream/internal/torrent/engine"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/trash"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/works"
)

// Config is a Node's whole configuration. Every package's Settings sits at
// the top level, its Endpoints under endpoints and its Timings under
// timings. Adding a section is a field here and its line in Defaults.
type Config struct {
	Seed string `yaml:"seed"`
	// Name is sent once, at Pair. The Controller's row owns it after.
	Name       string              `yaml:"name"`
	Torrent    engine.Settings     `yaml:"torrent"`
	HTTP       api.Settings        `yaml:"http"`
	Link       link.Settings       `yaml:"link"`
	Join       pairing.Settings    `yaml:"join"`
	Log        logs.Settings       `yaml:"log"`
	Storage    storing.Settings    `yaml:"storage"`
	Backups    backups.Settings    `yaml:"backups"`
	Converting converting.Settings `yaml:"converting"`
	Network    netmodel.Settings   `yaml:"network"`
	Updates    updates.Local       `yaml:"updates"`
	Relaying   relaying.Section    `yaml:"relaying"`
	Endpoints  EndpointsBlock      `yaml:"endpoints"`
	Timings    TimingsBlock        `yaml:"timings"`
}

type EndpointsBlock struct {
	TMDB         tmdb.Endpoints         `yaml:"tmdb"`
	TVDB         tvdb.Endpoints         `yaml:"tvdb"`
	OMDb         omdb.Endpoints         `yaml:"omdb"`
	SubDL        subdl.Endpoints        `yaml:"subdl"`
	SubSource    subsource.Endpoints    `yaml:"subsource"`
	Gestdown     gestdown.Endpoints     `yaml:"gestdown"`
	PlexTV       plextv.Endpoints       `yaml:"plex_tv"`
	Torrent      engine.Endpoints       `yaml:"torrent"`
	Network      netfacts.Endpoints     `yaml:"network"`
	Indexers     indexers.Endpoints     `yaml:"indexers"`
	Notify       providers.Endpoints    `yaml:"notify"`
	Notifying    notifying.Endpoints    `yaml:"notifying"`
	Searching    searching.Endpoints    `yaml:"searching"`
	Updates      updates.Endpoints      `yaml:"updates"`
	Certificates certificates.Endpoints `yaml:"certificates"`
	Trash        trash.Endpoints        `yaml:"trash"`
	ContentTypes ContentTypeEndpoints   `yaml:"content_types"`
}

type ContentTypeEndpoints struct { //nolint:recvcheck // the walker and yaml hold the value; only Set changes it
	sections []config.Section
	set      map[string]map[string]string
}

func contentTypeEndpoints(types contenttype.Set) ContentTypeEndpoints {
	var c ContentTypeEndpoints
	for _, t := range types.All() {
		if e := t.Endpoints(); e != nil {
			c.sections = append(c.sections, config.Section{Name: string(t.ID()), Tree: e})
		}
	}
	return c
}

func (c ContentTypeEndpoints) ConfigSections() []config.Section { return c.sections }

func (c ContentTypeEndpoints) section(id works.TypeID) any {
	for _, s := range c.sections {
		if s.Name == string(id) {
			return s.Tree
		}
	}
	return nil
}

// Set points endpoints.content_types.<id>.<key> at url, on a block that
// holds no section for id.
func (c *ContentTypeEndpoints) Set(id, key, url string) {
	for _, s := range c.sections {
		if s.Name == id {
			panic("node: endpoints.content_types." + id + " has its typed section; set its field")
		}
	}
	if c.set == nil {
		c.set = map[string]map[string]string{}
	}
	if c.set[id] == nil {
		c.set[id] = map[string]string{}
	}
	c.set[id][key] = url
}

func (c ContentTypeEndpoints) Paths() []string {
	var out []string
	for id, keys := range c.set {
		for key := range keys {
			out = append(out, "endpoints.content_types."+id+"."+key)
		}
	}
	slices.Sort(out)
	return out
}

func (c ContentTypeEndpoints) MarshalYAML() (any, error) {
	out := map[string]any{}
	for _, s := range c.sections {
		out[s.Name] = s.Tree
	}
	for id, keys := range c.set {
		out[id] = keys
	}
	return out, nil
}

type TimingsBlock struct {
	Node          Timings                `yaml:"node"`
	Storage       storage.Timings        `yaml:"storage"`
	Backups       backups.Timings        `yaml:"backups"`
	HTTP          api.Timings            `yaml:"http"`
	Live          live.Timings           `yaml:"live"`
	Link          link.Timings           `yaml:"link"`
	Pairing       pairing.Timings        `yaml:"pairing"`
	Handover      handover.Timings       `yaml:"handover"`
	Role          role.Timings           `yaml:"role"`
	Nodes         nodes.Timings          `yaml:"nodes"`
	Works         works.Timings          `yaml:"works"`
	Indexers      indexers.Timings       `yaml:"indexers"`
	Searching     searching.Timings      `yaml:"searching"`
	Transfers     transfers.Timings      `yaml:"transfers"`
	Grabs         grabs.Timings          `yaml:"grabs"`
	Files         files.Timings          `yaml:"files"`
	Moves         moves.Timings          `yaml:"moves"`
	Converting    converting.Timings     `yaml:"converting"`
	Conversions   conversions.Timings    `yaml:"conversions"`
	Formats       formats.Timings        `yaml:"formats"`
	Downloading   downloading.Timings    `yaml:"downloading"`
	Media         media.Timings          `yaml:"media"`
	Mail          mail.Timings           `yaml:"mail"`
	Serving       serving.Timings        `yaml:"serving"`
	Storing       storing.Timings        `yaml:"storing"`
	Sidecars      storing.SidecarTimings `yaml:"sidecars"`
	Subtitling    subtitling.Timings     `yaml:"subtitling"`
	Subtitles     subtitles.Timings      `yaml:"subtitles"`
	Metadata      metadata.Timings       `yaml:"metadata"`
	TMDB          tmdb.Timings           `yaml:"tmdb"`
	TVDB          tvdb.Timings           `yaml:"tvdb"`
	OMDb          omdb.Timings           `yaml:"omdb"`
	SubDL         subdl.Timings          `yaml:"subdl"`
	SubSource     subsource.Timings      `yaml:"subsource"`
	Gestdown      gestdown.Timings       `yaml:"gestdown"`
	Health        health.Timings         `yaml:"health"`
	MediaServers  mslink.Timings         `yaml:"media_servers"`
	Notifications notifications.Timings  `yaml:"notifications"`
	Housekeeping  housekeeping.Timings   `yaml:"housekeeping"`
	Netfacts      netfacts.Timings       `yaml:"netfacts"`
	Reachability  reachability.Timings   `yaml:"reachability"`
	Relaying      relaying.Timings       `yaml:"relaying"`
	Requests      requests.Timings       `yaml:"requests"`
	Updates       updates.Timings        `yaml:"updates"`
	Trash         trash.Timings          `yaml:"trash"`
}

type Timings struct {
	StopDeadline time.Duration `yaml:"stop_deadline"`
	// RestartLockWait is how long a restarted process waits for the one it
	// follows to release the data dir lock.
	RestartLockWait time.Duration `yaml:"restart_lock_wait"`
}

func DefaultTimings() Timings {
	return Timings{StopDeadline: 30 * time.Second, RestartLockWait: 30 * time.Second}
}

// Defaults is every key's default for an install of kind, with a fresh
// section for each of types' endpoints. The link and role sections have
// theirs here, since only the composition root binds link.listen.
func Defaults(types contenttype.Set, kind install.Kind) Config {
	name, _ := os.Hostname()
	http := api.DefaultSettings()
	http.PortsToTry = kind.PortsToTry()
	return Config{
		Name:       name,
		Torrent:    engine.DefaultSettings(),
		HTTP:       http,
		Log:        logs.DefaultSettings(),
		Storage:    storing.DefaultSettings(),
		Backups:    backups.DefaultSettings(),
		Converting: converting.DefaultSettings(),
		Relaying:   relaying.DefaultSection(),
		Endpoints: EndpointsBlock{
			TMDB:         tmdb.DefaultEndpoints(),
			TVDB:         tvdb.DefaultEndpoints(),
			OMDb:         omdb.DefaultEndpoints(),
			SubDL:        subdl.DefaultEndpoints(),
			SubSource:    subsource.DefaultEndpoints(),
			Gestdown:     gestdown.DefaultEndpoints(),
			PlexTV:       plextv.DefaultEndpoints(),
			Torrent:      engine.DefaultEndpoints(),
			Network:      netfacts.DefaultEndpoints(),
			Indexers:     indexers.DefaultEndpoints(),
			Notify:       providers.DefaultEndpoints(),
			Updates:      updates.DefaultEndpoints(),
			Certificates: certificates.DefaultEndpoints(),
			Trash:        trash.DefaultEndpoints(),
			ContentTypes: contentTypeEndpoints(types),
		},
		Link: link.Settings{
			Listen:       netip.AddrPortFrom(netip.IPv6Unspecified(), 8485),
			StreamWindow: 16 << 20,
		},
		Timings: TimingsBlock{
			Node:    DefaultTimings(),
			Storage: storage.DefaultTimings(),
			Backups: backups.DefaultTimings(),
			HTTP:    api.DefaultTimings(),
			Live:    live.DefaultTimings(),
			Link: link.Timings{
				Handshake:     10 * time.Second,
				Keepalive:     25 * time.Second,
				WriteTimeout:  10 * time.Second,
				RedialMin:     time.Second,
				RedialMax:     time.Minute,
				FallbackDelay: 300 * time.Millisecond,
				LogPoll:       20 * time.Second,
				LogArchiveTTL: 10 * time.Minute,
				JoinDial:      20 * time.Second,
				AwaitDial:     10 * time.Minute,
			},
			Pairing:       pairing.DefaultTimings(),
			Handover:      handover.DefaultTimings(),
			Role:          role.Timings{RestartMin: time.Second, RestartMax: time.Minute, Beat: 15 * time.Second, Stall: 45 * time.Second, Probe: 10 * time.Minute, Release: 30 * time.Second},
			Nodes:         nodes.DefaultTimings(),
			Works:         works.DefaultTimings(),
			Indexers:      indexers.DefaultTimings(),
			Searching:     searching.DefaultTimings(),
			Transfers:     transfers.DefaultTimings(),
			Grabs:         grabs.DefaultTimings(),
			Files:         files.DefaultTimings(),
			Moves:         moves.DefaultTimings(),
			Converting:    converting.DefaultTimings(),
			Conversions:   conversions.DefaultTimings(),
			Formats:       formats.DefaultTimings(),
			Downloading:   downloading.DefaultTimings(),
			Media:         media.DefaultTimings(),
			Mail:          mail.DefaultTimings(),
			Serving:       serving.DefaultTimings(),
			Storing:       storing.DefaultTimings(),
			Sidecars:      storing.DefaultSidecarTimings(),
			Subtitling:    subtitling.DefaultTimings(),
			Subtitles:     subtitles.DefaultTimings(),
			Metadata:      metadata.DefaultTimings(),
			TMDB:          tmdb.DefaultTimings(),
			TVDB:          tvdb.DefaultTimings(),
			OMDb:          omdb.DefaultTimings(),
			SubDL:         subdl.DefaultTimings(),
			SubSource:     subsource.DefaultTimings(),
			Gestdown:      gestdown.DefaultTimings(),
			Health:        health.DefaultTimings(),
			MediaServers:  mslink.DefaultTimings(),
			Notifications: notifications.DefaultTimings(),
			Housekeeping:  housekeeping.DefaultTimings(),
			Netfacts:      netfacts.DefaultTimings(),
			Reachability:  reachability.DefaultTimings(),
			Relaying:      relaying.DefaultTimings(),
			Requests:      requests.DefaultTimings(),
			Updates:       updates.DefaultTimings(),
			Trash:         trash.DefaultTimings(),
		},
	}
}

type Key = config.Key

// LoadConfig resolves the configuration of the Node on dir. An empty seed
// becomes 16 random bytes in hex, reported with source random.
func LoadConfig(dir DataDir, environ []string, types contenttype.Set, kind install.Kind) (Config, []Key, error) {
	return loadConfig(os.DirFS(dir.Path()), environ, types, kind)
}

// loadConfig is LoadConfig with config.yaml and .env read from fsys.
func loadConfig(fsys fs.FS, environ []string, types contenttype.Set, kind install.Kind) (Config, []Key, error) {
	cfg := Defaults(types, kind)
	keys, err := config.LoadFS(&cfg, fsys, environ)
	if err != nil {
		return Config{}, nil, &ConfigError{Err: err}
	}
	if cfg.Seed == "" {
		b := make([]byte, 16)
		_, _ = rand.Read(b)
		cfg.Seed = hex.EncodeToString(b)
		for i := range keys {
			if keys[i].Key == "seed" {
				keys[i].Value, keys[i].Source = cfg.Seed, config.SourceRandom
			}
		}
	}
	return cfg, keys, nil
}

// CheckConfig holds the rules no leaf type carries: the Node settings
// table's ranges, a web or torrent port the Node binds for something
// else, a Run call's hold shorter than a job's deadline, since the
// Controller learns when a job started only from a poll's answer, and a
// job cap longer than the longest search wait, so a search past its wait
// is late, never failing, and the Holdings bounds.
func (c *Config) CheckConfig(fail func(key string, err error)) {
	if err := c.Timings.Moves.Check(); err != nil {
		fail("timings.moves", err)
	}
	if len(c.Link.Advertise) > 0 {
		if _, err := link.ParseAddresses(c.Link.Advertise); err != nil {
			fail("link.advertise", err)
		}
	}
	for _, r := range nodeSettings {
		if err := r.check(c); err != nil {
			fail(r.key(), err)
		}
	}
	c.portsUsed(fail)
	if hold, job := c.Timings.Searching.Hold, c.Timings.Indexers.Job; hold >= job {
		fail("timings.searching.hold", fmt.Errorf("%s isn't shorter than timings.indexers.job, %s, so a job's first poll can outlast its deadline", hold, job))
	}
	if limit := c.Timings.Searching.JobCap; limit <= indexers.SearchWait.Max {
		fail("timings.searching.job_cap", fmt.Errorf("%s isn't longer than the longest search wait, %s, so the Node can end a slow search before it reads as late", limit, indexers.SearchWait.Max))
	}
	c.Timings.Backups.Check(fail)
	c.Timings.Updates.Check(fail)
	if n := c.Timings.Downloading.HoldingsPage; n < 100 || n > 10_000 {
		fail("timings.downloading.holdings_page", fmt.Errorf("%d isn't between 100 and 10,000", n))
	}
	if n := c.Timings.Downloading.HoldingsMax; n < 1000 || n > 1_000_000 {
		fail("timings.downloading.holdings_max", fmt.Errorf("%d isn't between 1,000 and 1,000,000", n))
	}
}

// PortUsedError is http.listen's port configured for another of the
// Node's listeners, which then can never bind it.
type PortUsedError struct {
	Port uint16
	// Other is what uses the port: "the web server", "the Node link" or
	// "the torrent client".
	Other string
}

func (e *PortUsedError) Error() string {
	return fmt.Sprintf("%s already uses port %d", e.Other, e.Port)
}

// Sentence is the error as the port's field shows it.
func (e *PortUsedError) Sentence() string {
	return strings.ToUpper(e.Other[:1]) + e.Error()[1:] + "."
}

// portsUsed fails each settings row whose port another of the Node's
// listeners is configured for. Port 0 binds any free port.
func (c *Config) portsUsed(fail func(key string, err error)) {
	listeners := []struct {
		key, name string
		port      uint16
	}{
		{"http.listen", "the web server", c.HTTP.Listen.Port()},
		{"link.listen", "the Node link", c.Link.Listen.Port()},
		{"torrent.listen", "the torrent client", c.Torrent.Listen.Port()},
	}
	for _, l := range listeners {
		if _, row := settingRowOf(l.key); !row || l.port == 0 {
			continue
		}
		for _, other := range listeners {
			if other.key != l.key && other.port == l.port {
				fail(l.key, &PortUsedError{Port: l.port, Other: other.name})
				break
			}
		}
	}
}

// overrides are the keys a layer set to something other than the default.
func overrides(keys []Key) []Key {
	var out []Key
	for _, k := range keys {
		if k.Value != k.Default && k.Source != config.SourceRandom {
			out = append(out, k)
		}
	}
	return out
}
