// Package scenario is the Fake world's one description of a world: its
// Nodes, its first Admin and the timings every Node runs with. A Scenario is
// a catalog file read strictly, or a value a Go test builds.
package scenario

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/internal/yamltree"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/role"
)

type Scenario struct {
	Name        string `yaml:"-"`
	Description string `yaml:"description"`
	Seed        string `yaml:"seed"`
	Admin       *Admin `yaml:"admin,omitempty"`
	// Members are the Accounts beside the Admin. The world makes each
	// through a Signup link the Admin issues.
	Members []Member `yaml:"members,omitempty"`
	// PlexAccounts are plex.tv accounts fake-plex-tv holds beside the
	// Admin's and the Members', which no Account has signed in with, for a
	// person who joins during the run.
	PlexAccounts []PlexAccount `yaml:"plex_accounts,omitempty"`
	// Mail saves fakes/smtp as the Controller's email setting.
	Mail bool `yaml:"mail,omitempty"`
	// MailSignIn has fakes/smtp refuse mail from a connection that hasn't
	// signed in, and saves a username and password with the email setting.
	MailSignIn bool `yaml:"mail_sign_in,omitempty"`
	// Notify are the notification connections the world adds on the
	// Controller once its library is seeded, one per provider, each on
	// with its recommended events: every provider at notify-sink, email to
	// the Admin through fakes/smtp, and script running capture-script on
	// the Controller.
	Notify []providers.ID `jsonschema:"uniqueItems=true,enum=discord,enum=telegram,enum=slack,enum=pushover,enum=gotify,enum=ntfy,enum=pushbullet,enum=apprise,enum=email,enum=webhook,enum=script" yaml:"notify,omitempty"`
	Nodes  []Node         `jsonschema:"required,minItems=1,maxItems=31" yaml:"nodes"`
	// Timings holds the durations the Scenario shortens. A zero duration is
	// unset, so the Node keeps its production value.
	Timings node.TimingsBlock `yaml:"timings"`
	// Music is the catalog fake-music-meta serves. A Scenario that sets it
	// runs only on a binary that registers the music Content Type.
	Music *Music `yaml:"music,omitempty"`
	// TMDB is the catalog fake-tmdb serves; nil serves an empty one.
	TMDB *TMDB `yaml:"tmdb,omitempty"`
	// TVDB is the catalog fake-tvdb serves; nil serves an empty one.
	TVDB *TVDB `yaml:"tvdb,omitempty"`
	// OMDb is what fake-omdb serves; nil knows no title and has no cap.
	OMDb *OMDb `yaml:"omdb,omitempty"`
	// SubtitleProviders is what the subtitle provider fakes serve; empty
	// lists nothing.
	SubtitleProviders SubtitleProviders `yaml:"subtitle_providers,omitempty"`
	// Releases are the releases the fakes offer, and Tracker how
	// fake-tracker answers their announces.
	Releases []Release `yaml:"releases,omitempty"`
	Tracker  Tracker   `yaml:"tracker,omitempty"`
	// Leecher is a peer from outside that connects in to a Node's listen
	// port once that Node runs a release's torrent, which proves the port.
	Leecher *Leecher `yaml:"leecher,omitempty"`
	// Library is what the world creates on the controller Node after
	// setting it up.
	Library *Library `yaml:"library,omitempty"`
	// Requests are made by their Members, in order, once the library's
	// Works are added.
	Requests        []Request        `yaml:"requests,omitempty"`
	RequestSettings *RequestSettings `yaml:"request_settings,omitempty"`
	// Network is the world outside the Nodes; nil runs no network fake.
	Network *Network `yaml:"network,omitempty"`
	// Players are people on the internet who reach a Node through its
	// relay, each by its name as the outside dialer's SOCKS5 username.
	Players []Player `yaml:"players,omitempty"`
	// Faults are the fault rules the world sets at launch, before any Node
	// starts, as fakeworld fault set would.
	Faults []fault.Rule `yaml:"faults,omitempty"`
	// Updates has every Node run release 9.0.0 from a program folder of
	// its own, with 9.0.1 on fake-releasefeed signed by the harness key;
	// nil runs the binary under test as it is.
	Updates *Updates `yaml:"updates,omitempty"`
	// V1 is a SlipStream v1 install on one Node, for first setup to bring
	// in; nil writes none.
	V1 *V1 `yaml:"v1,omitempty"`
	// Trash is what fake-trash serves as TRaSH Guides' master; nil serves
	// snapshot a.
	Trash *Trash `yaml:"trash,omitempty"`
}

// Trash picks fake-trash's snapshot: a is the pin every release bundles,
// b the pin with arr-sync's scripted edits.
type Trash struct {
	Snapshot string `jsonschema:"required,enum=a,enum=b" yaml:"snapshot"`
}

func (t Trash) check(add func(format string, args ...any)) {
	if t.Snapshot != "a" && t.Snapshot != "b" {
		add("trash snapshot %q is not a or b", t.Snapshot)
	}
}

// Updates is how 9.0.1's manifest misbehaves.
type Updates struct {
	// Cues are the manifest's cues: trial-exits or trial-hangs, each for
	// every Node or, as trial-exits:seedbox, for one.
	Cues []string `jsonschema:"uniqueItems=true,pattern=^trial-(exits|hangs)(:[a-z][a-z0-9-]{0\\,15})?$" yaml:"cues,omitempty"`
}

// Player is a person away from home, such as a phone on a cell network,
// whose connections through the outside dialer come from Address, an IPv4
// or IPv6 documentation address.
type Player struct {
	Name    string `jsonschema:"required,pattern=^[a-z][a-z0-9-]{0\\,15}$" yaml:"name"`
	Address string `jsonschema:"required" yaml:"address"`
}

// Admin is the first Admin a controller Node is set up with.
type Admin struct {
	Email       string `jsonschema:"required"                   yaml:"email"`
	DisplayName string `jsonschema:"required"                   yaml:"display_name"`
	PIN         string `jsonschema:"required,pattern=^[0-9]{4}$" yaml:"pin"`
}

// Member is an Account the world makes after setup, an Admin when Admin
// is set.
type Member struct {
	Email       string `jsonschema:"required"                   yaml:"email"`
	DisplayName string `jsonschema:"required"                   yaml:"display_name"`
	PIN         string `jsonschema:"required,pattern=^[0-9]{4}$" yaml:"pin"`
	Admin       bool   `yaml:"admin,omitempty"`
	// Plex is the Member's plex.tv account, which fake-plex-tv holds.
	Plex *PlexAccount `yaml:"plex,omitempty"`
	// Access is the Member's access to the Scenario's Media Servers, which
	// the world drives to each state once the servers are added.
	Access []MemberAccess `yaml:"access,omitempty"`
	// Requests are the request settings the Member's Signup link grants;
	// nil grants none, so the defaults apply.
	Requests *MemberRequests `yaml:"requests,omitempty"`
	// Disabled turns the Account off once the Requests are seeded.
	Disabled bool `yaml:"disabled,omitempty"`
	// EmailSwitches are the switches the Member's built-in Email has on:
	// nil keeps the ones that start on, and [] turns every one off.
	EmailSwitches *[]string `jsonschema:"uniqueItems=true" yaml:"email_switches,omitempty"`
	// Connections are the Member's own notification connections, which
	// the Member adds on Your Account once the library is seeded.
	Connections []MemberConnection `yaml:"connections,omitempty"`
}

// MemberConnection is a notification connection a Member adds, on with
// the switches that start on.
type MemberConnection struct {
	Provider providers.ID `jsonschema:"required,enum=discord,enum=telegram,enum=slack,enum=pushover,enum=gotify,enum=ntfy,enum=pushbullet,enum=apprise,enum=webhook" yaml:"provider"`
	// Name is the provider's name when empty.
	Name string `yaml:"name,omitempty"`
	// Host is the URL the Member types into the provider's address, as
	// typed, its host an IP address. Empty is the Controller's
	// notify-sink front.
	Host string `yaml:"host,omitempty"`
}

// Label is the connection's name as the Member saves it.
func (c MemberConnection) Label() string {
	if c.Name != "" {
		return c.Name
	}
	p, _ := providers.ByID(c.Provider)
	return p.Label
}

// Address is the field the Member types the provider's address into, false
// for a provider whose address is fixed.
func Address(p providers.Provider) (providers.Field, bool) {
	i := slices.IndexFunc(p.Fields, func(f providers.Field) bool { return f.Kind == providers.URL && !f.Optional })
	if i < 0 {
		return providers.Field{}, false
	}
	return p.Fields[i], true
}

type Node struct {
	Name  string `jsonschema:"required,pattern=^[a-z][a-z0-9-]{0\\,15}$" yaml:"name"`
	Setup Setup  `yaml:"setup"`
	// Roles are the Roles the world assigns a controller or join Node.
	Roles []role.Name `jsonschema:"uniqueItems=true" yaml:"roles,omitempty"`
	// ChallengeSolver has the world set the Node's Challenge solver to its
	// fake-challenge-solver front before it adds the library's Indexers.
	ChallengeSolver bool `yaml:"challenge_solver,omitempty"`
	// DownloadClients are the external clients the world adds to the Node
	// with the library, before its Works.
	DownloadClients []DownloadClient `yaml:"download_clients,omitempty"`
	// MediaServers are the Media Servers the world adds with this Node as
	// the reaching Node, after the library's roots.
	MediaServers []MediaServer `yaml:"media_servers,omitempty"`
	// PathLimit is the Node's storage.path_limit, the longest absolute path
	// it writes in bytes, so a world can give one Node Windows' 259. Zero
	// leaves the OS's.
	PathLimit int64 `jsonschema:"minimum=0" yaml:"path_limit,omitempty"`
	// BackupsFolder is the Node's backups.folder, relative to its data dir,
	// so a run can give the Backups folder a volume of its own. Empty
	// leaves the default.
	BackupsFolder string `jsonschema:"pattern=^[a-z][a-z0-9-]*$" yaml:"backups_folder,omitempty"`
	// Site is the network site the Node sits in, required with a network
	// block.
	Site string `yaml:"site,omitempty"`
	// Addresses are the Node's scripted interface addresses; empty is one
	// LAN address, or its site's address on a site with no router.
	Addresses []NodeAddress `yaml:"addresses,omitempty"`
	// Tunnel has the Node's traffic to the internet leave by a VPN tunnel.
	Tunnel bool `yaml:"tunnel,omitempty"`
	// Firewall is the Node's host firewall; a service and family it
	// doesn't list allows and reads unknown.
	Firewall []FirewallRule `yaml:"firewall,omitempty"`
	// Bind is what SlipStream's web listener accepts: all, or local for
	// this machine only.
	Bind string `jsonschema:"enum=all,enum=local" yaml:"bind,omitempty"`
	// Install is how a Node of an updates Scenario was installed: empty
	// for the platform's own archive, or docker, which runs only on Linux.
	Install string `jsonschema:"enum=docker" yaml:"install,omitempty"`
}

const MaxNodes = 31

var (
	nodeName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,15}$`)
	pin      = regexp.MustCompile(`^\d{4}$`)
)

//go:embed catalog/*.yaml
var catalog embed.FS

// Load reads the catalog Scenario name, strictly, and validates it.
func Load(name string) (Scenario, error) {
	data, err := catalog.ReadFile("catalog/" + name + ".yaml")
	if errors.Is(err, fs.ErrNotExist) {
		return Scenario{}, fmt.Errorf("scenario %s is not in the catalog (%s)", name, strings.Join(Catalog(), ", "))
	}
	if err != nil {
		return Scenario{}, fmt.Errorf("scenario %s: %w", name, err)
	}
	return Parse(name, data)
}

// Catalog is the name of every catalog Scenario.
func Catalog() []string {
	entries, _ := catalog.ReadDir("catalog")
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, strings.TrimSuffix(e.Name(), ".yaml"))
	}
	return out
}

// Parse reads data as the Scenario name, strictly, and validates it, as a
// run dir's scenario.yaml is read back for replay.
func Parse(name string, data []byte) (Scenario, error) {
	s := Scenario{Name: name}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		if te, ok := errors.AsType[*yaml.TypeError](err); ok {
			lines := make([]string, len(te.Errors))
			for i, e := range te.Errors {
				lines[i] = "scenario " + name + ": " + e
			}
			return Scenario{}, errors.New(strings.Join(lines, "\n"))
		}
		return Scenario{}, fmt.Errorf("scenario %s: %w", name, err)
	}
	return s, s.Validate()
}

// Validate checks the rules the types cannot hold.
func (s Scenario) Validate() error {
	if s.Name == "" {
		return errors.New("scenario has no name")
	}
	var problems []string
	add := func(format string, args ...any) {
		problems = append(problems, "scenario "+s.Name+": "+fmt.Sprintf(format, args...))
	}
	if len(s.Nodes) == 0 || len(s.Nodes) > MaxNodes {
		add("has %d nodes; a Scenario has 1 to %d", len(s.Nodes), MaxNodes)
	}
	controllers := s.checkNodes(add)
	switch {
	case s.Admin == nil && len(controllers) > 0:
		add("node %s is controller, so admin is required", controllers[0])
	case s.Admin != nil && len(controllers) == 0:
		add("admin is set, but no node is controller")
	case s.Admin != nil && !pin.MatchString(s.Admin.PIN):
		add("admin pin %q is not four digits", s.Admin.PIN)
	}
	s.checkMembers(add)
	s.checkNotify(add)
	if s.Music != nil {
		s.Music.check(add)
	}
	if s.TMDB != nil {
		s.TMDB.check(add)
	}
	if s.TVDB != nil {
		s.TVDB.check(add)
	}
	if s.OMDb != nil {
		s.OMDb.check(add)
	}
	if s.TMDB != nil && s.TVDB != nil {
		checkSeriesIDs(add, s.TMDB.Series, s.TVDB.Series)
	}
	checkReleases(add, s.Releases, s.TMDB, s.TVDB)
	s.checkSubtitleProviders(add)
	if s.Leecher != nil {
		s.Leecher.check(add, s)
	}
	s.Tracker.check(add)
	if s.Library != nil {
		if len(controllers) == 0 {
			add("library is set, but no node is controller")
		}
		s.Library.check(add)
		s.checkRootNodes(add)
		s.checkHomes(add)
		s.checkWorks(add)
		s.checkLibrarySubtitles(add)
	}
	s.checkRequests(add)
	s.checkV1(add)
	s.checkMediaServers(add)
	s.checkNetwork(add)
	s.checkPlayers(add)
	checkFaults(add, s.Faults)
	s.checkUpdates(add)
	if s.Trash != nil {
		s.Trash.check(add)
	}
	if problems != nil {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

func (s Scenario) checkUpdates(add func(format string, args ...any)) {
	for _, n := range s.Nodes {
		if n.Install != "" && s.Updates == nil {
			add("node %s sets install, but no updates block runs it from a program folder", n.Name)
		}
	}
	if s.Updates == nil {
		return
	}
	for _, cue := range s.Updates.Cues {
		_, name, named := strings.Cut(cue, ":")
		if named && !slices.ContainsFunc(s.Nodes, func(n Node) bool { return n.Name == name }) {
			add("updates cue %s names node %s, which the Scenario doesn't list", cue, name)
		}
	}
}

func (s Scenario) checkMembers(add func(format string, args ...any)) {
	if s.Admin == nil {
		if len(s.Members) > 0 {
			add("members are set, but no admin issues their Signup links")
		}
		if s.Mail {
			add("mail is set, but no admin saves it")
		}
		return
	}
	emails := []string{strings.ToLower(s.Admin.Email)}
	for _, m := range s.Members {
		email := strings.ToLower(m.Email)
		if slices.Contains(emails, email) {
			add("member email %s is used twice", m.Email)
		}
		emails = append(emails, email)
		if !pin.MatchString(m.PIN) {
			add("member %s pin %q is not four digits", m.Email, m.PIN)
		}
		s.checkMemberRequests(add, m)
		checkConnections(add, m)
	}
	s.checkAccess(add)
}

func checkConnections(add func(format string, args ...any), m Member) {
	for i, c := range m.Connections {
		p, ok := providers.ByID(c.Provider)
		if !ok || c.Provider == "email" || c.Provider == "script" {
			add("member %s connection %s is not a provider a Member adds", m.Email, c.Provider)
			continue
		}
		if slices.ContainsFunc(m.Connections[:i], func(o MemberConnection) bool { return o.Label() == c.Label() }) {
			add("member %s has two connections named %s", m.Email, c.Label())
		}
		if c.Host == "" {
			continue
		}
		if _, typed := Address(p); !typed {
			add("member %s connection %s has a host, and %s's address is fixed", m.Email, c.Label(), p.Label)
		}
		if u, err := url.Parse(c.Host); err != nil || (u.Scheme != "http" && u.Scheme != "https") || !ipLiteral(u.Hostname()) {
			add("member %s connection %s host %q is not an http or https URL with an IP address", m.Email, c.Label(), c.Host)
		}
	}
}

func ipLiteral(host string) bool {
	_, err := netip.ParseAddr(host)
	return err == nil
}

func (s Scenario) checkNotify(add func(format string, args ...any)) {
	if len(s.Notify) > 0 && s.Admin == nil {
		add("notify is set, but no admin adds the connections")
	}
	for i, id := range s.Notify {
		switch _, ok := providers.ByID(id); {
		case !ok:
			add("notify %s is not a provider", id)
		case slices.Contains(s.Notify[:i], id):
			add("notify lists %s twice", id)
		case id == providers.ID("email") && !s.Mail:
			add("notify lists email, so mail is required")
		}
	}
}

func (s Scenario) checkPlayers(add func(format string, args ...any)) {
	if len(s.Players) > 0 && s.Network == nil {
		add("players are set, and no network routes their connections")
	}
	for i, p := range s.Players {
		if !nodeName.MatchString(p.Name) {
			add("player name %q does not match %s", p.Name, nodeName)
		}
		if slices.ContainsFunc(s.Players[:i], func(o Player) bool { return o.Name == p.Name }) {
			add("player name %s is used twice", p.Name)
		}
		if a, err := netip.ParseAddr(p.Address); err != nil || !a.IsGlobalUnicast() || a.IsPrivate() {
			add("player %s's address %q is not a public IP address", p.Name, p.Address)
		}
	}
}

// checkFaults checks what a rule needs before any front exists: an id of
// its own and a fault. The world checks the rest when it sets the rules.
func checkFaults(add func(format string, args ...any), rules []fault.Rule) {
	for i, r := range rules {
		switch {
		case r.ID == "":
			add("fault %d has no id", i+1)
		case slices.ContainsFunc(rules[:i], func(o fault.Rule) bool { return o.ID == r.ID }):
			add("fault id %s is used twice", r.ID)
		}
		if r.Fault == nil {
			add("fault %s names no fault", r.ID)
		}
	}
}

// checkNodes checks each Node and the rules across them, and returns the
// controller Nodes.
func (s Scenario) checkNodes(add func(format string, args ...any)) []string {
	seen := map[string]bool{}
	var controllers, relaying []string
	for _, n := range s.Nodes {
		if !nodeName.MatchString(n.Name) {
			add("node name %q does not match %s", n.Name, nodeName)
		}
		if seen[n.Name] {
			add("node name %s is used twice", n.Name)
		}
		seen[n.Name] = true
		switch n.Setup {
		case SetupController:
			controllers = append(controllers, n.Name)
		case SetupJoin:
			if len(controllers) == 0 {
				add("node %s is join, so an earlier node must be controller", n.Name)
			}
		case SetupNone:
		}
		n.checkRoles(add)
		n.checkClients(add)
		if len(n.DownloadClients) > 0 && s.Library == nil {
			add("node %s has download clients, and no library adds them", n.Name)
		}
		if slices.Contains(n.Roles, role.Relaying) {
			relaying = append(relaying, n.Name)
		}
	}
	if len(controllers) > 1 {
		add("nodes %s are all controller; a Scenario has at most one", strings.Join(controllers, ", "))
	}
	if len(relaying) > 1 {
		add("nodes %s all hold relaying; at most one Node does", strings.Join(relaying, ", "))
	}
	return controllers
}

func (n Node) checkRoles(add func(format string, args ...any)) {
	if n.Setup == SetupNone && len(n.Roles) > 0 {
		add("node %s has roles, but only controller and join nodes hold Roles", n.Name)
	}
	if n.ChallengeSolver && !n.searches() {
		add("node %s has a challenge solver, but doesn't hold searching", n.Name)
	}
	for i, r := range n.Roles {
		if _, err := role.ParseName(string(r)); err != nil {
			add("node %s role %s", n.Name, err)
		} else if slices.Contains(n.Roles[:i], r) {
			add("node %s holds role %s twice", n.Name, r)
		}
	}
}

// Hash is the hex SHA-256 of the Scenario's canonical JSON, so a Scenario
// built in code hashes like the same one read from a file. The name is not
// part of it.
func (s Scenario) Hash() string {
	var doc any
	if err := s.document().Decode(&doc); err != nil {
		panic("scenario: " + err.Error())
	}
	data, err := json.Marshal(doc)
	if err != nil {
		panic("scenario: " + err.Error())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// YAML is the Scenario as the strict decoder reads it back.
func (s Scenario) YAML() []byte {
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(s.document()); err != nil {
		panic("scenario: " + err.Error())
	}
	return b.Bytes()
}

// SetTimings is the timings block holding only the keys t sets, or nil when
// it sets none.
func SetTimings(t node.TimingsBlock) *yaml.Node {
	n, err := yamltree.Diff(t, node.TimingsBlock{})
	if err != nil {
		panic("scenario: " + err.Error())
	}
	return n
}

func (s Scenario) document() *yaml.Node {
	type plain Scenario
	var doc yaml.Node
	if err := doc.Encode(plain(s)); err != nil {
		panic("scenario: " + err.Error())
	}
	for i := 0; i < len(doc.Content); i += 2 {
		if doc.Content[i].Value != "timings" {
			continue
		}
		if t := SetTimings(s.Timings); t != nil {
			doc.Content[i+1] = t
		} else {
			doc.Content = slices.Delete(doc.Content, i, i+2)
		}
		break
	}
	return &doc
}

// checkHomes refuses a library with Indexers and no Node that holds
// Searching, and one where several do unless every Indexer names its home.
// A home holds Searching.
func (s Scenario) checkHomes(add func(format string, args ...any)) {
	holders := s.searching()
	if len(s.Library.Indexers) > 0 && len(holders) == 0 {
		add("library has indexers, and no node holds searching")
		return
	}
	for _, ix := range s.Library.Indexers {
		switch {
		case ix.Home != "" && !slices.Contains(holders, ix.Home):
			add("library indexer %s's home %s doesn't hold searching", ix.Name, ix.Home)
		case ix.Home == "" && len(holders) > 1:
			add("library indexer %s names no home, and nodes %s all hold searching", ix.Name, strings.Join(holders, ", "))
		}
	}
}

// Home is the Node Indexer ix searches from.
func (s Scenario) Home(ix LibraryIndexer) string {
	if ix.Home != "" {
		return ix.Home
	}
	return s.searching()[0]
}

// searching names each Node that holds Searching once set up: a join or
// controller Node listing it, and a controller Node that lists no Roles,
// which keeps every Role but Relaying.
func (s Scenario) searching() []string {
	var holders []string
	for _, n := range s.Nodes {
		if n.searches() {
			holders = append(holders, n.Name)
		}
	}
	return holders
}

// searches reports whether n holds Searching once set up: a join or
// controller Node listing it, and a controller Node that lists no Roles.
func (n Node) searches() bool {
	return (n.Setup == SetupController && len(n.Roles) == 0) || (n.Setup != SetupNone && slices.Contains(n.Roles, role.Searching))
}

// Solving is whether the Node named name has a Challenge solver once set
// up.
func (s Scenario) Solving(name string) bool {
	return slices.ContainsFunc(s.Nodes, func(n Node) bool { return n.Name == name && n.ChallengeSolver })
}

func (s Scenario) RootNode(r LibraryRoot) string {
	if r.Node != "" {
		return r.Node
	}
	for _, n := range s.Nodes {
		if n.Setup == SetupController {
			return n.Name
		}
	}
	return ""
}

func (s Scenario) checkWorks(add func(format string, args ...any)) {
	w := s.Library.Works
	switch {
	case w == nil:
	case w.ContentType != "movie":
		add("library works content_type is %q; only movie Works come from a catalog", w.ContentType)
	case s.TMDB == nil:
		add("library works adds movies, and tmdb serves none")
	case !slices.ContainsFunc(s.Library.Roots, func(r LibraryRoot) bool { return r.ContentType == w.ContentType }):
		add("library works adds movies, and library has no movie root")
	}
}

func (s Scenario) checkRootNodes(add func(format string, args ...any)) {
	for _, r := range s.Library.Roots {
		if n := s.RootNode(r); n != "" && !slices.Contains(s.storing(), n) {
			add("library root %s is on node %s, which does not hold storage", r.Folder, n)
		}
	}
}

// storing names each Node that holds Storage once set up: a join or
// controller Node listing it, and a controller Node that lists no Roles or
// whose Scenario has no Node listing it, since Storage always has a holder.
func (s Scenario) storing() []string {
	listed := slices.ContainsFunc(s.Nodes, func(n Node) bool { return n.Setup != SetupNone && slices.Contains(n.Roles, role.Storage) })
	var holders []string
	for _, n := range s.Nodes {
		switch {
		case n.Setup == SetupNone:
		case slices.Contains(n.Roles, role.Storage), n.Setup == SetupController && (len(n.Roles) == 0 || !listed):
			holders = append(holders, n.Name)
		}
	}
	return holders
}
