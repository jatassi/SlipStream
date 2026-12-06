package scenario

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/ports/all"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/targets"
)

// Library is what the world creates on the Controller once it is set up,
// through the API as an Admin would.
type Library struct {
	// StorageLevels are the Health levels the world sets before it makes
	// the roots. A process world's Nodes report the host's own disk, so a
	// Scenario whose Storage verdict must not depend on the host sets them.
	StorageLevels *LibraryLevels `yaml:"storage_levels,omitempty"`
	Roots         []LibraryRoot  `yaml:"roots,omitempty"`
	// Formats are the Custom Formats the world makes before the Targets
	// that score them.
	Formats  []LibraryFormat  `yaml:"formats,omitempty"`
	Targets  []LibraryTarget  `yaml:"targets,omitempty"`
	Profiles []LibraryProfile `yaml:"profiles,omitempty"`
	// Trash are TRaSH Guides quality profiles the world adds as Targets
	// after the Profiles, with TRaSH Guides' picks and in no Profile.
	Trash    []LibraryTrash   `yaml:"trash,omitempty"`
	Indexers []LibraryIndexer `yaml:"indexers,omitempty"`
	// Seeding is the seeding settings and the Seeding goals task's cadence
	// the world sets, so a Scenario's windows and Health move in minutes.
	Seeding *LibrarySeeding `yaml:"seeding,omitempty"`
	// AutomaticSearch turns Backlog search or RSS sync off, so a world
	// that counts search runs sees only the ones it starts. Unset keeps
	// both on, the product's default.
	AutomaticSearch *LibraryAutomaticSearch `yaml:"automatic_search,omitempty"`
	// Importing is the Importing settings the world sets, both 0 when
	// unset: the fakes' payloads are a few MiB that run seconds, which the
	// defaults, 50 MB and a quarter of the runtime, would leave out.
	Importing LibraryImporting `yaml:"importing,omitempty"`
	// Works are added last, after the Indexers.
	Works *LibraryWorks `yaml:"works,omitempty"`
	// Folders are written before any root is made.
	Folders []LibraryFolder `yaml:"folders,omitempty"`
	// Subtitles is the Subtitles setup the world does as an Admin would.
	Subtitles *LibrarySubtitles `yaml:"subtitles,omitempty"`
}

// LibraryAutomaticSearch is the Automatic search switches the world sets.
// Unset is on.
type LibraryAutomaticSearch struct {
	BacklogSearch *bool `yaml:"backlog_search,omitempty"`
	RSSSync       *bool `yaml:"rss_sync,omitempty"`
}

// LibraryWorks adds a Work for every record of its Content Type the fakes
// serve, listed and generated, through POST /api/v1/works as an Admin
// would, monitored as Preset says, or as the type's add default when it
// is empty.
type LibraryWorks struct {
	ContentType string `jsonschema:"required,enum=movie,enum=series" yaml:"content_type"`
	Preset      string `jsonschema:"enum=all,enum=future,enum=missing,enum=existing,enum=first,enum=latest,enum=none" yaml:"preset,omitempty"`
}

// LibraryRoot is a root of a Content Type, the folder named Folder under
// the run's media dir, on the Node named Node, the controller Node when
// empty. A type's first root is its default.
type LibraryRoot struct {
	ContentType string `jsonschema:"required,pattern=^[a-z][a-z0-9]{1\\,15}$"  yaml:"content_type"`
	Folder      string `jsonschema:"required,pattern=^[a-z0-9][a-z0-9._-]*$" yaml:"folder"`
	Node        string `jsonschema:"pattern=^[a-z][a-z0-9-]{0\\,15}$"          yaml:"node,omitempty"`
	// Volume makes the folder a volume of its own with these figures. Only
	// the simulation tier plays it.
	Volume *LibraryVolume `yaml:"volume,omitempty"`
}

type LibraryVolume struct {
	TotalGiB float64 `jsonschema:"required,exclusiveMinimum=0" yaml:"total_gib"`
	FreeGiB  float64 `jsonschema:"required,minimum=0"          yaml:"free_gib"`
}

// LibraryLevels are the Storage levels in bytes: 0B never fires, and a
// level above any disk, such as 1024TiB, always does.
type LibraryLevels struct {
	WarnBelow  Bytes `jsonschema:"required" yaml:"warn_below"`
	ErrorBelow Bytes `jsonschema:"required" yaml:"error_below"`
}

// LibraryTarget is a Target as an Admin creates it: tiers of quality keys,
// best first, the quality whose tier is the cutoff, filters by attribute
// and sizes in MiB per minute for some accepted qualities. One named after
// the starter replaces the starter's rules.
type LibraryTarget struct {
	Name    string          `jsonschema:"required"            yaml:"name"`
	Tiers   [][]QualityKey  `jsonschema:"required,minItems=1" yaml:"tiers"`
	Cutoff  QualityKey      `jsonschema:"required"            yaml:"cutoff"`
	Filters []LibraryFilter `yaml:"filters,omitempty"`
	Sizes   []LibrarySize   `yaml:"sizes,omitempty"`
	Scores  *LibraryScores  `yaml:"scores,omitempty"`
	// Hold is how long an automatic grab waits for a better Release, 0 to
	// 7 days in whole minutes.
	Hold       time.Duration      `yaml:"hold,omitempty"`
	Conversion *LibraryConversion `yaml:"conversion,omitempty"`
	Steps      *LibrarySteps      `yaml:"steps,omitempty"`
}

// LibrarySteps are a Target's After download choices as the Target editor
// turns them on, with these fields changed.
type LibrarySteps struct {
	Container      encode.StepsContainer `jsonschema:"enum=keep,enum=mkv,enum=mp4" yaml:"container,omitempty"`
	DropLanguages  bool                  `yaml:"drop_languages,omitempty"`
	DropCommentary bool                  `yaml:"drop_commentary,omitempty"`
	AddStereo      bool                  `yaml:"add_stereo,omitempty"`
	AddAC3         bool                  `yaml:"add_ac3,omitempty"`
	DV7To81        bool                  `yaml:"dv7_to_81,omitempty"`
}

// LibraryConversion is a Target's Conversion settings as the Target editor
// turns them on, with these fields changed.
type LibraryConversion struct {
	Codec     encode.Codec     `jsonschema:"required,enum=h264,enum=hevc,enum=av1"                        yaml:"codec"`
	Height    encode.Height    `jsonschema:"required,enum=2160,enum=1080,enum=720,enum=480"               yaml:"height"`
	Kbps      int              `jsonschema:"required,minimum=100,maximum=200000"                          yaml:"kbps"`
	Audio     encode.Audio     `jsonschema:"required,enum=copy,enum=stereo_aac,enum=ac3_51_and_stereo_aac" yaml:"audio"`
	Container encode.Container `jsonschema:"required,enum=mkv,enum=mp4"                                   yaml:"container"`
}

// LibraryScores are a Target's scores: the lowest score a Release may
// have, and what each library format by name adds to it.
type LibraryScores struct {
	Minimum int            `yaml:"minimum,omitempty"`
	Formats map[string]int `yaml:"formats,omitempty"`
}

// LibraryFormat is a Custom Format that matches a Release whose release
// group matches the pattern Group.
type LibraryFormat struct {
	Name  string `jsonschema:"required,minLength=1" yaml:"name"`
	Group string `jsonschema:"required,minLength=1" yaml:"group"`
}

// QualityKey is a release.Quality's key, such as webdl-1080p.
type QualityKey string

type LibraryFilter struct {
	Attribute string   `jsonschema:"required,enum=hdr,enum=video_codec,enum=audio_codec,enum=channels,enum=language" yaml:"attribute"`
	Mode      string   `jsonschema:"required,enum=only,enum=not"                                                       yaml:"mode"`
	Values    []string `jsonschema:"required,minItems=1,uniqueItems=true"                                            yaml:"values"`
}

type LibrarySize struct {
	Quality QualityKey `jsonschema:"required"  yaml:"quality"`
	Min     float64    `jsonschema:"minimum=0" yaml:"min,omitempty"`
	Max     *float64   `jsonschema:"minimum=0" yaml:"max,omitempty"`
}

// Spec is t as targets.NewTarget reads it, so a Scenario can't declare a
// Target the API refuses.
func (t LibraryTarget) Spec() (targets.Spec, error) {
	var errs []error
	quality := func(k QualityKey) release.Quality {
		q, err := release.ParseQuality(string(k))
		errs = append(errs, err)
		return q
	}
	s := targets.Spec{Scores: targets.Scores{Increment: 1}, Name: t.Name, Cutoff: quality(t.Cutoff), Sizes: map[release.Quality]targets.Size{}}
	if t.Scores != nil {
		s.Scores.Minimum = t.Scores.Minimum
	}
	for _, tier := range t.Tiers {
		var qs []release.Quality
		for _, k := range tier {
			qs = append(qs, quality(k))
		}
		s.Tiers = append(s.Tiers, qs)
	}
	for _, f := range t.Filters {
		m, err := targets.ParseMode(f.Mode)
		if err == nil && m == targets.Any {
			err = fmt.Errorf("filter %s is any; leave it out", f.Attribute)
		}
		if err == nil {
			err = s.Filters.Set(targets.Attribute(f.Attribute), m, f.Values)
		}
		errs = append(errs, err)
	}
	for _, z := range t.Sizes {
		q := quality(z.Quality)
		if _, ok := s.Sizes[q]; ok {
			errs = append(errs, fmt.Errorf("a size for %s twice", z.Quality))
		}
		s.Sizes[q] = targets.Size{Min: z.Min, Max: z.Max}
	}
	if err := errors.Join(errs...); err != nil {
		return targets.Spec{}, err
	}
	if c := t.Conversion; c != nil {
		settings := encode.Defaults()
		settings.Codec, settings.MaxHeight, settings.Kbps, settings.Audio, settings.Container = c.Codec, c.Height, c.Kbps, c.Audio, c.Container
		s.Conversion = &targets.Conversion{Settings: settings}
	}
	if c := t.Steps; c != nil {
		steps := encode.DefaultSteps()
		steps.DropLanguages, steps.DropCommentary, steps.AddStereo, steps.AddAC3, steps.DV7To81 = c.DropLanguages, c.DropCommentary, c.AddStereo, c.AddAC3, c.DV7To81
		if c.Container != "" {
			steps.Container = c.Container
		}
		s.Steps = &steps
	}
	return s, nil
}

// LibraryProfile is a Profile of Targets in Profile order, each a
// library target or the starter, made its Content Type's default when
// Default is set. Cuts are the built-in cuts it lists by key, in order;
// none takes any cut.
type LibraryProfile struct {
	Name        string         `jsonschema:"required"                                 yaml:"name"`
	ContentType string         `jsonschema:"required,pattern=^[a-z][a-z0-9]{1\\,15}$" yaml:"content_type"`
	Targets     []LibraryEntry `jsonschema:"required,uniqueItems=true"                yaml:"targets"`
	Default     bool           `yaml:"default,omitempty"`
	Cuts        []string       `jsonschema:"uniqueItems=true" yaml:"cuts,omitempty"`
	// Languages are its Wanted Languages as ISO 639-1 codes, a forced one
	// as en-forced, each wanted whatever the audio.
	Languages []string `jsonschema:"uniqueItems=true" yaml:"languages,omitempty"`
	// ScanDefault makes it its Content Type's default only while the
	// roots' first scans add the Works of library.folders, which keep it.
	// The earlier default is the default again after.
	ScanDefault bool `yaml:"scan_default,omitempty"`
}

// makesDefault is whether the world makes p its Content Type's default.
func (p LibraryProfile) makesDefault() bool { return p.Default || p.ScanDefault }

// LibraryTrash is a TRaSH Guides quality profile of App, by trash_id,
// added as a Target the way the TRaSH Guides section adds it.
type LibraryTrash struct {
	App            string `jsonschema:"required,enum=radarr,enum=sonarr" yaml:"app"`
	QualityProfile string `jsonschema:"required,pattern=^[0-9a-f]{32}$" yaml:"quality_profile"`
}

// LibraryEntry is one of a Profile's Targets, written as its name alone
// when it is downloaded. With From it is made from the file of From, a
// Target above it, and with Grace too it is downloaded, or made from
// From's file once Grace has passed with no download.
type LibraryEntry struct {
	Target string        `yaml:"target"`
	From   string        `yaml:"from,omitempty"`
	Grace  time.Duration `yaml:"grace,omitempty"`
}

func (e *LibraryEntry) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		e.Target = n.Value
		return nil
	}
	type entry LibraryEntry
	if err := n.Decode((*entry)(e)); err != nil {
		return fmt.Errorf("line %d: a profile target: %w", n.Line, err)
	}
	return nil
}

// Sourcing is how the Profiles API names e's sourcing.
func (e LibraryEntry) Sourcing() string {
	switch {
	case e.From == "":
		return "download"
	case e.Grace == 0:
		return "derive"
	default:
		return "download_then_derive"
	}
}

// LibraryIndexer is one Indexer an Admin adds, on a site of fixture-site.
// Its address, keys and credentials derive from the seed.
type LibraryIndexer struct {
	Name string `jsonschema:"required"                              yaml:"name"`
	Kind string `jsonschema:"required,enum=catalog,enum=torznab,enum=rss,enum=native" yaml:"kind"`
	// Site is the fixture-site site's label: a Torznab feed's such as
	// torznab or heron, brook for an RSS feed, a catalog site such as
	// larkspur, or a ported site's port id.
	Site string `jsonschema:"required" yaml:"site"`
	// Definition is a catalog Indexer's definition id, the site's label
	// when empty.
	Definition string `yaml:"definition,omitempty"`
	// Port is a native Indexer's port id.
	Port string `yaml:"port,omitempty"`
	// Home is the Node it searches from. Every Indexer names one when
	// several Nodes hold Searching.
	Home string `yaml:"home,omitempty"`
	// Settings are a catalog or native Indexer's plain settings by name,
	// beside the credentials the seed gives, or a port's fixture on a site
	// no family fake serves.
	Settings map[string]string `yaml:"settings,omitempty"`
	// Tracker and Media are an RSS feed's.
	Tracker       string   `yaml:"tracker,omitempty"`
	Media         []string `yaml:"media,omitempty"`
	AllowFailover bool     `yaml:"allow_failover,omitempty"`
	// AutomaticSearch false leaves the Indexer to Manual search. Unset is
	// on.
	AutomaticSearch *bool `yaml:"automatic_search,omitempty"`
	// Priority is from 1, first, to 50. Zero keeps the API's default.
	Priority int `jsonschema:"minimum=0,maximum=50" yaml:"priority,omitempty"`
	// SearchesAtOnce is from 1 to 10. Zero keeps the API's default.
	SearchesAtOnce int `jsonschema:"minimum=0,maximum=10" yaml:"searches_at_once,omitempty"`
	// Limit is its search limit. Unset is no limit.
	Limit *LibraryLimit `yaml:"limit,omitempty"`
	// Uploads, NoPaging and AlwaysLate are how a Torznab site lists its
	// newest uploads, the listing RSS sync reads, until a Feed cue plays:
	// that many made-up uploads above the world's releases, posted a second
	// apart from the world's start, the newest page at every offset, and
	// every listing held past the longest search wait.
	Uploads    int  `jsonschema:"minimum=0" yaml:"uploads,omitempty"`
	NoPaging   bool `yaml:"no_paging,omitempty"`
	AlwaysLate bool `yaml:"always_late,omitempty"`
}

// LibraryLimit is an Indexer's search limit: Count searches in a sliding
// hour or day.
type LibraryLimit struct {
	Count int    `jsonschema:"required,minimum=1,maximum=100000" yaml:"count"`
	Per   string `jsonschema:"required,enum=hour,enum=day"      yaml:"per"`
}

// FixtureSites are the labels of fixture-site's sites by the kind of
// Indexer each serves.
var FixtureSites = map[string][]string{
	"torznab": {"torznab", "prowlarr", "heron", "tamarack"},
	"rss":     {"brook"},
	"catalog": {"larkspur", "quarry", "cinder", "marsh", "ferry"},
	"native":  portIDs(),
}

// portIDs are the ids of every port the release carries, each a ported
// site fixture-site serves at its own host.
func portIDs() []string {
	var out []string
	for _, e := range all.Registry().Entries() {
		out = append(out, string(e.ID))
	}
	return out
}

func isFixtureSite(label string) bool {
	for _, labels := range FixtureSites {
		if slices.Contains(labels, label) {
			return true
		}
	}
	return false
}

// LibrarySeeding is the seeding settings the world sets. Each zero keeps
// its default.
type LibrarySeeding struct {
	// Margin is added to every rule's seeding time.
	Margin time.Duration `yaml:"margin,omitempty"`
	// WarnAfter is how long a torrent that owes may go without seeding
	// before Health warns.
	WarnAfter time.Duration `yaml:"warn_after,omitempty"`
	// Cadence is how often the Seeding goals task runs.
	Cadence time.Duration `yaml:"cadence,omitempty"`
}

func (s LibrarySeeding) check(add func(format string, args ...any)) {
	if s.Margin < 0 {
		add("library seeding margin %s is negative", s.Margin)
	}
	for name, d := range map[string]time.Duration{"warn_after": s.WarnAfter, "cadence": s.Cadence} {
		if d != 0 && (d < time.Minute || d%time.Second != 0) {
			add("library seeding %s %s is under a minute or not whole seconds", name, d)
		}
	}
}

// LibraryImporting is the Importing settings the world sets.
type LibraryImporting struct {
	SmallestVideoFile Bytes `yaml:"smallest_video_file,omitempty"`
	// SampleShorterThan is the share of its Items' runtime, in percent,
	// under which a downloaded video is a sample. 0 turns the rule off.
	SampleShorterThan int `jsonschema:"minimum=0,maximum=90" yaml:"sample_shorter_than,omitempty"`
}

func (i LibraryImporting) check(add func(format string, args ...any)) {
	if i.SmallestVideoFile%(1<<20) != 0 {
		add("library importing smallest_video_file is %d bytes; it is whole MiB, as the setting takes", i.SmallestVideoFile)
	}
	if i.SampleShorterThan < 0 || i.SampleShorterThan > 90 {
		add("library importing sample_shorter_than is %d%%; it is 0 to 90", i.SampleShorterThan)
	}
}

var folderName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

func (l Library) check(add func(format string, args ...any)) {
	l.checkRoots(add)
	l.checkFolders(add)
	l.checkFormats(add)
	l.checkTargets(add)
	l.checkProfiles(add)
	l.checkIndexers(add)
	if l.Seeding != nil {
		l.Seeding.check(add)
	}
	l.Importing.check(add)
}

func (l Library) checkRoots(add func(format string, args ...any)) {
	var folders []string
	for _, r := range l.Roots {
		switch {
		case !folderName.MatchString(r.Folder):
			add("library root folder %q does not match %s", r.Folder, folderName)
		case slices.Contains(folders, r.Folder):
			add("library has two roots in folder %s", r.Folder)
		}
		folders = append(folders, r.Folder)
		if v := r.Volume; v != nil && (v.TotalGiB <= 0 || v.FreeGiB < 0 || v.FreeGiB > v.TotalGiB) {
			add("library root %s's volume has %g GiB free of %g; want free from 0 to a positive total", r.Folder, v.FreeGiB, v.TotalGiB)
		}
	}
}

func (l Library) checkTargets(add func(format string, args ...any)) {
	var names []string
	for _, t := range l.Targets {
		if slices.Contains(names, t.Name) {
			add("library has two targets named %s", t.Name)
		}
		names = append(names, t.Name)
		s, err := t.Spec()
		if err == nil {
			_, err = targets.NewTarget(s)
		}
		if err != nil {
			add("library target %s: %v", t.Name, strings.ReplaceAll(err.Error(), "\n", "; "))
		}
		if t.Hold < 0 || t.Hold > 7*24*time.Hour || t.Hold%time.Minute != 0 {
			add("library target %s holds %s; a Hold is 0 to 7 days in whole minutes", t.Name, t.Hold)
		}
		if t.Scores == nil {
			continue
		}
		for _, name := range slices.Sorted(maps.Keys(t.Scores.Formats)) {
			if !slices.ContainsFunc(l.Formats, func(f LibraryFormat) bool { return f.Name == name }) {
				add("library target %s scores format %s, which library.formats does not list", t.Name, name)
			}
		}
	}
}

func (l Library) checkFormats(add func(format string, args ...any)) {
	for i, f := range l.Formats {
		if slices.ContainsFunc(l.Formats[:i], func(o LibraryFormat) bool { return strings.EqualFold(o.Name, f.Name) }) {
			add("library has two formats named %s", f.Name)
		}
	}
}

func (l Library) checkProfiles(add func(format string, args ...any)) {
	var names, defaults []string
	for _, p := range l.Profiles {
		if slices.Contains(names, p.Name) {
			add("library has two profiles named %s", p.Name)
		}
		names = append(names, p.Name)
		if p.makesDefault() && slices.Contains(defaults, p.ContentType) {
			add("library has two default profiles for content type %s", p.ContentType)
		}
		if p.makesDefault() {
			defaults = append(defaults, p.ContentType)
		}
		for _, c := range p.Cuts {
			if !slices.ContainsFunc(release.BuiltIn(), func(b release.Cut) bool { return string(b.Key) == c }) {
				add("library profile %s lists cut %s, which is no built-in cut's key", p.Name, c)
			}
		}
		for i, e := range p.Targets {
			if e.Target != targets.StarterName && !slices.ContainsFunc(l.Targets, func(lt LibraryTarget) bool { return lt.Name == e.Target }) {
				add("library profile %s names target %s, which library.targets does not list and isn't the starter", p.Name, e.Target)
			}
			l.checkEntry(add, p.Name, e, p.Targets[:i])
		}
	}
}

func (l Library) checkEntry(add func(format string, args ...any), profile string, e LibraryEntry, above []LibraryEntry) {
	if e.From == "" {
		if e.Grace != 0 {
			add("library profile %s gives target %s a grace and nothing to make its file from", profile, e.Target)
		}
		return
	}
	if !slices.ContainsFunc(above, func(a LibraryEntry) bool { return a.Target == e.From && a.From == "" }) {
		add("library profile %s makes target %s from %s, which isn't a downloaded target above it", profile, e.Target, e.From)
	}
	if !slices.ContainsFunc(l.Targets, func(lt LibraryTarget) bool { return lt.Name == e.Target && lt.Conversion != nil }) {
		add("library profile %s makes target %s from a file, and it has no conversion settings", profile, e.Target)
	}
	if e.Grace != 0 && (e.Grace < time.Hour || e.Grace > 90*24*time.Hour || e.Grace%time.Second != 0) {
		add("library profile %s waits %s for target %s; a grace is 1 hour to 90 days in whole seconds", profile, e.Grace, e.Target)
	}
}

func (l Library) checkIndexers(add func(format string, args ...any)) {
	var names []string
	for _, ix := range l.Indexers {
		if slices.Contains(names, ix.Name) {
			add("library has two indexers named %s", ix.Name)
		}
		names = append(names, ix.Name)
		if !slices.Contains(FixtureSites[ix.Kind], ix.Site) {
			add("library indexer %s is a %s Indexer on site %q, which fixture-site doesn't serve as one", ix.Name, ix.Kind, ix.Site)
		}
		if ix.Kind == "rss" && (ix.Tracker == "" || len(ix.Media) == 0) {
			add("library indexer %s is an RSS feed with no tracker or media", ix.Name)
		}
		if ix.Kind != "catalog" && ix.Definition != "" {
			add("library indexer %s takes a definition, which only a catalog Indexer has", ix.Name)
		}
		if ix.Kind != "catalog" && ix.Kind != "native" && ix.Settings != nil {
			add("library indexer %s takes settings, which only a catalog or native Indexer has", ix.Name)
		}
		ix.checkPort(add)
		ix.checkPacing(add)
		ix.checkFeed(add)
	}
}

func (ix LibraryIndexer) checkPacing(add func(format string, args ...any)) {
	if ix.Priority < 0 || ix.Priority > 50 {
		add("library indexer %s has priority %d; it is 1 to 50, or 0 for the default", ix.Name, ix.Priority)
	}
	if ix.SearchesAtOnce < 0 || ix.SearchesAtOnce > 10 {
		add("library indexer %s has searches_at_once %d; it is 1 to 10, or 0 for the default", ix.Name, ix.SearchesAtOnce)
	}
	if limit := ix.Limit; limit != nil && (limit.Count < 1 || limit.Count > 100000 || (limit.Per != "hour" && limit.Per != "day")) {
		add("library indexer %s has a limit of %d per %q; it is 1 to 100000 per hour or day", ix.Name, limit.Count, limit.Per)
	}
}

func (ix LibraryIndexer) checkFeed(add func(format string, args ...any)) {
	if ix.Uploads < 0 {
		add("library indexer %s has %d uploads; it is 0 or more", ix.Name, ix.Uploads)
	}
	if ix.Kind != "torznab" && (ix.Uploads > 0 || ix.NoPaging || ix.AlwaysLate) {
		add("library indexer %s sets how its feed lists uploads, which only a Torznab Indexer's site plays", ix.Name)
	}
}

func (ix LibraryIndexer) checkPort(add func(format string, args ...any)) {
	switch {
	case ix.Kind == "native" && ix.Port == "":
		add("library indexer %s is native and names no port", ix.Name)
	case ix.Kind != "native" && ix.Port != "":
		add("library indexer %s names a port, which only a native Indexer has", ix.Name)
	case ix.Kind == "native" && ix.Port != ix.Site:
		add("library indexer %s is on site %q, and port %s runs only on its own site", ix.Name, ix.Site, ix.Port)
	}
}

func (l Library) contentTypes() []string {
	var out []string
	for _, r := range l.Roots {
		out = append(out, r.ContentType)
	}
	for _, p := range l.Profiles {
		out = append(out, p.ContentType)
	}
	return out
}

// OnesRoot and ManysRoot are the roots RootEveryContentType adds for the
// built-in Content Types whose Works have one Item and many.
var (
	OnesRoot  = LibraryRoot{ContentType: "movie", Folder: "movies"}
	ManysRoot = LibraryRoot{ContentType: "series", Folder: "series"}
)

// RootEveryContentType returns roots with a root on the Controller added
// for each built-in Content Type they lack, so a test outside fakes need
// name none.
func RootEveryContentType(roots []LibraryRoot) []LibraryRoot {
	for _, r := range []LibraryRoot{OnesRoot, ManysRoot} {
		if !slices.ContainsFunc(roots, func(have LibraryRoot) bool { return have.ContentType == r.ContentType }) {
			roots = append(roots, r)
		}
	}
	return roots
}
