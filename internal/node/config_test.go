package node

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/node/internal/config"
)

var noTypes contenttype.Set

func TestDefaultsAreAValidTree(t *testing.T) {
	cfg := Defaults(noTypes, install.Dev)
	seen := map[string]string{}
	var paths []string
	for _, leaf := range config.Walk(&cfg) {
		if other, dup := seen[leaf.Env()]; dup {
			t.Fatalf("%s and %s share the environment name %s", other, leaf.Path, leaf.Env())
		}
		seen[leaf.Env()] = leaf.Path
		paths = append(paths, leaf.Path)
	}
	want := []string{
		"seed", "name", "torrent.listen", "torrent.downloads", "torrent.loopback_peers", "http.listen", "http.trusted_origins", "http.ports_to_try", "http.trusted_proxies", "link.listen", "link.advertise", "link.stream_window", "join.code",
		"log.level", "log.max_size_mb", "log.max_files", "log.max_age_days", "log.compress", "log.viewer_lines", "storage.path_limit", "backups.folder", "converting.scratch", "converting.ffmpeg", "network.script", "updates.extra_key", "relaying.port_offset", "relaying.hello_max", "relaying.proxy_from",
		"endpoints.tmdb.api", "endpoints.tmdb.images", "endpoints.tmdb.key_page", "endpoints.tvdb.api", "endpoints.tvdb.artwork", "endpoints.tvdb.key_page", "endpoints.omdb.api", "endpoints.omdb.key_page", "endpoints.subdl.api", "endpoints.subdl.key_page", "endpoints.subsource.api", "endpoints.subsource.key_page", "endpoints.gestdown.api", "endpoints.plex_tv.api", "endpoints.plex_tv.web", "endpoints.plex_tv.auth", "endpoints.plex_tv.desktop", "endpoints.torrent.dht_routers", "endpoints.network.stun", "endpoints.network.gateway", "endpoints.network.gateway6", "endpoints.network.resolver", "endpoints.network.outside_dialer", "endpoints.indexers.catalog", "endpoints.notify.telegram", "endpoints.notify.pushover", "endpoints.notify.pushbullet", "endpoints.notify.ntfy", "endpoints.notifying.public", "endpoints.searching.sites", "endpoints.updates.feed", "endpoints.certificates.lets_encrypt", "endpoints.trash.api", "endpoints.trash.raw", "endpoints.trash.ref",
		"timings.node.stop_deadline", "timings.node.restart_lock_wait", "timings.storage.busy_timeout", "timings.backups.scrypt", "timings.backups.zstd_window", "timings.backups.zstd_memory", "timings.backups.windows_retry", "timings.http.read_header", "timings.http.idle",
		"timings.live.heartbeat", "timings.live.retry",
		"timings.link.handshake", "timings.link.keepalive", "timings.link.write_timeout", "timings.link.redial_min", "timings.link.redial_max", "timings.link.fallback_delay", "timings.link.log_poll", "timings.link.log_archive_ttl",
		"timings.link.join_dial", "timings.link.await_dial",
		"timings.pairing.superseded_dial", "timings.pairing.unreachable_after",
		"timings.handover.stall", "timings.handover.abandon_after",
		"timings.role.restart_min", "timings.role.restart_max", "timings.role.beat", "timings.role.stall", "timings.role.probe", "timings.role.release", "timings.nodes.seen_persist", "timings.nodes.blip", "timings.nodes.settle", "timings.nodes.dial_invite", "timings.nodes.dial_report", "timings.nodes.traffic", "timings.nodes.reach", "timings.nodes.unknown_nodes", "timings.nodes.unknown_for", "timings.works.fetch", "timings.indexers.job", "timings.indexers.poll", "timings.indexers.limited", "timings.indexers.ladder", "timings.indexers.package_share", "timings.indexers.catalog_request", "timings.indexers.captcha", "timings.indexers.keep_queries", "timings.indexers.unanswered", "timings.indexers.rss_pages", "timings.indexers.rss_page_items", "timings.indexers.guid_bytes", "timings.searching.request", "timings.searching.floor", "timings.searching.hold", "timings.searching.job_cap", "timings.searching.keep", "timings.searching.results", "timings.searching.relogins", "timings.transfers.chunk", "timings.transfers.report", "timings.transfers.dial", "timings.transfers.estimate", "timings.transfers.lanes_start", "timings.transfers.lanes_grow", "timings.transfers.lanes_gain", "timings.transfers.lanes_max", "timings.transfers.ahead", "timings.transfers.sync_bytes", "timings.transfers.sync_every", "timings.transfers.retry_min", "timings.transfers.retry_max", "timings.transfers.damaged", "timings.transfers.piece",
		"timings.transfers.route_retry", "timings.transfers.pair_write", "timings.transfers.changed",
		"timings.grabs.retry_min", "timings.grabs.retry_max", "timings.grabs.progress", "timings.grabs.drain_batch", "timings.grabs.starts_per_pass", "timings.grabs.backlog_chunk", "timings.files.retry_min", "timings.files.retry_max", "timings.files.ready_coalesce",
		"timings.moves.guard", "timings.moves.reply_wait", "timings.moves.handoff_bound", "timings.moves.bound_margin", "timings.moves.stop_bound", "timings.moves.companions_per_file",
		"timings.moves.plan_lifetime", "timings.moves.plans", "timings.moves.plan_batch", "timings.moves.probe_page", "timings.moves.probe_page_bytes", "timings.moves.probes_in_flight",
		"timings.moves.probe_deadline", "timings.moves.pass_every", "timings.moves.pass_page", "timings.moves.step_lease", "timings.moves.jobs", "timings.moves.retry_after",
		"timings.moves.playing_every", "timings.moves.downloading_every", "timings.moves.remove_retry", "timings.moves.remove_bound",
		"timings.converting.trial", "timings.converting.stall", "timings.converting.progress", "timings.converting.kill_grace", "timings.converting.length_tolerance.floor", "timings.converting.length_tolerance.share", "timings.converting.speed_weight", "timings.converting.adjust_rate", "timings.converting.signature",
		"timings.conversions.drain_batch", "timings.conversions.pass", "timings.conversions.horizon", "timings.conversions.assumed_rate", "timings.conversions.tests_at_once", "timings.conversions.landing",
		"timings.formats.match", "timings.downloading.facts", "timings.downloading.announce_floor", "timings.downloading.resume_save", "timings.downloading.shutdown_save", "timings.downloading.start_spread", "timings.downloading.announce_jitter", "timings.downloading.totals_report", "timings.downloading.live_sample", "timings.downloading.route_check", "timings.downloading.resolve_hold", "timings.downloading.resolve_lease", "timings.downloading.resolve_keep", "timings.downloading.client_retry_min", "timings.downloading.client_retry_max", "timings.downloading.client_refused_retry", "timings.downloading.client_grace", "timings.downloading.client_resend_wait", "timings.downloading.client_missing_share", "timings.downloading.client_missing_floor", "timings.downloading.client_trackers", "timings.downloading.client_call", "timings.downloading.client_load_wait", "timings.downloading.client_load_every", "timings.downloading.client_run_wait", "timings.downloading.client_live_floor", "timings.downloading.holdings_page", "timings.downloading.holdings_max", "timings.downloading.reply_wait", "timings.downloading.announce_watch_every", "timings.media.probe", "timings.mail.send", "timings.serving.drain",
		"timings.storing.stat",
		"timings.sidecars.build_wait", "timings.sidecars.map_cap", "timings.sidecars.sidecar_cap", "timings.sidecars.queue", "timings.sidecars.survey_batch",
		"timings.subtitling.calls.attempts", "timings.subtitling.calls.try", "timings.subtitling.calls.retry_min", "timings.subtitling.calls.retry_max", "timings.subtitling.calls.wait",
		"timings.subtitling.fetch_cap", "timings.subtitling.archive_cap", "timings.subtitling.archive_members", "timings.subtitling.pack_members", "timings.subtitling.pack_bytes",
		"timings.subtitles.attempt_bound", "timings.subtitles.candidates_hold", "timings.subtitles.upload_hold", "timings.subtitles.attempt_hold", "timings.subtitles.pack_hold", "timings.subtitles.upload_cap", "timings.subtitles.drain_width", "timings.subtitles.reconcile_chunk", "timings.subtitles.survey_batch", "timings.subtitles.wake_delay", "timings.subtitles.keeper_poll",
		"timings.subtitles.map_retry_min", "timings.subtitles.map_retry_max", "timings.subtitles.node_retry", "timings.subtitles.remove_retry_min", "timings.subtitles.remove_retry_max", "timings.subtitles.cue_margin", "timings.subtitles.max_pause", "timings.subtitles.siblings",
		"timings.subtitles.sync.split_penalty", "timings.subtitles.sync.length_penalty", "timings.subtitles.sync.guard_max", "timings.subtitles.sync.prominence", "timings.subtitles.sync.prominence_gap", "timings.subtitles.sync.coverage", "timings.subtitles.sync.golden_tolerance", "timings.subtitles.sync.max_segments", "timings.subtitles.sync.min_segment", "timings.subtitles.sync.check_slack",
		"timings.metadata.attempts", "timings.metadata.try", "timings.metadata.retry_min", "timings.metadata.retry_max", "timings.metadata.wait", "timings.metadata.cache_entries", "timings.metadata.retest_min", "timings.metadata.retest_max", "timings.metadata.artwork_retry", "timings.metadata.changes_pages",
		"timings.tmdb.interval", "timings.tmdb.burst", "timings.tvdb.interval", "timings.tvdb.burst", "timings.omdb.interval", "timings.omdb.burst",
		"timings.subdl.interval", "timings.subdl.burst", "timings.subdl.busy.every", "timings.subdl.busy.tries",
		"timings.subsource.interval", "timings.subsource.burst",
		"timings.gestdown.interval", "timings.gestdown.burst", "timings.gestdown.refresh.every", "timings.gestdown.refresh.tries", "timings.gestdown.upstream",
		"timings.health.retry", "timings.health.check",
		"timings.media_servers.call", "timings.media_servers.keep_alive", "timings.media_servers.reconnect_min",
		"timings.media_servers.reconnect_max", "timings.media_servers.retry_min", "timings.media_servers.retry_max",
		"timings.media_servers.pin_poll", "timings.media_servers.scan_end_poll", "timings.media_servers.scan_end_poll_max",
		"timings.media_servers.scan_end_bound", "timings.media_servers.moved_confirm", "timings.media_servers.moved_step",
		"timings.media_servers.step_poll", "timings.media_servers.rename_snapshot", "timings.media_servers.upgrade_pairing",
		"timings.media_servers.section_folders", "timings.media_servers.session_cap", "timings.media_servers.index_age",
		"timings.media_servers.sent_age", "timings.media_servers.index_page", "timings.media_servers.missed_polls",
		"timings.media_servers.sessions_push", "timings.media_servers.string_cap", "timings.media_servers.path_cap",
		"timings.media_servers.reason_cap", "timings.media_servers.future_skew",
		"timings.notifications.send", "timings.notifications.ladder",
		"timings.housekeeping.prune_batch", "timings.netfacts.stun", "timings.netfacts.gateway", "timings.netfacts.ssdp_wait", "timings.netfacts.resolve", "timings.netfacts.connect", "timings.netfacts.tls", "timings.netfacts.read", "timings.netfacts.read_bytes", "timings.netfacts.pass", "timings.netfacts.confirm_floor", "timings.netfacts.mapping", "timings.netfacts.renew_fraction", "timings.netfacts.pinhole_tries",
		"timings.reachability.unit", "timings.reachability.read_fresh", "timings.reachability.echo", "timings.reachability.suggest",
		"timings.relaying.drain", "timings.relaying.udp_idle", "timings.relaying.hello_wait", "timings.relaying.direct_after", "timings.relaying.dns_recheck", "timings.relaying.plex_recheck", "timings.relaying.figures",
		"timings.requests.settle", "timings.requests.suggest_cache",
		"timings.updates.quiesce", "timings.updates.trial", "timings.updates.trial_attempts", "timings.updates.windows_retry", "timings.updates.fetch_streams", "timings.updates.check_failures", "timings.updates.ask_again", "timings.trash.request",
	}
	if !slices.Equal(paths, want) {
		t.Fatalf("leaves = %v, want %v", paths, want)
	}

	if _, _, err := LoadConfig(testDataDir(t), nil, noTypes, install.Dev); err != nil {
		t.Fatalf("defaults do not load: %v", err)
	}
	if host, _ := os.Hostname(); cfg.Name != host {
		t.Fatalf("name = %q, want the host name %q", cfg.Name, host)
	}
}

func TestLoadConfigDrawsASeedOnlyWhenNoneIsSet(t *testing.T) {
	dir := testDataDir(t)
	cfg, keys, err := LoadConfig(dir, nil, noTypes, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(cfg.Seed) {
		t.Fatalf("drawn seed %q is not 32 hex characters", cfg.Seed)
	}
	if got, want := keys[0], (Key{Key: "seed", Value: cfg.Seed, Default: "", Source: config.SourceRandom, Env: "SLIPSTREAM_SEED"}); got != want {
		t.Fatalf("seed key = %+v, want %+v", got, want)
	}
	if got := overrides(keys); len(got) != 0 {
		t.Fatalf("overrides = %v, want none", got)
	}

	cfg, keys, err = LoadConfig(dir, []string{"SLIPSTREAM_SEED=fixed"}, noTypes, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	want := []Key{{Key: "seed", Value: "fixed", Default: "", Source: config.SourceEnv, Env: "SLIPSTREAM_SEED"}}
	if cfg.Seed != "fixed" || !slices.Equal(overrides(keys), want) {
		t.Fatalf("seed = %q, overrides = %v, want fixed and %v", cfg.Seed, overrides(keys), want)
	}
}

func testDataDir(t *testing.T) DataDir {
	t.Helper()
	d, err := ParseDataDir(shortTempDir(t))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestHTTPConfigReadsListenAndTrustedOrigins(t *testing.T) {
	cfg, _, err := LoadConfig(testDataDir(t), []string{
		"SLIPSTREAM_HTTP_LISTEN=127.0.0.1:0",
		"SLIPSTREAM_HTTP_TRUSTED_ORIGINS=https://media.example.com,http://192.0.2.1:8484",
	}, noTypes, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(cfg.HTTP.Listen, cfg.HTTP.TrustedOrigins); got != "127.0.0.1:0 [https://media.example.com http://192.0.2.1:8484]" {
		t.Fatalf("http = %s", got)
	}
	if got := Defaults(noTypes, install.Dev).HTTP.Listen.String(); got != "[::]:8484" {
		t.Fatalf("default http.listen = %s, want [::]:8484", got)
	}
	_, _, err = LoadConfig(testDataDir(t), []string{"SLIPSTREAM_HTTP_TRUSTED_ORIGINS=https://media.example.com,https://Media.Example.com:443/"}, noTypes, install.Dev)
	if err == nil || err.Error() != `env: SLIPSTREAM_HTTP_TRUSTED_ORIGINS: item 2: "https://Media.Example.com:443/": not in canonical form. Write it as https://media.example.com` {
		t.Fatalf("err = %v, want the bad origin named", err)
	}
}

func TestEndpointsSearchingSitesReadsDomainAddressPairs(t *testing.T) {
	fsys := fstest.MapFS{"config.yaml": {Data: []byte("endpoints:\n  searching:\n    sites: [fixture-site.fake.localhost=127.0.0.2:4431]\n")}}
	cfg, _, err := loadConfig(fsys, nil, noTypes, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	if at, ok := cfg.Endpoints.Searching.Address("torznab.fixture-site.fake.localhost"); !ok || at.String() != "127.0.0.2:4431" {
		t.Fatalf("torznab.fixture-site.fake.localhost dials %s, %t; want 127.0.0.2:4431", at, ok)
	}
	if got := Defaults(noTypes, install.Dev).Endpoints.Searching.Sites; got != nil {
		t.Fatalf("default endpoints.searching.sites = %v, want none", got)
	}
	_, _, err = loadConfig(fstest.MapFS{}, []string{"SLIPSTREAM_ENDPOINTS_SEARCHING_SITES=fixture-site.fake.localhost"}, noTypes, install.Dev)
	if want := `env: SLIPSTREAM_ENDPOINTS_SEARCHING_SITES: item 1: "fixture-site.fake.localhost": not <domain>=<address>`; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %s", err, want)
	}
}

const goldenCode = "SLP1-CC6WT-AB6RG-SPD48-JAH4B-QCJV9-XJ6AS-K7D1M-PMTVC-DNQ6Y-W3HE9-SG213-Z0000-58D1S-QG852-G"

func TestAJoinCodeIsAlwaysRedacted(t *testing.T) {
	cfg, keys, err := LoadConfig(testDataDir(t), []string{"SLIPSTREAM_JOIN_CODE=" + strings.ToLower(goldenCode)}, noTypes, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	want := []Key{{Key: "join.code", Value: "SLP1-[redacted]", Default: "", Source: config.SourceEnv, Env: "SLIPSTREAM_JOIN_CODE"}}
	if cfg.Join.Code.String() != goldenCode || !slices.Equal(overrides(keys), want) {
		t.Fatalf("join.code = %s, overrides %v; want the code read and %v", cfg.Join.Code, overrides(keys), want)
	}

	damaged := goldenCode[:len(goldenCode)-1] + "H"
	_, _, err = LoadConfig(testDataDir(t), []string{"SLIPSTREAM_JOIN_CODE=" + damaged}, noTypes, install.Dev)
	if want := "env: SLIPSTREAM_JOIN_CODE: the Join Code is mistyped or cut short"; err == nil || err.Error() != want || ExitCode(err) != ExitUsage {
		t.Fatalf("err = %v, want %q with exit %d", err, want, ExitUsage)
	}
}

func TestLinkAdvertiseIsAPeerAddressRecord(t *testing.T) {
	cfg, keys, err := LoadConfig(testDataDir(t), []string{"SLIPSTREAM_LINK_ADVERTISE=203.0.113.5:443,[2001:db8::5]:443"}, noTypes, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	want := []Key{{Key: "link.advertise", Value: "203.0.113.5:443,[2001:db8::5]:443", Default: "", Source: config.SourceEnv, Env: "SLIPSTREAM_LINK_ADVERTISE"}}
	if got := fmt.Sprint(cfg.Link.Advertise); got != "[203.0.113.5:443 [2001:db8::5]:443]" || !slices.Equal(overrides(keys), want) {
		t.Fatalf("link.advertise = %s, overrides %v; want both addresses and %v", got, overrides(keys), want)
	}

	dir := testDataDir(t)
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("link:\n  advertise:\n    - 203.0.113.5:0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = LoadConfig(dir, nil, noTypes, install.Dev)
	if want := "config.yaml:2: link.advertise: address 203.0.113.5:0 isn't a literal IP and port"; err == nil || err.Error() != want || ExitCode(err) != ExitUsage {
		t.Fatalf("err = %v, want %q with exit %d", err, want, ExitUsage)
	}

	nine := "SLIPSTREAM_LINK_ADVERTISE=192.0.2.1:1,192.0.2.2:1,192.0.2.3:1,192.0.2.4:1,192.0.2.5:1,192.0.2.6:1,192.0.2.7:1,192.0.2.8:1,192.0.2.9:1"
	_, _, err = LoadConfig(testDataDir(t), []string{nine}, noTypes, install.Dev)
	if want := "env: link.advertise: a peer address record holds 1 to 8 addresses, not 9"; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func fixtureTypes() contenttype.Set { return contenttype.NewSet(contenttypetest.New().Def()) }

func TestAContentTypesEndpointsAreKeysOfTheirOwn(t *testing.T) {
	types := fixtureTypes()
	cfg := Defaults(types, install.Dev)
	var paths []string
	for _, leaf := range config.Walk(&cfg) {
		if strings.HasPrefix(leaf.Path, "endpoints.content_types.") {
			paths = append(paths, leaf.Path+" "+leaf.Env())
		}
	}
	if want := []string{"endpoints.content_types.fixture.api SLIPSTREAM_ENDPOINTS_CONTENT_TYPES_FIXTURE_API"}; !slices.Equal(paths, want) {
		t.Fatalf("endpoints leaves = %q, want %q", paths, want)
	}

	env := Env{DataDir: testDataDir(t), Types: types}
	resolved, err := Resolve(env)
	if err != nil {
		t.Fatal(err)
	}
	key := Key{Key: "endpoints.content_types.fixture.api", Value: "https://fixture.invalid/v1", Default: "https://fixture.invalid/v1", Source: config.SourceDefault, Env: "SLIPSTREAM_ENDPOINTS_CONTENT_TYPES_FIXTURE_API"}
	if !slices.Contains(resolved.Keys, key) || !slices.Equal(resolved.Census, []string{"endpoints.tmdb.api", "endpoints.tmdb.images", "endpoints.tmdb.key_page", "endpoints.tvdb.api", "endpoints.tvdb.artwork", "endpoints.tvdb.key_page", "endpoints.omdb.api", "endpoints.omdb.key_page", "endpoints.subdl.api", "endpoints.subdl.key_page", "endpoints.subsource.api", "endpoints.subsource.key_page", "endpoints.gestdown.api", "endpoints.plex_tv.api", "endpoints.plex_tv.web", "endpoints.plex_tv.auth", "endpoints.plex_tv.desktop", "endpoints.torrent.dht_routers", "endpoints.network.stun", "endpoints.indexers.catalog", "endpoints.notify.telegram", "endpoints.notify.pushover", "endpoints.notify.pushbullet", "endpoints.notify.ntfy", "endpoints.updates.feed", "endpoints.certificates.lets_encrypt", "endpoints.trash.api", "endpoints.trash.raw", "endpoints.content_types.fixture.api"}) || !slices.Equal(resolved.ContentTypes, []string{"fixture"}) {
		t.Fatalf("resolved = %+v; want %+v, the key in the census and contentTypes [fixture]", resolved, key)
	}

	env.Environ = []string{"SLIPSTREAM_ENDPOINTS_CONTENT_TYPES_FIXTURE_API=https://127.0.0.1:8443/v1"}
	resolved, err = Resolve(env)
	if err != nil {
		t.Fatal(err)
	}
	key = Key{Key: "endpoints.content_types.fixture.api", Value: "https://127.0.0.1:8443/v1", Default: "https://fixture.invalid/v1", Source: config.SourceEnv, Env: "SLIPSTREAM_ENDPOINTS_CONTENT_TYPES_FIXTURE_API"}
	if !slices.Contains(resolved.Keys, key) || !slices.Equal(resolved.Census, []string{"endpoints.tmdb.api", "endpoints.tmdb.images", "endpoints.tmdb.key_page", "endpoints.tvdb.api", "endpoints.tvdb.artwork", "endpoints.tvdb.key_page", "endpoints.omdb.api", "endpoints.omdb.key_page", "endpoints.subdl.api", "endpoints.subdl.key_page", "endpoints.subsource.api", "endpoints.subsource.key_page", "endpoints.gestdown.api", "endpoints.plex_tv.api", "endpoints.plex_tv.web", "endpoints.plex_tv.auth", "endpoints.plex_tv.desktop", "endpoints.torrent.dht_routers", "endpoints.network.stun", "endpoints.indexers.catalog", "endpoints.notify.telegram", "endpoints.notify.pushover", "endpoints.notify.pushbullet", "endpoints.notify.ntfy", "endpoints.updates.feed", "endpoints.certificates.lets_encrypt", "endpoints.trash.api", "endpoints.trash.raw"}) {
		t.Fatalf("resolved = %+v; want %+v and only the core endpoints in the census", resolved, key)
	}
	cfg, _, err = LoadConfig(env.DataDir, env.Environ, types, install.Dev)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := cfg.Endpoints.ContentTypes.section(contenttypetest.ID).(*contenttypetest.Endpoints); !ok || got.API.String() != "https://127.0.0.1:8443/v1" {
		t.Fatalf("loaded section = %v, want api at the env value", got)
	}
}

func TestAnUnregisteredContentTypesKeyIsUnknown(t *testing.T) {
	types := fixtureTypes()
	dir := testDataDir(t)
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("endpoints:\n  content_types:\n    fixture:\n      api: https://127.0.0.1:1/\n    other:\n      url: https://127.0.0.1:2/\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := LoadConfig(dir, []string{"SLIPSTREAM_ENDPOINTS_CONTENT_TYPES_OTHER_URL=https://127.0.0.1:3/"}, types, install.Dev)
	want := "config.yaml:5: endpoints.content_types.other: unknown key\nenv: SLIPSTREAM_ENDPOINTS_CONTENT_TYPES_OTHER_URL: unknown key"
	if err == nil || err.Error() != want || ExitCode(err) != ExitUsage {
		t.Fatalf("err = %v, want %q with exit %d", err, want, ExitUsage)
	}
	_, _, err = LoadConfig(dir, nil, noTypes, install.Dev)
	if want := "config.yaml:2: endpoints.content_types: unknown key"; err == nil || err.Error() != want {
		t.Fatalf("with no types, err = %v, want %q", err, want)
	}
}

func TestARunCallsHoldIsShorterThanAJobsDeadline(t *testing.T) {
	dir := testDataDir(t)
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("timings:\n  indexers:\n    job: 15s\n  searching:\n    hold: 15s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := LoadConfig(dir, nil, noTypes, install.Dev)
	if want := "config.yaml:5: timings.searching.hold: 15s isn't shorter than timings.indexers.job, 15s, so a job's first poll can outlast its deadline"; err == nil || err.Error() != want || ExitCode(err) != ExitUsage {
		t.Fatalf("err = %v, want %q with exit %d", err, want, ExitUsage)
	}
}

func TestAJobCapNoLongerThanTheLongestSearchWaitIsRefused(t *testing.T) {
	dir := testDataDir(t)
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("timings:\n  searching:\n    job_cap: 10m\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := LoadConfig(dir, nil, noTypes, install.Dev)
	if want := "config.yaml:3: timings.searching.job_cap: 10m0s isn't longer than the longest search wait, 10m0s, so the Node can end a slow search before it reads as late"; err == nil || err.Error() != want || ExitCode(err) != ExitUsage {
		t.Fatalf("err = %v, want %q with exit %d", err, want, ExitUsage)
	}
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("timings:\n  searching:\n    job_cap: 10m1s\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadConfig(dir, nil, noTypes, install.Dev); err != nil {
		t.Fatalf("a job cap of 10m1s = %v, want it taken", err)
	}
}

func TestHoldingsBoundsOutsideTheirRangesAreRefused(t *testing.T) {
	dir := testDataDir(t)
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("timings:\n  downloading:\n    holdings_page: 99\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err := LoadConfig(dir, nil, noTypes, install.Dev)
	if want := "config.yaml:3: timings.downloading.holdings_page: 99 isn't between 100 and 10,000"; err == nil || err.Error() != want || ExitCode(err) != ExitUsage {
		t.Fatalf("err = %v, want %q with exit %d", err, want, ExitUsage)
	}
	if err := os.WriteFile(filepath.Join(dir.Path(), "config.yaml"), []byte("timings:\n  downloading:\n    holdings_max: 1000001\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = LoadConfig(dir, nil, noTypes, install.Dev)
	if want := "config.yaml:3: timings.downloading.holdings_max: 1000001 isn't between 1,000 and 1,000,000"; err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}
