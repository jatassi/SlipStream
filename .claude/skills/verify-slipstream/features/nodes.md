# Nodes

Nodes is where an Admin runs a Node in the cluster. `/nodes` is the landing, titled `Nodes`: the topology sentence, then the Diagram or the Roster, `?view=diagram` or `?view=roster`, opening on the Diagram at 1000px wide and up and on the Roster below. The Roster lists the Controller first, then each Worker, with its state, when it was last seen, how it is reached, its Roles and what its probes found; a row opens the Node, and its actions menu renames it, writes off what it holds and removes it. A Node's pages are its sections, and each opens with the Node's header: its name, its state with the state's definition, when it was last seen while away, its Roles and `Restart`. The sections are Overview, Roles, Web and API, Network, Torrent client (only on a Node that stands in Downloading), Searching (only on a Node that stands in Searching), Media Servers and Converting (only on a Node that stands in each), Transfers (only while SlipStream has more than one Node), Logs and Log settings. The Overview lists the Node's name, key, pairing and who dials it, then, under Version, its version and where its update stands, then, under System, when it started, its data folder and the addresses of its web, torrent and link listeners and its control socket, for any Node through the per-Node API. Web and API and Log settings edit the Node's own `config.yaml`, one field at a time. Logs streams the Node's log live, and Download logs saves its log folder as a zip. Restart restarts any Node, and the browser's own Node from the account menu, More and the palette too. `GET /api/v1/system` returns the facts of the Node that answers, plus the build stamp. A Worker that holds Serving answers its own address with its Controller's app, the Controller's sign-in and passkeys included, and while its Controller can't be reached it shows a status card of what it holds. A Node's Roles, drain and write-off are in [Roles](./roles.md), and offline Nodes, the grace and the nav dot in [Offline Nodes](./offline.md).

## Sub-features

- `nodes-landing` `/nodes` reads the topology sentence and the `Remote access · …` line (see [remote-access.md](./remote-access.md)) over the view tabs `Diagram` and `List`, with `Add a Node` as the page's action; a desktop browser 1000px wide or more opens on the Diagram, which takes drags, and a narrower window or a phone opens on the Roster, where the Diagram is there to look at without drags. The old `/system` lands on `/nodes`.
- `nodes-diagram` the Diagram draws each Node as a tile, home's at the centre and each Worker's smaller beside it, with the Node's name and `Online`, or `Last seen <age>`, such as `Last seen 3 minutes ago`, while away, on its plaque, a chip per Role and a machine for each Role the Node holds, each in the same place on every tile and each cabled into a grommet in the tile's top (Searching's radar dish sweeps while a search runs, Metadata's card catalog slides a drawer out on a fetch, Serving's booth lights `OPEN` while the Node listens, and Storage's cabinet gives each volume its roots sit on a drawer, fullest at the top, with the drawer's gauge at the share in use, `data-used` on its `[data-drawer]`, and its lamp lit); a glass conduit joins each Worker to home, and capsules travel along it while bytes move. Hovering a part lights it and dims the rest; a click opens the Inspector headed for it (`seedbox`, `Downloading on seedbox`, `home and seedbox`), and Escape closes it. `Storage on home` reads `3 roots on 2 volumes, 1.2 TB free.` (or `No library roots yet.`) and links `Library roots` to `/settings/library-roots`. Dragging a chip onto the other tile tints that tile by the plan's verdict under a ghost, on the kit's frost with a status dot for the verdict, reading the plan's word, such as `Moves Downloading`, or `Adds Searching` with Alt held; a drop opens `Review the change`, and a drop on a red tile, such as a second Relaying (`seedbox already has it`), opens nothing. While a dialog is open the Diagram takes no drag. Below 1000px and on phone it takes no drags (`data-takes-drags="false"`), and a tap on a part opens its Inspector as a sheet. It opens fitted, with `Zoom out` and `Fit` disabled in the group `Zoom`, which floats on the kit's frost: the wheel zooms about the pointer, `Zoom in`, `Zoom out` and `Fit` and the keys `+`, `-` and `0` step the svg's `viewBox` and fit it again, and dragging the floor of a zoomed Diagram pans it and selects nothing; zoomed in, a chip still drags onto a tile and a click still opens its Inspector. On phone two fingers pinch it and one finger pans it. The Inspector opens below the top bar, so the search capsule and `Add a Node` stay clear of each other. With home alone it draws one tile and an `Add a Node` button; past 15 Nodes a caption reads `The Diagram draws 15 Nodes. The Roster lists all <n>.`. Under reduced motion it is one still frame. No CSP violation is reported while it moves.
- `nodes-roster` the Roster is the kit's `NodeRoster`, a tray `Nodes` with the count of Nodes, holding the list `Nodes list`, one row per Node: a status dot, the Node's name, then `Online · Controller` for home, or `Online · seedbox connects to home` (`home connects to <name> · <n> ms round trip` for a dialed Worker), `Last seen <age>` while away, what it downloads, a list `What <name> found` of weak or failing probes, a chip per Role with what it holds (`Downloading · Draining, 3 torrents (41 GB) stay`), with a run dot while it covers for an away Node (on phone the held Roles read as one line of words and only a covering chip shows), or `No Roles yet` as its activity, and the menu `<name> actions` at the row's end. These are the facts the Diagram draws, in rows a screen reader reads. A row's link, named by its lamp's word then the Node's name (`Online home …`), opens `/nodes/<id>`, and the arrow keys move between rows. With one Node, `Add a Node` sits in the tray's footer band.
- `nodes-rename` `<name> actions`, then `Rename`, or `Rename` on the Overview, opens `Rename <name>`; a name another Node has reads `Another Node has this name` under the field, and a saved name shows on the Roster, the picker and the Node's page.
- `nodes-remove` `<name> actions`, then `Remove`, or `Remove <name>` on the Overview, asks `Remove <name>?`; a Node that holds work says what, `<name> still has 3 torrents (41 GB) for Downloading. Untick its Roles and remove <name> once that work finishes, or remove it now and give up that work.`, and its button reads `Remove and give up its work`. Past the re-confirm window the PIN dialog `Confirm it's you` comes first. The removed Node leaves the Roster and the page lands on `/nodes`. The Controller can't be removed: its dialog `home can't be removed` says to hand the Controller over first, and its Overview's Remove section says the same. `Write off` sits on the menu only of a Node that holds work.
- `nodes-overview` a Node's Overview lists Name with `Rename`, Key, Paired and, on a Worker, Connection with `Change`, which opens `How home connects to <name>` to paste a Node address or `Stop connecting from home`. On phone each fact reads its label above its value, with `Rename` and `Change` at the row's end; then the Version section lists Version, `2.5.0` without the `v` or `Development build` for a development build, and, on a release build, Update with the Node's row from `GET /api/v1/updates` (`Up to date`, `Downloading 2.5.1, 42%`, `Offline. It updates when it's back.`), which shows while the Node is offline or on another version too; then the System section lists Running since, Data folder, Web and API, Torrents, Node link and Control socket, and the data folder sits in the run's own scratch dir, not a developer database (P-255). `GET /api/v1/system` answers `startedAt` in UTC, ending `Z`, whatever the Node's zone, and Running since reads that instant in the browser's zone. A Worker on another version keeps its Overview, and System reads `<name> runs another version of SlipStream. Its listeners show again once it runs the Controller's version.`
- `nodes-sections` in the desktop shell the page tabs, a nav named for the Node, link Overview, Roles, Web and API, Network (see [remote-access.md](./remote-access.md)), Torrent client (only while the Node stands in Downloading), Searching (only while it stands in Searching), Transfers (only while SlipStream has more than one Node, see [transfers.md](./transfers.md)), Logs and Log settings and mark the current one; on phone the Node's page is pushed from the Roster with the back link `Nodes` and lists the other sections, and each is a pushed page whose back link reads the Node's name.
- `nodes-header` every section of `/nodes/<id>` opens with the Node's name as its title, then one line of its lamp and state word (`Online`, `Reconnecting`, `Offline`, `Offline too long`, `On another version` or `Restarting`), `Last seen <age>` while it is away, and an outlined chip per Role as the Roster words it, with `Restart` as the page's action. The lamp is green online, amber reconnecting, offline or on another version, red offline too long and white with the live glow while restarting. Hovering, tapping or pressing Enter on `Reconnecting`, `Offline`, `Offline too long` or `On another version` opens its one-sentence definition, such as `It isn't connected to the Controller, and its work waits until it's back online.` for `Offline`. On phone the line and `Restart` head every Node page, pushed sections included.
- `nodes-picker` with a Worker paired, the `Node` select lists every Node with its lamp, which a screen reader hears as its state word (`Online`, `Reconnecting`, `Offline`, `Offline too long` or `On another version`), and choosing one keeps the section.
- `nodes-system-api` `GET /api/v1/system` with the API key returns the PID, the data dir, the listeners and `build` with `stamped`, `commit` and `fingerprint`.
- `nodes-web-settings` Web and API shows `Listen on`, a choice of `All networks` or `This machine only` (an address set by hand in `config.yaml`, as every Fake world's is, shows its host read-only), and `Port`, with `Default All networks, port 8484.` and `Applies after restart.`, and `Ports to try`; choosing `All networks` in place of `This machine only` shows the warning that other devices on the network can open SlipStream before the save, and This machine only listens on both `::1` and `127.0.0.1` on one port; a saved port toasts `Web and API settings saved` and shows the `Restart needed` callout `Restart to use port <port>` (`Restart to listen on <all networks or this machine only>` when only the choice changed) with `Restart now`, a row that opens a sheet on a phone, a port out of range answers 422 with `Between 1 and 65535.`, and a port an environment variable sets is locked with `Set by SLIPSTREAM_HTTP_LISTEN` (P-244, P-245). The running port is the one the Node bound, so saving the port it listens on, after a fallback or on a Node that started on port 0, waits for no restart.
- `nodes-torrent-client` on a Node that stands in Downloading, Torrent client leads with its client's listen-port verdict (`Listening on <bound>. Peers from the internet have reached port <port>.`, or `... so it may not be reachable.` with the router hint, or `Can't listen on <listen>: <reason>.` under the chip `Not listening`); `Connection` holds `Listen address` and `Downloads folder` from the Node's `config.yaml` (`Applies after restart.`, a saved change shows `Restart <name> to use the new listen address` with `Restart now`, a folder the Node can't use answers 422 `folder_unusable` and shows its detail under the field) over the Details `With 0.0.0.0 or [::], the client listens on the address this computer reaches the internet from.` with the second network adapter note; `Speed`, `Queue` and `Peers` hold the live per-Node limits from `GET /api/v1/download-clients/{nodeId}/settings`, each saved alone by `PATCH` with the toast `Torrent client settings saved`. An offline Node keeps its limits and reads `<name> is offline. Its listen address and downloads folder show here when it reconnects.`; a Node without Downloading has no tab, and its address is not found. The Inspector's Downloading chip links `Torrent client` and `Torrents`.
- `nodes-searching` on a Node that stands in Searching, covering included, Searching holds `Challenge solver` and the Indexers homed on the Node. `Address` and `Timeout` (seconds, 10 to 180, 60 by default) save through `PUT /api/v1/nodes/{id}/challenge-solver`, which has the Node send `GET {address}/health` and saves only on a 200, with the toast `Saved <name>'s Challenge solver`; a solver the Node can't reach answers 422 `challenge_solver_unreachable` and shows `<name> can't reach a Challenge solver at <address>. Check the address and that the solver is running beside <name>.` under `Address`. `Remove` clears it with the toast `Removed <name>'s Challenge solver`. An offline Node shows its solver read-only under `<name> is offline. Saving tests the solver from <name>, so its Challenge solver can change once it's back.` `Indexers` lists the Indexers whose home Node it is, or `No Indexer has <name> as its home Node.` with a link to Indexers. A Node without Searching has no tab, and its address is not found. The Inspector's Searching chip links `Searching` and `Indexers`.
- `nodes-converting` on a Node that stands in Converting, `Converting` (after Media Servers) leads with what it converts with, `home converts with its processor.` in a `conversion` run, or `home can't convert anything. Turn on Use the processor when no GPU can, or give the Converting Role to a Node with a GPU.` with the switch off and no GPU, then `<n> Conversions are running on <name> now.` linking Activity's Conversions for that Node while any run. `Conversions at once` (1 to 16), `Only start Conversions in set hours` with `Start Conversions between` (01:00 to 07:00 by default) and `Use the processor when no GPU can` save through `PUT /api/v1/nodes/{id}/converting` with the toast `Converting settings saved`; `Scratch folder` with its free space, and under `Details` the unsupported `ffmpeg path`, save to the Node's `config.yaml`. `Test runs` lists each proof as `HDR10 to SDR H.264: Quick Sync, OpenCL tone mapping, 4.1 times real time.`, `tone mapping` opening its definition, and `Rerun test runs` posts `POST /api/v1/nodes/{id}/converting/rerun`. The Inspector's Converting chip reads `A Node with this Role reads the library files it converts and writes the files made from them.`, and on the Diagram the press lights one lamp per running Conversion (up to four) and turns its gears while any run.
- `nodes-port-fallback` a Node whose HTTP port another program holds at start binds one of the next ports, and its Overview reads `Port <configured> was taken, so SlipStream is on <bound>.` with `Change port` (P-246).
- `nodes-locked-key` a key that `.env` in the Node's data dir or its environment sets reads `Set by <variable>` with the control disabled, `PATCH .../config` answers 409 `set_by_environment` and `slipstream config set` exits 3 with `<key>: Set by <variable>.` (P-244).
- `nodes-log-settings` Log settings shows `Level`, `Rotate at`, `Files kept` and `Days kept` (0 reads `No limit`), `Compress rotated files` and `Lines kept for the viewer`; choosing a level saves it at once and toasts `Log settings saved`, the Node logs at the new level with no restart, and the `Log folder` reads the Node's log dir with `Copy` (P-247, P-248).
- `nodes-logs-viewer` Logs shows the Node's recent lines, then each new one: the time, a level chip, the subsystem and the message; it filters by minimum level, subsystem and search, `Pause` holds the list and reads `Paused, <n> new` until `Resume`, `Clear` empties the view only, a row expands to every attribute with `Copy as JSON`, scrolling up reads `Not following,` with `Jump to latest`, and a restarted Node draws `SlipStream restarted at <time>` (P-249).
- `nodes-logs-download` `Download logs` saves a zip of the Node's log folder holding `slipstream.log`, and a Node that doesn't answer toasts `Couldn't download the logs.` instead (P-250).
- `nodes-restart` the account menu's, More's and the palette's `Restart SlipStream…` and the Nodes header's `Restart` ask `Restart SlipStream?` (or `Restart <name>?` for a Worker); the browser's own Node shows `Restarting SlipStream…` over the page, and the page reloads onto the same address once a later `startedAt` answers, while a Worker's header reads `Restarting` and its sections read `<name> is restarting…` until its link is up again. A restart onto a saved port reads `SlipStream is moving to port <port>` with `Open SlipStream on port <port>`, which opens the same page on the new port (P-010).
- `nodes-serving` on a Worker holding Serving, its own address serves the Controller's app: the Admin signs in there with the Controller's PIN and lands on Home, `GET /api/v1/system` there reports the Controller's data dir, the live stream carries the Controller's events, and a passkey added there signs in there.
- `nodes-serving-unreachable` with the Controller stopped, every page at the Serving Worker's address lands on `/serving`, headed `home can't be reached from seedbox since <time>.` over `seedbox keeps seeding and finishes what it started.` and `Holding Searching and Downloading · seeding 0 torrents.`; its API answers 503 `controller_unreachable`, and `GET /api/v1/serving` answers the card's facts and no request. Once the Controller answers again the card goes back to the app.
- `nodes-dial` `GET /api/v1/nodes` holds each Node's `dial`: `by` names the side that dialed its live session, `node` or `controller`, and `controllerDials` lists the addresses the Controller dials it at, empty when the Node dials the Controller. `PUT /api/v1/nodes/{id}/dial` with `{"addresses":[]}` empties it, and a `nodeAddress` with another Node's key answers 409 `node_key_mismatch`. The pasted dial itself is in pairing.md.
- `nodes-topology` `GET /api/v1/nodes/topology` answers every Node with its `state` (`online`, `reconnecting`, `offline`, `lapsed` or `mismatched`), `since`, `lastSeenAt` while away, its Roles and, for a Node in step that stands in Downloading, `resources.downloading.torrents` with each Grab's id, title, `done`, `wanted` and `peers`; `links` holds the Controller's link to each Worker with its `dialer`, `state` and `rttMs`; and `sentence` says what stands out, `Both Nodes are online.` on the baseline and `seedbox is reconnecting.` just after seedbox stops.
- `nodes-traffic` while bytes move on a link or through a torrent client, an Admin's live stream carries `nodes.traffic` at most once a second: each live link's `abBps`, `baBps` and `rttMs`, and each reporting Node's `downBps`, `upBps` and `torrents` with each Grab's `done` and `peers`; once nothing moves, one more sample reads every rate 0 and the samples stop.
- `nodes-cli` `slipstream config set --data-dir <dir> <key> <value>` prints `<key>: <value>`, ending `, applies after restart` for a restart key, the Node's page shows the change, `config unset` prints the default, and `slipstream restart --data-dir <dir>` prints the Node's web address once its successor answers.

## How to get to it (user POV)

- Desktop shell: the sidebar's `Nodes`, below the separator and above `Tasks`, which opens the landing at `/nodes`; `List`, then a row, opens `/nodes/<id>`, whose page tabs `Overview`, `Roles`, `Web and API`, `Network`, `Torrent client` (on a downloading Node), `Searching` (on a searching Node), `Logs` and `Log settings` sit under the Node's name and its header line, and `Restart` is the page's action in the top bar. The `Nodes` row stays current on the landing and every Node page. The account menu holds `Restart SlipStream…` between the Startup sequence switch and `Sign out`.
- Phone shell: the `More` tab, then the `Nodes` button in the sheet `More`, listed above `Tasks`, which opens the Roster; a row opens the Node, then a section's row in the list named for the Node; every Node page opens with the header line and `Restart`. More holds `Restart SlipStream…` above `Sign out`. On Logs the filters sit behind `Filter`.
- Both shells: the palette's `Go to Nodes`, `Go to Overview`, `Go to Roles`, `Go to Web and API`, `Go to Network`, `Go to Torrent client` (when it downloads), `Go to Searching` (when it searches), `Go to Logs` and `Go to Log settings` for the browser's own Node, and `Restart SlipStream…`.
- API (Admin): `GET /api/v1/system`, `GET /api/v1/nodes` for the Node ids and their `dial`, `PUT /api/v1/nodes/{id}/dial`, `GET /api/v1/nodes/topology`, then per Node `GET /api/v1/nodes/{id}/system`, `GET` and `PATCH /api/v1/nodes/{id}/config` (a key to value map, `null` resets), `POST /api/v1/nodes/{id}/restart` (202 with `startedAt` and `boundPort`), `GET /api/v1/nodes/{id}/logs/stream` (server-sent `log.record` and `log.reset`, resuming with `?after=<seq>`) and `GET /api/v1/nodes/{id}/logs/archive`; the live events `node.settings-changed` and `nodes.traffic`.
- Serving: a Worker that holds Serving, at its own address (`{nodes.seedbox.browserUrl}` on `serving`); `/serving` is its status card, and `GET /api/v1/serving` (no sign-in) answers any Worker's facts.
- Host CLI: `slipstream version` prints the same build stamp; `slipstream config set --data-dir <dir> <key> <value>`, `config unset` and `restart --data-dir <dir>`.

## Driving it with fakeworld and playwright cli

Preconditions:

- The baseline: a `home` run, doctor passing, `{runId}-admin-desktop` signed in.
- The Serving steps want their own `serving` run, where seedbox holds Serving too, with doctor passing and `$FW browser $RUN` run; they open their own session at seedbox's address.

Steps:

- **Open Nodes.** Choose `Nodes` in the sidebar. The URL ends `/nodes`, the page is headed `Nodes` over `Both Nodes are online.`, and the view tab `Diagram` is current. Choose `List`: home's row reads `Online · Controller`, seedbox's `Online · seedbox connects to home`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "Main" }).getByRole("link", { name: "Nodes" })'
  $FW exec $RUN --proof nodes/nodes-landing -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-landing/diagram.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "View" }).getByRole("link", { name: "List" })'
  $FW exec $RUN --proof nodes/nodes-roster -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("list", { name: "Nodes list" })' --filename={runDir}/proof/nodes/nodes-roster/roster.aria.yml
  $FW exec $RUN --proof nodes/nodes-roster -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-roster/roster.png
  ```

- **Read and drag the Diagram.** Choose `Diagram`. The figure `Diagram` holds two `[data-node]` tiles and one `[data-link]`, with `data-takes-drags="true"`. Click seedbox's tile, its `downloading` chip and the link: the Inspector reads `seedbox`, `Downloading on seedbox` and `home and seedbox`, and Escape closes each. Drag seedbox's `downloading` chip onto home's tile: the tile reads `data-verdict="allow"`, the ghost `Moves Downloading`, and the drop opens `Review the change` with `home starts Downloading.`; `Cancel` it. With Alt held, drag `searching` the same way: the ghost reads `Adds Searching` and the Review `home starts Searching.`. With Alt held, drag `relaying`: the tile reads `data-verdict="block"`, the ghost `Add Relaying seedbox already has it`, and the drop opens nothing.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "View" }).getByRole("link", { name: "Diagram" })'
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop run-code "async page => { const b = await page.locator('[data-link]').boundingBox(); await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2); return page.getByRole('complementary', { name: 'home and seedbox' }).textContent(); }"
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop press Escape
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop run-code "async page => { const centre = async (s) => { const b = await page.locator(s).boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; }; const [fx, fy] = await centre('[data-node=\"{nodes.seedbox.nodeId}\"] [data-chip=\"downloading\"]'); const [tx, ty] = await centre('[data-node]:not([data-node=\"{nodes.seedbox.nodeId}\"]) [data-item=\"tile.base\"]'); await page.mouse.move(fx, fy); await page.mouse.down(); await page.mouse.move(tx, ty, { steps: 25 }); const verdict = await page.locator('[data-node][data-verdict]').getAttribute('data-verdict'); await page.screenshot({ path: '{runDir}/proof/nodes/nodes-diagram/drag.png' }); await page.mouse.up(); return { verdict, review: await page.getByRole('dialog', { name: 'Review the change' }).textContent() }; }"
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Review the change" }).getByRole("button", { name: "Cancel" })'
  ```

- **Zoom and pan the Diagram.** `Zoom out` and `Fit` are disabled. Turn the wheel two notches up over seedbox's tile: the `viewBox` narrows and seedbox's tile stays under the pointer. Drag the floor up: the tiles follow the pointer as far as the drawing's edge. Drag seedbox's `downloading` chip onto home's tile: the drop still opens `Review the change`; `Cancel` it. Click seedbox's tile: the Inspector `seedbox` opens 12px below the top bar, and the search capsule ends left of `Add a Node`. Escape, then `Fit`: the `viewBox` is the fitted one again.

  ```sh
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop run-code "async page => { const svg = page.locator('.diagram svg'); const fitted = await svg.getAttribute('viewBox'); const tile = page.locator('[data-node=\"{nodes.seedbox.nodeId}\"] [data-item=\"tile.base\"]'); const b = await tile.boundingBox(); const x = b.x + b.width / 2, y = b.y + b.height / 2; await page.mouse.move(x, y); for (let i = 0; i < 2; i++) { await page.mouse.wheel(0, -100); } await page.waitForTimeout(300); const under = await page.evaluate(([px, py]) => document.elementFromPoint(px, py)?.closest('[data-node]')?.getAttribute('data-node'), [x, y]); const zoomed = await svg.getAttribute('viewBox'); await page.screenshot({ path: '{runDir}/proof/nodes/nodes-diagram/zoomed.png' }); return { fitted, zoomed, under }; }"
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop run-code "async page => { const f = await page.getByRole('figure', { name: 'Diagram' }).boundingBox(); const before = await page.locator('[data-node]').first().boundingBox(); await page.mouse.move(f.x + f.width / 2, f.y + f.height - 12); await page.mouse.down(); await page.mouse.move(f.x + f.width / 2, f.y + f.height - 72, { steps: 15 }); await page.mouse.up(); const after = await page.locator('[data-node]').first().boundingBox(); return { moved: after.y - before.y }; }"
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop run-code "async page => { const centre = async (s) => { const b = await page.locator(s).boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; }; const [fx, fy] = await centre('[data-node=\"{nodes.seedbox.nodeId}\"] [data-chip=\"downloading\"]'); const [tx, ty] = await centre('[data-node]:not([data-node=\"{nodes.seedbox.nodeId}\"]) [data-item=\"tile.base\"]'); await page.mouse.move(fx, fy); await page.mouse.down(); await page.mouse.move(tx, ty, { steps: 25 }); await page.mouse.up(); return page.getByRole('dialog', { name: 'Review the change' }).textContent(); }"
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Review the change" }).getByRole("button", { name: "Cancel" })'
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop run-code "async page => { const b = await page.locator('[data-node=\"{nodes.seedbox.nodeId}\"] [data-item=\"tile.base\"]').boundingBox(); await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2); const inspector = page.getByRole('complementary', { name: 'seedbox' }); await inspector.waitFor(); await page.screenshot({ path: '{runDir}/proof/nodes/nodes-diagram/inspector.png' }); const bar = await page.getByRole('banner').boundingBox(); const search = await page.getByRole('button', { name: 'Search Works or run a command' }).boundingBox(); const add = await page.getByRole('button', { name: 'Add a Node' }).boundingBox(); return { gap: (await inspector.boundingBox()).y - (bar.y + bar.height), clear: search.x + search.width < add.x }; }"
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop press Escape
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("group", { name: "Zoom" }).getByRole("button", { name: "Fit" })'
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-desktop eval "document.querySelector('.diagram svg').getAttribute('viewBox')"
  ```

- **Rename and remove from the Roster.** Choose `seedbox actions`, then `Rename`, and enter `home`: the field reads `Another Node has this name`. Enter `box`: the row reads `box`. Rename it back to `seedbox` the same way. Choose `seedbox actions`, then `Remove`: the dialog `Remove seedbox?` says what it holds, if anything; `Cancel` it. Choose `home actions`, then `Remove`: the dialog `home can't be removed` says to hand the Controller over first. A real removal is the last step of a run, or its own `home` run.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "seedbox actions" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("menuitem", { name: "Rename" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("dialog", { name: "Rename seedbox" }).getByRole("textbox", { name: "Name" })' home
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Rename seedbox" }).getByRole("button", { name: "Rename" })'
  $FW exec $RUN --proof nodes/nodes-rename -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-rename/taken.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("dialog", { name: "Rename seedbox" }).getByRole("textbox", { name: "Name" })' box
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Rename seedbox" }).getByRole("button", { name: "Rename" })'
  $FW exec $RUN --proof nodes/nodes-rename -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes'
  $FW exec $RUN --proof nodes/nodes-rename -- curl -sS -X PATCH -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"name":"seedbox"}' '{nodes.home.url}/api/v1/nodes/{nodes.seedbox.nodeId}'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "seedbox actions" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("menuitem", { name: "Remove" })'
  $FW exec $RUN --proof nodes/nodes-remove -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-remove/confirm.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Remove seedbox?" }).getByRole("button", { name: "Cancel" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "home actions" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("menuitem", { name: "Remove" })'
  $FW exec $RUN --proof nodes/nodes-remove -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-remove/controller.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "home can'"'"'t be removed" }).getByRole("button", { name: "Close" })'
  ```

- **Open home.** Choose home's row. The URL ends `/nodes/<id>`, the page is headed `home` with the header line `Online` and a chip per Role, the tab `Overview` is current, the Overview lists Name, Key and Paired with no Connection, Version reads the version from `GET /api/v1/updates` without the `v` (`Development build` for a development build, with no Update row), and Data folder reads the manifest's `{nodes.home.dataDir}`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Nodes list" }).getByRole("link", { name: /^Online home / })'
  $FW exec $RUN --proof nodes/nodes-overview -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/nodes/nodes-overview/overview.aria.yml
  $FW exec $RUN --proof nodes/nodes-overview -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-overview/overview.png
  $FW exec $RUN --proof nodes/nodes-header -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-header/home-online.png
  ```

- **Read when home started.** `startedAt` ends `Z` and is the instant Running since shows. The Nodes run in the host's zone, so on a host outside UTC the page reads a different hour from the API's string.

  ```sh
  $FW exec $RUN --proof nodes/nodes-overview -- bash -c "curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system' | jq -r .startedAt"
  ```

- **Walk the sections.** Choose `Logs` in the page tabs named `home`. It becomes current.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "home" }).getByRole("link", { name: "Logs" })'
  $FW exec $RUN --proof nodes/nodes-sections -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/nodes/nodes-sections/logs.aria.yml
  ```

- **Read it over the API and the host CLI.** The API's `dataDir` and listeners equal the Overview's rows, and `slipstream version` prints the same commit as the API's `build`.

  ```sh
  $FW exec $RUN --proof nodes/nodes-system-api -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system'
  $FW exec $RUN --proof nodes/nodes-system-api -- {runDir}/bin/slipstream version
  ```

- **Save a port, then put it back.** Choose `Web and API`. `Port` reads the manifest's HTTP port. Enter 9000 and `Save`: the toast reads `Web and API settings saved` and the `Restart needed` callout `Restart to use port 9000` appears with `Restart now`. Over the API, 70000 answers 422 with `Between 1 and 65535.`. Save the manifest's port again over the API, and the callout goes.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "home" }).getByRole("link", { name: "Web and API" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Port", exact: true })' 9000
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Save" })'
  $FW exec $RUN --proof nodes/nodes-web-settings -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/nodes/nodes-web-settings/pending.aria.yml
  $FW exec $RUN --proof nodes/nodes-web-settings -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-web-settings/pending.png
  $FW exec $RUN --proof nodes/nodes-web-settings -- curl -sS -X PATCH -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"http.listen":70000}' '{nodes.home.url}/api/v1/nodes/{nodes.home.nodeId}/config'
  $FW exec $RUN --proof nodes/nodes-web-settings -- sh -c 'a={nodes.home.listeners.http}; curl -sS -X PATCH -H "X-Api-Key: {apiKey}" -H "Content-Type: application/json" -d "{\"http.listen\":${a##*:}}" "{nodes.home.url}/api/v1/nodes/{nodes.home.nodeId}/config"'
  ```

- **Read seedbox's Torrent client, refuse a folder, save a limit.** Choose seedbox in `Node`, then `Torrent client`. It leads with `Listening on <bound>. No peer from the internet has connected to port <port> yet, so it may not be reachable.` (the home Scenario has no internet peer). Enter `relative/folder` in `Downloads folder` and `Save`: the alert reads `Can't use this folder because it isn't a full path.` (422 `folder_unusable`). Reload, enter 5 in `Downloads at once` and `Save`: the toast reads `Torrent client settings saved`, and the API's `activeDownloads` reads 5.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto {nodes.home.browserUrl}/nodes/{nodes.seedbox.nodeId}/torrent-client
  $FW exec $RUN --proof nodes/nodes-torrent-client -- $PW cli -s={runId}-admin-desktop screenshot --full-page --filename={runDir}/proof/nodes/nodes-torrent-client/desktop.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Downloads folder" })' 'relative/folder'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("main").getByRole("button", { name: "Save" })'
  $FW exec $RUN --proof nodes/nodes-torrent-client -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/nodes/nodes-torrent-client/folder-refused.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto {nodes.home.browserUrl}/nodes/{nodes.seedbox.nodeId}/torrent-client
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Downloads at once" })' 5
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("main").getByRole("button", { name: "Save" })'
  $FW exec $RUN --proof nodes/nodes-torrent-client -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/download-clients/{nodes.seedbox.nodeId}/settings'
  ```

- **See it on phone.** In `{runId}-admin-phone`, choose `More`, then `Nodes`: the page is titled `Nodes` and opens on the Roster. Choose `Diagram`: the figure reads `data-takes-drags="false"`, and a tap on seedbox's tile opens the sheet `seedbox`; Escape closes it, and `List` goes back. Choose home's row: a pushed page headed `home` with the back link `Nodes`, listing the Node under `Node` and its sections under `Sections`. Choose `Logs`: it is a pushed page headed `Logs` with the back link `home`, and its filters sit behind `Filter`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("navigation", { name: "Tabs" }).getByRole("button", { name: "More" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("dialog", { name: "More" }).getByRole("button", { name: "Nodes" })'
  $FW exec $RUN --proof nodes/nodes-landing -- $PW cli -s={runId}-admin-phone screenshot --full-page --filename={runDir}/proof/nodes/nodes-landing/roster-phone.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("navigation", { name: "View" }).getByRole("link", { name: "Diagram" })'
  $FW exec $RUN --proof nodes/nodes-diagram -- $PW cli -s={runId}-admin-phone run-code "async page => { const drags = await page.getByRole('figure', { name: 'Diagram' }).getAttribute('data-takes-drags'); const b = await page.locator('[data-node=\"{nodes.seedbox.nodeId}\"] [data-item=\"tile.base\"]').boundingBox(); await page.mouse.click(b.x + b.width / 2, b.y + b.height / 2); await page.getByRole('dialog', { name: 'seedbox' }).waitFor({ timeout: 5000 }); await page.screenshot({ path: '{runDir}/proof/nodes/nodes-diagram/sheet-phone.png' }); return drags; }"
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone press Escape
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("navigation", { name: "View" }).getByRole("link", { name: "List" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("list", { name: "Nodes list" }).getByRole("link", { name: /^Online home / })'
  $FW exec $RUN --proof nodes/nodes-overview -- $PW cli -s={runId}-admin-phone screenshot --full-page --filename={runDir}/proof/nodes/nodes-overview/overview-phone.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("list", { name: "home" }).getByRole("link", { name: "Logs" })'
  $FW exec $RUN --proof nodes/nodes-sections -- $PW cli -s={runId}-admin-phone snapshot --filename={runDir}/proof/nodes/nodes-sections/logs-phone.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone click 'getByRole("button", { name: "Filter" })'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-phone screenshot --filename={runDir}/proof/nodes/nodes-logs-viewer/filter-phone.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone press Escape
  ```

- **Log at Debug.** Choose `Log settings`, then `Level` and `Debug`. The toast reads `Log settings saved`, `Reset to default` appears, and the API reads `debug` as both value and running.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "home" }).getByRole("link", { name: "Log settings" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("combobox", { name: "Level" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("option", { name: "Debug" })'
  $FW exec $RUN --proof nodes/nodes-log-settings -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-log-settings/debug.png
  $FW exec $RUN --proof nodes/nodes-log-settings -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/{nodes.home.nodeId}/config'
  ```

- **Watch a Debug line arrive, through Pause.** Choose `Logs`, then knock on the link port with bytes that aren't TLS: a row `link handshake failed` arrives with the `Debug` chip. Choose `Pause` and knock again: the status line reads `Paused, <n> new` and the list holds still. `Resume` shows the second row. Choosing a row expands its attributes with `Copy as JSON`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "home" }).getByRole("link", { name: "Logs" })'
  $FW exec $RUN -- bash -c 'a={nodes.home.listeners.link}; exec 3<>/dev/tcp/${a%:*}/${a##*:}; printf "not tls\r\n\r\n" >&3'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("list", { name: "Log" }).getByText("link handshake failed").waitFor({ timeout: 15000 }); }'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-logs-viewer/debug-line.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Pause" })'
  $FW exec $RUN -- bash -c 'a={nodes.home.listeners.link}; exec 3<>/dev/tcp/${a%:*}/${a##*:}; printf "not tls\r\n\r\n" >&3'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText(/^Paused, \d+ new$/).waitFor({ timeout: 15000 }); }'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Resume" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Log" }).getByRole("button", { name: /link handshake failed/ }).last()'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/nodes/nodes-logs-viewer/expanded.aria.yml
  ```

- **Search, filter, follow and clear.** Type `handshake` in `Search the log`: only the `link handshake failed` rows stay. Clear it and choose `Warn` in `Minimum level`: the Debug and Info rows go. Choose `Debug` again, knock 60 times, and scroll the list up: the status reads `Not following,` with `Jump to latest`. `Clear` empties the view, while the stream still serves every line.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("searchbox", { name: "Search the log" })' handshake
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-logs-viewer/search.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("searchbox", { name: "Search the log" })' ''
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("radiogroup", { name: "Minimum level" }).getByRole("radio", { name: "Warn" })'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-logs-viewer/min-warn.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("radiogroup", { name: "Minimum level" }).getByRole("radio", { name: "Debug" })'
  $FW exec $RUN -- bash -c 'a={nodes.home.listeners.link}; for i in $(seq 60); do exec 3<>/dev/tcp/${a%:*}/${a##*:}; printf "not tls\r\n\r\n" >&3; exec 3>&-; done'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.waitForTimeout(2000); await page.getByRole("list", { name: "Log" }).hover(); await page.mouse.wheel(0, -3000); await page.getByText(/Not following/).waitFor({ timeout: 10000 }); }'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Jump to latest" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Clear" })'
  $FW exec $RUN --proof nodes/nodes-logs-viewer -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-logs-viewer/cleared.png
  ```

- **Download the logs.** Choose `Download logs` and keep the download: the zip lists `slipstream.log`. The API's archive is the same zip.

  ```sh
  $FW exec $RUN --proof nodes/nodes-logs-download -- $PW cli -s={runId}-admin-desktop run-code 'async page => { const saved = page.waitForEvent("download"); await page.getByRole("button", { name: "Download logs" }).click(); await (await saved).saveAs("{runDir}/proof/nodes/nodes-logs-download/logs.zip"); }'
  $FW exec $RUN --proof nodes/nodes-logs-download -- unzip -l {runDir}/proof/nodes/nodes-logs-download/logs.zip
  $FW exec $RUN --proof nodes/nodes-logs-download -- curl -sS -o {runDir}/proof/nodes/nodes-logs-download/api.zip -w '%{{http_code} %{{content_type}\n' -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/{nodes.home.nodeId}/logs/archive'
  ```

- **Read who dialed.** seedbox dials home on the baseline, so its row reads `dial` `{"by":"node","controllerDials":[]}`. A `nodeAddress` printed by another Node answers 409 `node_key_mismatch`, and `{"addresses":[]}` answers 200 with the row unchanged.

  ```sh
  BOX=$($FW exec $RUN -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes' | jq -r '.nodes[] | select(.name == "seedbox") | .id')
  $FW exec $RUN --proof nodes/nodes-dial -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes'
  HOME_ADDR=$($FW exec $RUN -- {runDir}/bin/slipstream node-address --data-dir {nodes.home.dataDir})
  $FW exec $RUN --proof nodes/nodes-dial -- curl -sS -X PUT -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d "{\"nodeAddress\":\"$HOME_ADDR\"}" "{nodes.home.url}/api/v1/nodes/$BOX/dial"
  $FW exec $RUN --proof nodes/nodes-dial -- curl -sS -X PUT -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"addresses":[]}' "{nodes.home.url}/api/v1/nodes/$BOX/dial"
  ```

- **Read the topology and its traffic, then stop seedbox.** The topology reads both Nodes `online`, `Both Nodes are online.`, and the link up, dialed by seedbox, with an `rttMs`. seedbox's Beat moves bytes every 15 seconds, so within a minute the admin stream holds `nodes.traffic` samples with the link's rates, each run of moving samples ending in one at rest. Stop seedbox: the topology reads it `reconnecting` with `lastSeenAt`, the sentence `seedbox is reconnecting.`, and the link `down` with no `dialer`. Start it again after.

  ```sh
  $FW exec $RUN --proof nodes/nodes-topology -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/topology'
  $FW exec $RUN -- sleep 60
  $FW exec $RUN --proof nodes/nodes-traffic -- $RUN/bin/fakeworld sse list $RUN --as admin --event nodes.traffic
  $FW node stop $RUN seedbox
  $FW exec $RUN --proof nodes/nodes-topology -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/topology'
  $FW node start $RUN seedbox
  ```

- **Choose a Worker in the picker.** On `Logs`, choose `Node`, then `seedbox`: the URL keeps `/logs`, the heading reads `seedbox` and its lines stream through the Controller. Its Overview equals the per-Node API's facts.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("combobox", { name: "Node" })'
  $FW exec $RUN --proof nodes/nodes-picker -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("listbox")' --filename={runDir}/proof/nodes/nodes-picker/options.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("option", { name: /seedbox/ })'
  $FW exec $RUN --proof nodes/nodes-picker -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("heading", { name: "seedbox", level: 1 }).waitFor({ timeout: 10000 }); await page.getByRole("list", { name: "Log" }).getByRole("listitem").first().waitFor({ timeout: 15000 }); return page.url(); }'
  $FW exec $RUN --proof nodes/nodes-picker -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/{nodes.seedbox.nodeId}/system'
  ```

- **Restart the Worker.** The header's `Restart` asks `Restart seedbox?`; `Restart` shows `seedbox is restarting…` and the sections come back with a later `Running since`. The Worker is back in under a second, so click and wait in one step.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("banner").getByRole("button", { name: "Restart" })'
  $FW exec $RUN --proof nodes/nodes-restart -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("dialog", { name: "Restart seedbox?" }).getByRole("button", { name: "Restart" }).click(); await page.getByText("seedbox is restarting…").first().waitFor({ timeout: 15000 }); await page.screenshot({ path: "{runDir}/proof/nodes/nodes-restart/worker-restarting.png" }); }'
  $FW exec $RUN --proof nodes/nodes-restart -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/{nodes.seedbox.nodeId}/system'
  ```

- **Lock a key.** As the host operator, write `SLIPSTREAM_LOG_LEVEL=debug` to the seedbox's `.env`. `slipstream config set` exits 3 with `log.level: Set by SLIPSTREAM_LOG_LEVEL.`, the API answers 409, and after a reload seedbox's `Log settings` shows `Level` disabled with `Set by SLIPSTREAM_LOG_LEVEL`. Remove the file after.

  ```sh
  $FW exec $RUN --proof nodes/nodes-locked-key -- sh -c 'printf "SLIPSTREAM_LOG_LEVEL=debug\n" > {nodes.seedbox.dataDir}/.env'
  $FW exec $RUN --proof nodes/nodes-locked-key -- {runDir}/bin/slipstream config set --data-dir {nodes.seedbox.dataDir} log.level warn
  $FW exec $RUN --proof nodes/nodes-locked-key -- curl -sS -X PATCH -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"log.level":"warn"}' '{nodes.home.url}/api/v1/nodes/{nodes.seedbox.nodeId}/config'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "seedbox" }).getByRole("link", { name: "Log settings" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop reload
  $FW exec $RUN --proof nodes/nodes-locked-key -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText("Set by SLIPSTREAM_LOG_LEVEL").waitFor({ timeout: 15000 }); }'
  $FW exec $RUN --proof nodes/nodes-locked-key -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-locked-key/locked.png
  $FW exec $RUN --proof nodes/nodes-locked-key -- rm {nodes.seedbox.dataDir}/.env
  ```

- **Fail a download.** On seedbox's `Logs`, stall the Node link, then choose `Download logs`: the toast reads `Couldn't download the logs. The Node is offline.` Clear the fault after.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "seedbox" }).getByRole("link", { name: "Logs" })'
  $FW fault set $RUN hold-link link/home stall
  $FW exec $RUN --proof nodes/nodes-logs-download -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("button", { name: "Download logs" }).click(); await page.getByText(/^Couldn.t download the logs/).waitFor({ timeout: 90000 }); }'
  $FW fault clear $RUN hold-link
  ```

- **Take seedbox's port, then use the host CLI.** Stop seedbox and reload: its sections read `seedbox is offline. Its settings and logs show again when it reconnects.`, its Overview's System section reads `seedbox is offline. Its listeners show again when it reconnects.`, every section's header reads `Offline` with an amber lamp and `Last seen <age>` (`Reconnecting` in the minute after the stop), hovering `Offline` opens `It isn't connected to the Controller, and its work waits until it's back online.`, the phone's pushed Logs page heads its content with the same line and `Restart`, and its Roster row reads `Offline` or `Reconnecting` with `Last seen <age>`. Hold its HTTP port from a second shell for 150 seconds and start it: its Overview reads `Port <port> was taken, so SlipStream is on <next port>.` with `Change port`. Then `slipstream config set` and `unset` change seedbox's `log.level`, and once the holder exits `slipstream restart` brings it back on its own port.

  ```sh
  $FW node stop $RUN seedbox
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop reload
  $FW exec $RUN --proof nodes/nodes-picker -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText("seedbox is offline. Its settings and logs show again when it reconnects.").waitFor({ timeout: 30000 }); }'
  $FW exec $RUN --proof nodes/nodes-header -- $PW cli -s={runId}-admin-desktop run-code 'async page => { const offline = page.getByRole("button", { name: "Offline", exact: true }); await offline.waitFor({ timeout: 90000 }); await offline.hover(); await page.getByRole("dialog", { name: "Offline" }).waitFor(); await page.screenshot({ path: "{runDir}/proof/nodes/nodes-header/seedbox-offline.png" }); }'
  $FW exec $RUN -- $PW cli -s={runId}-admin-phone goto '{nodes.home.browserUrl}/nodes/{nodes.seedbox.nodeId}/logs'
  $FW exec $RUN --proof nodes/nodes-header -- $PW cli -s={runId}-admin-phone screenshot --filename={runDir}/proof/nodes/nodes-header/seedbox-offline-phone.png
  $FW exec $RUN --proof nodes/nodes-port-fallback -- timeout 150 python3 -c 'import socket,sys,time; h,p=sys.argv[1].rsplit(":",1); s=socket.socket(); s.bind((h,int(p))); s.listen(); time.sleep(150)' '{nodes.seedbox.listeners.http}'   # in a second shell
  $FW node start $RUN seedbox
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("navigation", { name: "seedbox" }).getByRole("link", { name: "Overview" })'
  $FW exec $RUN --proof nodes/nodes-port-fallback -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText(/was taken, so SlipStream is on/).waitFor({ timeout: 60000 }); }'
  $FW exec $RUN --proof nodes/nodes-port-fallback -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/{nodes.seedbox.nodeId}/system'
  $FW exec $RUN --proof nodes/nodes-cli -- {runDir}/bin/slipstream config set --data-dir {nodes.seedbox.dataDir} log.level debug
  $FW exec $RUN --proof nodes/nodes-cli -- {runDir}/bin/slipstream config unset --data-dir {nodes.seedbox.dataDir} log.level
  $FW exec $RUN --proof nodes/nodes-cli -- {runDir}/bin/slipstream restart --data-dir {nodes.seedbox.dataDir}   # after the holder exits
  $FW doctor $RUN
  ```

- **Move home to another port (last but one).** Choose `home` in the picker, then `Web and API`, enter 9000 and `Save`, then `Restart now` and `Restart`: the page reads `SlipStream is moving to port 9000`, and `Open SlipStream on port 9000` opens the same page on port 9000. The manifest follows the move.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Port", exact: true })' 9000
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Save" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Restart now" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Restart SlipStream?" }).getByRole("button", { name: "Restart" })'
  $FW exec $RUN --proof nodes/nodes-restart -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText("SlipStream is moving to port 9000").waitFor({ timeout: 90000 }); }'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Open SlipStream on port 9000" })'
  $FW exec $RUN --proof nodes/nodes-restart -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.waitForURL(/:9000\//, { timeout: 30000 }); return page.url(); }'
  $FW doctor $RUN
  ```

- **Restart from the account menu (last).** Choose `Account`, then `Restart SlipStream…`, then `Restart` in `Restart SlipStream?`. `Restarting SlipStream…` covers the page, the page reloads onto the same address, and the API's `startedAt` is later than before. The event log records `node.restarted` with the same PID on Linux and macOS.

  ```sh
  $FW exec $RUN --proof nodes/nodes-restart -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Account" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("menuitem", { name: "Restart SlipStream…" })'
  $FW exec $RUN --proof nodes/nodes-restart -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-restart/confirm.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Restart SlipStream?" }).getByRole("button", { name: "Restart" })'
  $FW exec $RUN --proof nodes/nodes-restart -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/nodes/nodes-restart/restarting.png
  $FW exec $RUN --proof nodes/nodes-restart -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.waitForEvent("load", { timeout: 90000 }); await page.getByRole("heading", { name: "home", level: 1 }).waitFor({ timeout: 30000 }); }'
  $FW exec $RUN --proof nodes/nodes-restart -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system'
  $FW doctor $RUN
  ```

- **Sign in at the Serving Worker and add a passkey (`serving` run).** Open a session at seedbox's address with Chromium's virtual authenticator, sign in with the Admin's email and PIN, and choose `Add a passkey` in `Sign in faster here with a passkey`: the page lands on `/library` at seedbox's address, and its `GET /api/v1/system` reports `{nodes.home.dataDir}`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop open --config={runDir}/browser/desktop/playwright-cli.json
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop goto '{nodes.seedbox.browserUrl}/'
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop run-code 'async page => { const cdp = await page.context().newCDPSession(page); await cdp.send("WebAuthn.enable"); await cdp.send("WebAuthn.addVirtualAuthenticator", { options: { protocol: "ctap2", transport: "internal", hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true } }); }'
  $FW exec $RUN --proof nodes/nodes-serving -- $PW cli -s={runId}-seedbox-desktop run-code 'async page => { await page.getByLabel("Email").fill("ada@example.test"); await page.getByRole("textbox", { name: "PIN", exact: true }).pressSequentially("2468"); const prompt = page.getByRole("dialog", { name: "Sign in faster here with a passkey" }); await prompt.getByRole("button", { name: "Add a passkey" }).click(); await prompt.waitFor({ state: "hidden" }); await page.getByRole("heading", { name: "Home", level: 1 }).waitFor(); return page.url(); }'
  $FW exec $RUN --proof nodes/nodes-serving -- $PW cli -s={runId}-seedbox-desktop screenshot --filename={runDir}/proof/nodes/nodes-serving/library.png
  $FW exec $RUN --proof nodes/nodes-serving -- $PW cli -s={runId}-seedbox-desktop run-code 'async page => (await page.evaluate(async () => (await fetch("/api/v1/system")).json())).dataDir'
  $FW exec $RUN --proof nodes/nodes-serving -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.seedbox.url}/api/v1/system'
  ```

- **Sign out, then in with the passkey.** Choose `Account`, `Sign out` and `Sign out` in `Sign out of this device?`: the sign-in page's passkey ceremony answers 200 at once and the page is back on Home at seedbox's address.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop click 'getByRole("button", { name: "Account" })'
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop click 'getByRole("menuitem", { name: "Sign out" })'
  $FW exec $RUN --proof nodes/nodes-serving -- $PW cli -s={runId}-seedbox-desktop run-code 'async page => { const asserted = page.waitForResponse((r) => r.request().method() === "POST" && /\/api\/v1\/passkeys\/assertion\/[^/]+$/u.test(new URL(r.url()).pathname)); await page.getByRole("dialog", { name: "Sign out of this device?" }).getByRole("button", { name: "Sign out" }).click(); const status = (await asserted).status(); await page.getByRole("heading", { name: "Home", level: 1 }).waitFor(); return [status, page.url()]; }'
  ```

- **Stop the Controller, then start it.** Stop home and reload: the page lands on `/serving` with the card's three lines, the API at seedbox's address answers 503, and `GET /api/v1/serving` names home, `since` and the Roles held. Start home: within a few seconds the card goes back to the Library.

  ```sh
  $FW node stop $RUN home
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop reload
  $FW exec $RUN --proof nodes/nodes-serving-unreachable -- $PW cli -s={runId}-seedbox-desktop run-code 'async page => { await page.waitForURL(/\/serving$/, { timeout: 15000 }); return await page.getByRole("main").innerText(); }'
  $FW exec $RUN --proof nodes/nodes-serving-unreachable -- $PW cli -s={runId}-seedbox-desktop snapshot --filename={runDir}/proof/nodes/nodes-serving-unreachable/card.aria.yml
  $FW exec $RUN --proof nodes/nodes-serving-unreachable -- $PW cli -s={runId}-seedbox-desktop screenshot --filename={runDir}/proof/nodes/nodes-serving-unreachable/card.png
  $FW exec $RUN --proof nodes/nodes-serving-unreachable -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.seedbox.url}/api/v1/system'
  $FW exec $RUN --proof nodes/nodes-serving-unreachable -- curl -sS '{nodes.seedbox.url}/api/v1/serving'
  $FW node start $RUN home
  $FW exec $RUN --proof nodes/nodes-serving-unreachable -- $PW cli -s={runId}-seedbox-desktop run-code 'async page => { await page.getByRole("heading", { name: "Home", level: 1 }).waitFor({ timeout: 30000 }); return page.url(); }'
  $FW exec $RUN -- $PW cli -s={runId}-seedbox-desktop close
  ```

## Gotchas

- A Worker chosen in the picker shows its own facts and settings through the Controller; an offline Worker's sections read `<name> is offline. Its settings and logs show again when it reconnects.`, all but the Overview, which still lists what the Controller knows and reads `<name> is offline. Its listeners show again when it reconnects.` under System. On the seedbox's own URL a Worker shows only the Worker page.
- Ports are drawn at launch, so compare the page with the manifest, never with a remembered value. fakeworld pins each listen key to the port it bound, so `Port` reads that port with `Reset to default`, and a saved or reset port moves the Node off the manifest's port at its next restart. Put the port back before any restart, and restart last.
- A choice such as `Level` saves as soon as it is chosen; a number field shows `Save` once it differs.
- Nothing logs at Debug on an idle `home`, so a recipe makes a Debug line itself: bytes that aren't TLS on the link port log `link handshake failed`.
- `fakeworld` starts each Node on port 0 and pins the bound port later, so `POST .../restart` can answer a `nextPort` equal to its `boundPort`; the page treats that as no move. A build before the bound-port fix shows `Restart to use port <port>` with `SlipStream listens on 0 until it restarts.` on every Node from launch.
- A Node's environment can't be set in a Fake world, so a locked key comes from the data dir's `.env`, an operator's hand edit. A `SLIPSTREAM_` variable in the CLI's own environment locks nothing on a running Node, which checks its own. An open page doesn't learn of a `.env` edit, so reload it.
- `link/home` is the one front every peer dials, so a link fault can't take `@seedbox`.
- `Open SlipStream on port <port>` is a button, not a link, and the page doesn't follow a move by itself.
- After a Worker restart, the page keeps reading `<name> is restarting…` through any later outage of that Worker until it reloads, so reload before checking the offline sentence.
- Port fallback needs the HTTP port held before a Node starts: stop seedbox, hold `{nodes.seedbox.listeners.http}` with another program, start seedbox, and read its Overview through the picker; free the port and restart seedbox after.
- A Serving Worker's address is its own origin: a session or a passkey made at `{nodes.home.browserUrl}` doesn't carry to `{nodes.seedbox.browserUrl}`, so `bin/sign-in.ts`, which signs in at the Controller, can't open a session there. Sign in through the page instead.
- The Diagram's drags and clicks need real pointer events: drive them with `run-code` and `page.mouse`, since `click` on a locator lands on the centre of a part's box, which for the link or a tile can be empty space. Hold Alt with `page.keyboard.down('Alt')` before `mouse.down()`. Under a dialog the Diagram takes no drag, so close one first.
- Relaying is held by one Node at a time and no Node holds it on the baseline, so give seedbox Relaying first, as in [roles.md](./roles.md)'s `roles-blocked`; an Alt-drag of seedbox's `relaying` chip onto home is then the red refusal. Every other drag between home and seedbox is green.
- The Fake world moves little traffic, a heartbeat every 15 seconds, so capsules and the piece board show at their trickle; wait up to a minute for a run of moving samples, or grab a release to see pieces.
- Over plain HTTP only a `.localhost` name can hold a passkey, so a Serving Worker reached by IP address offers none, as any Node does.
