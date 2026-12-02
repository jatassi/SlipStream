# The Fake world

`fakeworld start` launches the Scenario's Nodes from the run's binary copy and the fakes every boundary needs, and writes `manifest.json`: every Node's addresses, data dir, PID and state, every front, the releases with their sizes and BLAKE3 hashes, the browser block, the Admin and the API key. Read it before guessing any address. `$FW` with no arguments prints every verb.

## Isolation

A real SlipStream instance is out of reach as long as a run holds to four rules:

1. Type and dial only addresses the manifest names: `{nodes.<n>.url}`, `{nodes.<n>.browserUrl}` and the fronts. Every address an Admin enters in a recipe is a fake's front.
2. Touch only data dirs the manifest names. They sit in the run's scratch dir.
3. Drive only the fresh Chromium that `playwright cli` launches from the run's config; never your own browser, Claude in Chrome or a desktop browser pane.
4. Stop and kill only through `fakeworld stop` and `fakeworld node`, which act on the manifest's PIDs. Never kill by process name.

A production log or database is off limits. Doctor's checks 1 and 5 catch a run that slipped.

## Fronts

Each Node reaches each fake through its own front, a listener on `127.0.0.1` that the supervisor owns, so the world knows which Node dialled and a fault can hit one Node's traffic alone. The manifest's `fronts` list names each by `target` and `node` (`world` is the harness's own). Targets on `home`:

| Target | What crosses it |
|---|---|
| `tmdb` | metadata lookups (routes `search`, `movie`) |
| `omdb` | ratings and awards lookups (route `title`) |
| `fixture-site` | every Indexer site, each at its own host under `fixture-site.fake.localhost` (routes `<site>.<route>`, such as `torznab.api`, `brook.rss`, `larkspur.search`) |
| `tracker` | announces (route `announce`) |
| `smtp` | the SMTP server an Admin saves, plaintext with STARTTLS or implicit TLS on one front |
| `seeders` or `seeders/<release>` | every swarm byte from the fake seeders, TCP only |
| `link/<node>` | the Node link to the Node that listens, for example `link/home` |
| `transmission` | fake-transmission's RPC (route `rpc`), on a Scenario that gives the Node a Transmission, such as `external-clients`. The world typed its front as the client's address |
| `qbittorrent`, `deluge`, `rtorrent` | fake-qbittorrent's WebUI API (route `webui`), fake-deluge's JSON-RPC (route `json`) and fake-rtorrent's XML-RPC (route `rpc`), on a Scenario that gives the Node that kind, such as `external-kinds`. The world typed each front as the client's address |
| `dht` | KRPC queries to fake-dht, the Node's one DHT router. A UDP socket per Node, not a front, so fault rules don't play on it |
| `tracker-udp` | BEP 15 announces of public releases, whose `.torrent` and magnet link name it. A UDP socket per Node, not a front, so fault rules don't play on it |

The Indexer was entered as `https://torznab.fixture-site.fake.localhost/torznab`. Each Node's `endpoints.searching.sites` sends every host under `fixture-site.fake.localhost` to that Node's own fixture-site front, so a fault rule on `fixture-site@seedbox` plays on the seedbox's searches and one on `fixture-site@home` on the Controller's. A feed entered at `https://prowlarr.fixture-site.fake.localhost/torznab` lists the same Releases with each item naming the source `Fixture Source`, as Prowlarr does, so its first Grab makes that Tracker. Two private Torznab sites state their own seeding rule in each extended item: `heron` a seed time only, as seedpool does (10 days), and `tamarack` a ratio and a seed time, as TorrentLeech does (1:1 or 10 days). A Scenario's `tracker.sites` shortens them. A release's `sites` lists it on those sites only. Each site's `.torrent` and magnet link announce with that site's own passkey, one fake-tracker account per site, and the fake seeders with one of their own, so every Tracker's host is still `127.0.0.1` and the account tells the sites apart.

The relay Scenarios, `remote-relay` and `remote-relay-move`, add fakes of the outside world. `outside` is a SOCKS5 dialer at a front whose `target` is `outside` and `node` `world`: a client that signs in with a Scenario player's name (`phone`, `cafe`) connects from that player's own address, to a Node's public address or a name fake-dns answers. Its capture `outside-connections` holds one `outside.connect` record per CONNECT, with `to`, `player`, the `node` it arrived at, or `refused`. `dns` answers the Scenario's public names, and `dns-tcp` answers the CA's lookups. `acme` stands in for Let's Encrypt, and its `GET /roots/0` serves the root it signs with; `acme-eab` is a CA that requires external account binding. `plex-set-prefs` `{"customConnections": "<urls>"}` plays the Admin's own edit of Plex's Custom server access URLs.

## Faults

```text
fakeworld fault set <run> <id> <target>[@<node>] <fault> [--route r] [--param k=v]... [--skip n] [--times n] [--after <kind>[,k=v...]]
fakeworld fault clear <run> [<id>]
fakeworld fault list <run>
fakeworld fault wait <run> [--rule id] [--node n] [--after seq] [--timeout d]
```

The grammar of `<fault>`, one per rule:

```text
refuse | reset | stall | latency=200ms | throttle=256KiB/s | cut=64KiB | tls=untrusted|expired|wrong-name
status=<code>[,retry-after=<dur>][,reset-header=<name>] | hang | delay=15s | malformed | truncate | slow-body=<rate>
content-type=<media type>
```

- The first six and `tls=` are connection faults; the rest are HTTP faults and need a fake that speaks HTTP. A rule the front can't play is refused when set, naming the layer.
- `delay=15s` holds each matching request that long, then answers it as usual: a slow site whose Releases arrive late.
- `@<node>` limits a rule to the traffic of that Node; without it the rule holds every origin.
- `--skip 2 --times 1` plays the third match only. `--times 0`, the default, plays until cleared. A rule that has played its times drops out of `fault list` and doctor's active faults. A connection fault other than `reset` stays listed until `fault clear`, because the connections it took keep playing it.
- `--after <kind>,k=v` arms the rule on the first matching event-log record, never on a timer.
- Setting an id again replaces the rule. `fault clear` without an id clears every rule, the Scenario's included.
- `fault set` prints the `fault.set` record, and every firing logs `fault.fired` with its match count.

"Complete this torrent now" is `fault clear` on a throttle over `seeders`: the live connection speeds up, and the Node's libtorrent still downloads and hashes every piece. "Drop the Node link" is `fault set link-down link/home stall`, or `reset`.

## Cues

`fakeworld cue <run> <name> [<json args>]` plays a cue a fake declares; the manifest's `fakes[].cues` lists them. A cue changes only the world outside every Node. The `smtp` fake's cues each turn a play on, and `{"off": true}` turns it off: `smtp-auth-failure` (535), `smtp-defer` (451 to RCPT), `smtp-reject` (550 to RCPT), `smtp-tls-required` (530 to MAIL without TLS), `smtp-refused` (closed on accept) and `smtp-slow` (silent for `{"delay": "30s"}` before the greeting).

The `notify-sink` fake stands in for every notification provider but Email and Custom Script, a profile each: `discord`, `telegram`, `slack`, `pushover`, `gotify`, `ntfy`, `pushbullet`, `apprise` and `webhook`. Each profile has five cues, each on until `{"off": true}`: `<profile>-rate-limited` answers the provider's own slow-down, waiting `{"seconds": 2}` by default; `<profile>-refused` answers its refusal of the connection (401 or 403, Telegram's unknown chat, Pushover's unknown user, Slack's `action_prohibited`); `<profile>-gone` answers 404, or Slack's 410 `channel_is_archived`; `<profile>-down` answers 503 with no Retry-After; and `<profile>-slow` holds each answer for `{"delay": "40s"}`. When more than one is on, down wins over gone, gone over refused and refused over a slow-down, and slow holds whichever plays. Telegram, Pushover, Pushbullet and ntfy.sh reach the sink through `endpoints.notify`, under `/telegram`, `/pushover`, `/pushbullet` and `/ntfy`. A typed address points at the Controller's `notify-sink` front: `https://<front>/api/webhooks/<id>/<token>` for Discord, `https://<front>/services/<a>/<b>/<c>` for Slack, and `https://<front>/gotify`, `/ntfy`, `/apprise` or `/hook/<path>` for Gotify, ntfy, Apprise and the Webhook.

The `omdb` fake's `omdb-revoke-key` refuses `{"key": "…"}`, or every key it has seen, with OMDb's bad-key answer. `omdb-cap` spends the rest of today's allowance of `{"key": "…"}`, or of every key, so OMDb answers "Request limit reached!" until the next UTC midnight.

`plex-play`, `jellyfin-play` and `emby-play` start a session on a file the server lists, and return its `session`, which `plex-stop`, `jellyfin-stop` and `emby-stop` take as `{"session": "<key>"}`. A play names `path` (the file as the server names it, such as `/media/movies/...`), `user`, `player`, `playerKey` (required, stable across plays, as a real player's id is), `platform`, `product`, the stream decisions `video` and `audio` (`direct`, `transcode` or `none`) and `subtitles` (`none`, `direct` or `burned`), and optionally `version` (Jellyfin and Emby: the alternate version that plays), `containerChanged`, `received` (`container`, `videoCodec`, `height`, `bitrate`, `audioCodec`, `channels`, in the server's own names), `audioTrack`, `subtitleTrack` (a position among the file's embedded tracks, or -1 for its first Sidecar), `reasons`, `hardware` and `unreported`, which Emby takes as true unless the cue says false. On Plex, `received.bitrate` is in kbps, as `Media.bitrate` carries it, and `plex-select` with `{"session", "selected"}` sets whether that session's Media is selected; a play with `unselected: true` starts with none selected. `<kind>-looked` answers once a client next reads the server's session list. `<kind>-streams` with `{"path", "streams"}` sets the streams the fake reports for a file, and `<kind>-skip` with `{"paths": [...]}` leaves files out of every later scan. A Scenario's server sets these at start from its `MediaFile`s and `unlisted`, and plays its `plays` before `start` returns.

`fixture-site-list` with `{"release": "<name>"}` lists a release the Scenario marks `unlisted: true`, so a search after the cue finds it and one before does not. The `targets` Scenario holds its Bluray back this way until its WEB-DL is imported. A release the Scenario marks `untagged: true` lists no `tmdbid` or `imdbid`, so only its name says which film it is. `fixture-site-refuse` with `{"code": 101}` has the Torznab API answer every request with that Newznab error, which stops each Indexer on the site, and `{"code": 0}` serves requests again.

`fixture-site-feed` sets how the Torznab sites list their newest uploads, the listing RSS sync reads: `{"uploads": 250}` posts 250 made-up uploads a second apart, the newest at the cue, above the world's releases; `{"noPaging": true}` lists the newest page at every offset; `{"late": true}` holds every listing past the longest search wait; and `futureDates`, `longGUIDs` and `oversizedPage` play the cases SlipStream clamps. `{"site": "<label>"}` plays it on that site alone and keeps the others' listings, and a cue without `site` plays on every site and clears the listings a Scenario's Indexers set with `uploads`, `no_paging` and `always_late`. `{}` lists plainly again.

`tracker-unregister` with `{"release": "<name>"}` has fake-tracker respond to that release's announces with `Unregistered torrent` from then on, as for a torrent the site deleted while it seeds. The cue's result `was` says whether it already did.

`network` on fake-gateway plays a machine event outside every Node in a Scenario with a `network` block, and its result `nodes` lists the Nodes whose scripted network file it rewrote. `{"site": "<site>", "wan": "<address>"}` moves a site's public address, and `{"site": "<site>", "prefix6": "<2001:db8:…::/64>"}` changes its IPv6 prefix, or `"none"` takes it away. `{"node": "<node>", "service": "http", "family": "ipv6", "firewall": "blocks"}` sets a Node's firewall rule (`allows` or `blocks`) for a service (`http`, `plex`, `jellyfin` or `emby`), and `{"node": "<node>", "bind": "local"}` sets what its web listener accepts. Such a Scenario runs seven network fakes: `stun` and `stun-2`, `gateway` with `gateway-igd`, `dns`, `outside`, the SOCKS5 outside dialer a tester reaches another Node through, and `proxy`, the Admin's own reverse proxy, whose `tls=expired`, `tls=wrong-name` and `status=401` fault rules play per tester. Their captures are `stun-requests`, `gateway-requests` and `outside-connections`. A Scenario without a `network` block runs none of them, and its Nodes contact no STUN server and reach a gateway, a resolver and the outside dialer only at the world's sink, which drops everything.

`fixture-site-rss-item` with `{"release": "<name>"}` lists an `unlisted: true` release in Brook's RSS feed only, at `https://brook.fixture-site.fake.localhost/rss`. Brook's `?play=` takes `no-items`, `no-link`, `repeated-guid` or `no-size`, and any `brook_session` cookie other than the Scenario's gets 403.

Five catalog sites run a definition from the fake catalog, each at its own host: Larkspur signs in with a form and an image captcha and wants thanks before a download, Quarry takes an API key, Cinder takes a pasted cookie behind a browser challenge whose `cf_clearance` holds only for the Node and User-Agent it was earned on, Marsh signs in by POST and answers XML in windows-1251, and Ferry signs in at a one-time link with its passkey. A session holds only on the Node that signed in. `fixture-site-expire` with `{"site": "<label>"}` signs every session of that site out and stops its pasted cookie, so the next search signs in again. `fixture-site-maintenance` with `{"site": "<label>", "on": true}` answers 503 to every page until a cue with `"on": false`.

Five family sites each fake one family of ported site with the protocol of the port of the same id, at `<port id>.fixture-site.fake.localhost`: PassThePopcorn takes its API user and key as headers on every request, TorrentBytes signs in with a form, AvistaZ signs in with a username, password and PID to a bearer token, IPTorrents takes a pasted `uid` and `pass` cookie only with the browser's User-Agent, and NorBits signs in with a form and a two-factor code. NorBits' account has two-factor sign-in on, so a sign-in with no code shows the page that asks for one, and it takes the RFC 6238 code of the seed's authenticator key, whether the Node makes it from the key or the Admin types it for a Test. `fixture-site-expire` and `fixture-site-maintenance` take a family site's label too, and expiring AvistaZ ends its bearer tokens. Every other port's host replays its fixture from `fakes/site/ports/<port id>/`, and from any other host its exchanges name, such as an `api.` host under the port's. With no case cued a request gets the first exchange of any case that matches it. `fixture-site-port-case` with `{"port": "<port id>", "case": "<case>"}` answers from that case's exchanges in order and starts it over after its last, and `"case": ""` goes back to any case. A request out of order gets status 599 naming the exchange it expected.

A Scenario's `library.indexers` names each Indexer's `kind` (`torznab`, `rss`, `catalog` or `native`), its `site`, for a catalog Indexer its `definition`, for a native Indexer its `port`, the same id as its site, and for either its plain `settings`. Credentials come from the seed on a catalog or family site, and from the fixture's `settings` and pasted session on a port with no family site. With several Nodes holding Searching, each names its `home`. Setup adds a catalog Indexer through the API as an Admin would, after the catalog's first refresh, typing the code its captcha shows. The `catalog-sites` Scenario is one Controller with Quarry added at setup, for adding Larkspur by hand. The `indexers` Scenario has home and seedbox both holding Searching, and den holding no Role: Quarry, Larkspur, Marsh and Cinder are homed on seedbox, which signs them in and holds their sessions, and Fixture Site and Brook on home. seedbox has a Challenge solver, which clears Cinder's browser challenge, and home and den have none. It has four movies with one release each, so each search on a new Work can grab. The `ported-sites` Scenario has one native Indexer on each family site: PassThePopcorn, Torrent Bytes and AvistaZ homed on home, which holds every Role but Relaying, and IPTorrents and NorBits on seedbox, which holds Searching. NorBits signs in with its authenticator key. It has five movies with one release each. `$FW site $RUN <label> [--node <name>]` prints what an Admin enters for one of fixture-site's sites as JSON: `origin`, a feed's `feed` and `apiKey` (`torznab`, `prowlarr`), Brook's `feed` and `cookie`, or a catalog or family site's `settings`, for Cinder and IPTorrents the `cookie` and `userAgent`, Cinder's earned on that Node (the first Node by default), and for NorBits the two-factor `code` of now, for a Test with the authenticator key left out.

## Captures and the event log

`events.jsonl` in the run dir is the one ordered log of the run: launch, Node lifecycle, `node.error` lines, front opens and closes with bytes each way, faults, cues, steps, SSE messages and captures. Readers read the file, so they work on a live run, a stopped one and a downloaded CI bundle.

```sh
$FW announces list $RUN --node seedbox
$FW announces wait $RUN --node seedbox --where event=completed --after <seq> --timeout 60s
$FW announces open $RUN <seq> --proof <f>/<s>
```

- `announces` is the tracker's capture: one `tracker.announce` record per announce, attributed to the Node by the front it came through. `data.event` is `started`, `completed` or empty for a regular announce, which libtorrent spaces five minutes apart; wait on `started` and `completed` only.
- `seeding` is fake-tracker's count of each site account's time on each torrent, written from UNIT3D's PHP: a `tracker.seeding` record whenever one changes, attributed to the Node of the account's last announce. `data.account` is the site's label, with `release`, `infoHash`, `seedSeconds`, `uploaded`, `downloaded` and the flags `seeder`, `active`, `owes`, `prewarned` and `hitAndRun`. Each seeder announce credits the time since the account's last one when that came under 90 minutes earlier from a seeder that hadn't stopped. A torrent that stops announcing while it `owes` its site's rule is prewarned after `tracker.prewarn` (UNIT3D's 1 day) and a hit and run after `tracker.grace` (3 days). A peer that vanishes without `stopped` goes inactive after `tracker.inactive_after` (2 hours). `$FW seeding wait $RUN --where account=heron --where hitAndRun=true` waits for one. The fake seeders' account keeps none. Every accepted announce's response also carries `complete`, `incomplete` and `downloaded`.
- `udp-announces` is fake-tracker's capture of BEP 15 announces, those of public releases: one `tracker.udp-announce` record per announce with the same fields as `announces` and no passkey, attributed to the Node by the socket it came to. Its responses carry the swarm counts the HTTPS ones do, from the same swarm.
- `mail` is the `smtp` fake's capture: one `smtp.message` record per accepted message with its envelope (`from`, `to`), `username`, `security` (`none`, `starttls` or `tls`), `subject`, `text` and `html`, attributed to the sending Node. `open` copies `message.eml`, `message.html` and `message.txt`.
- `notify` is `notify-sink`'s capture: one `notify.request` record per request it answered, attributed to the sending Node, with `profile`, `method`, `path` (secrets in it as `[set]`), the `status` it answered and `dump`, the request as `outbound.Dump` writes it, which equals the provider's golden file under `internal/notifications/providers/testdata`. Each poster or attachment it carried is one of its files, which `open` copies. `$FW notify wait $RUN --where profile=discord --where status=200` waits for a Discord message that went through, since SlipStream posts with `?wait=true`.
- `script` is `capture-script`'s capture: one `script.run` record per run of `<run>/bin/capture-script`, attributed to the Node it ran on, with its `argv`, every variable it got in `env`, the `event` file `NOTIFICATION_EVENT_FILE` named, which is also its file `event.json`, and the `exit` it made. Its flags play the rest: `--exit N --say text`, `--spam <bytes>`, `--sleep 60s` and `--child`. The world builds it only for a Scenario whose `notify` lists `script`.
- `lookups` is fake-dht's capture: one `dht.query` record per KRPC query, attributed to the Node by the socket it came to. `data.method` is `ping`, `find_node`, `get_peers` or `announce_peer`, and `data.infoHash` is set for the last two. `$FW lookups list $RUN --node home --where method=get_peers --where infoHash=<hex>` lists a Node's lookups of one torrent. A private torrent's info hash never appears.
- `captchas` is fixture-site's record of each captcha image a site served, with its `site` and the `text` it shows. `sign-ins` records each sign-in a site accepted, with its `site` and `method`, attributed to the Node that signed in.
- `searches` is fixture-site's record of each Torznab search a site answered, with its `site`, `t`, `q`, `tvdbid`, `season` and `ep`, attributed to the Node that asked. `$FW searches list $RUN --where t=tvsearch --where season=0` lists the searches for specials.
- `leecher.hello` is the Scenario's leecher (`leecher: {node, release}`), attributed to its Node. After that Node's first accepted announce of the release, the leecher dials the Node's listen port through its `leecher/<node>` front and says a BitTorrent hello. `data.answered` says whether the Node answered for the release, and `data.error` says why not. Under the `loopback-peers` divergence the connection proves the listen port, so the Node's client card reads reachable. A Scenario with no leecher reads unproven. `home` has a leecher on seedbox.
- `works.added` is the world's one record for a Scenario's `library.works`, written once every Work is added: `data.contentType`, `data.count` and `data.seconds`, the time the adds took. The `scale` Scenario adds 20,000 movies that fake-tmdb generates from `tmdb.generated {count, seed}`, with ids from 50000001.
- `wait` takes the first match after `--after`, by default after the previous step's start. When the awaited record can arrive during an earlier step, pass `--after` the seq of a record printed before that step, such as a `fault.set` or `fault.fired`.
- `open` copies a record's files into the proof dir.

## fs

```sh
$FW fs stat $RUN <path>
$FW exec $RUN --proof <f>/<s> -- $FW fs match {runDir} '{mediaDir}/movies/<folder>/<file>' --release <release>
```

`stat` prints `{path, size, links, blake3}`. `match` exits 0 when the file's size and BLAKE3 equal the manifest's release, which proves a placed file from the receiving side. Both refuse a path outside the run dir and the scratch dir. Tokens expand only inside `exec`, hence the second form.

```sh
$FW fs rm $RUN 'shelf-movies/Copper Kettle (2012).mkv'
$FW fs mv $RUN shelf-movies/Nightfall 'shelf-movies/Nightfall (2014)'
$FW fs cp $RUN 'shelf-movies/Saltmarsh Radio (2018)' 'movies/Saltmarsh Radio (2018)'
```

`rm`, `mv` and `cp` change the library on disk as a person would, as journaled steps, so a replay repeats them. A path is relative to the media dir or absolute inside it, and each prints the path it removed or made. `mv` and `cp` take a file or a folder and refuse a destination that exists. A Scenario's `library.folders` are on disk before any root exists: `home` holds `shelf-movies` and `shelf-series`, which no root names, with real media the bundled tools made.

## Summary and replay

- `fakeworld summary <run>` writes `summary.md`: the build stamp, the Scenario, the last doctor result, every step with its exit and proof dir, the fault and cue timeline, every `node.error` with its step, and the proof file list. Text only, from the run dir alone.
- `fakeworld replay <run> [--to N] [--stop]` checks the bundle's `scenario.yaml` and binary against its manifest, starts a fresh world from the same Scenario, and runs the journaled steps 1 to N again, stopping at the first whose exit differs from the recorded one. A CI bundle replays its recorded test command instead; pass `--binary` with the uploaded `slipstream-<target>`.
- A bug verify finds gets a regression test built from the run's journal in the PR that fixes it.
