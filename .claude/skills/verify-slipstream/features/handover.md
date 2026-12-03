# Make another Node the Controller

An Admin makes a Worker the Controller. The dialog leads with whether the Worker is ready, names each Node the change continues without, and says what the change costs before the confirm, which re-confirms the Admin. The Controller then pauses, backs up the library, copies it to the Worker under a one-time passphrase and restarts as a Worker of it, while torrents keep seeding and its address keeps working. A browser on the old Controller's address shows the steps on the moving page until the change is over, then comes back to the new Controller's app. Every other Worker follows the new Controller at its next connection, and the Nodes lead names the Workers still to connect. Cancel puts everything back until the library is copied; after that either machine may finish the change without the other once it has waited `timings.handover.abandon_after`, on the Admin's typed word that the other is off.

## Sub-features

- `handover-dialog` nas's Overview reads `nas gets the library and becomes the Controller. home becomes a Worker and keeps its Roles.` with `Make this the Controller…`, and the row menu of a live Worker has the same item. On home's Overview, `Make another Node the Controller…` opens a picker of the connected Workers. The dialog `Make nas the Controller?` leads with `nas is ready to become the Controller.` and the pause estimate, tells `late is offline. It connects to nas when it's back, as long as home is running.` with late stopped, and lists every passing check under `What SlipStream checked`. `GET /api/v1/nodes/{id}/handover/preview` answers `case` `ready`, `asks` empty and `tells.offline` `["late"]` (P-371).
- `handover-asks` a Worker that can't connect to nas, or a Node still following an earlier change, is an ask: its `Continue without <name>` checkbox must be ticked before `Make nas the Controller` enables, and a start without it answers 409 `handover_refused` with reason `unanswered` (P-371).
- `handover-refusals` the preview refuses with one reason and the dialog shows only Close: nas offline, on another version, short of space, or a restore, update, wipe or Reconciling running. A second start while one runs answers 409 `lifecycle_busy` (P-371).
- `handover-reconfirm` past the re-confirm window, `Make nas the Controller` opens `Confirm it's you`; the PIN sends the same start again, which answers 202 `{id}`. The API key gets 403 `needs_account` (P-371).
- `handover-progress` the tab moves to `/moving?from=<page>`, titled `SlipStream is restarting`, where an Admin sees the five steps `Pausing changes`, `Backing up the library`, `Copying the library to nas`, `Starting nas as the Controller` and `Restarting home as a Worker`, the progress bar `Copying the library to nas` with its bytes while it copies, and Cancel until the copy is done. `GET /api/v1/status` answers 200 with `handover` `{side: "sender", stage, peer: "nas", until}`, and every other API op 503 `controller_moving` with `Retry-After` (P-371).
- `handover-cancel` Cancel before the copy is done answers 202, home restarts as the Controller with nas its Worker, `GET /api/v1/history` lists `Controller change didn't finish` with reason `canceled`, and nas holds no `.restore` file. At `committed` or later Cancel answers 409 `handover_committed` (P-371).
- `handover-after` the tab comes back to the page it was on, or to Home, on nas's app at home's address, still signed in. `GET /api/v1/nodes` lists nas `self` and home a Worker, nas's History lists `Controller changed`, home's tray reads `Worker of nas`, and home's data dir holds no `library.db`, `library.key`, `backup.key` or `backups.json` (P-371).
- `handover-following` seedbox and edge follow nas at their next connection. With late stopped the Nodes lead reads `nas is the Controller. 3 of 4 Workers have connected to it. Keep home running until late connects.`, and once late starts and follows through home the lead's following clause is gone (P-371).
- `handover-abandon` with nas stopped after the copy, home's progress view offers `Make home the Controller again…` after `abandon_after` (2 minutes in `handover`), which stays disabled until `Type "nas is off" to confirm` holds `nas is off`; home restarts as the Controller and records `Controller change didn't finish` with reason `abandoned`. A wrong typed text answers 422 `typed_mismatch`, and an Abandon before the offer 409 `handover_not_abandonable` (P-371).
- `handover-time-zone` when nas's clock is on another time zone, the dialog asks which time zone schedules use, with `Use nas's clock` first in `Search the time zones`, and the answer lands in Settings > Nodes `Time zone` on nas (P-371).

## How to get to it (user POV)

- Desktop: Nodes > a live Worker's row menu > `Make this the Controller…`, or the Worker's Overview > Controller > `Make this the Controller…`; the Controller's Overview > `Make another Node the Controller…` and its picker; the Controller's Remove refusal > `Choose a Node…`.
- Phone: Nodes > List > the Worker's row > Overview > `Make this the Controller…`. The dialog opens as a sheet.
- During the change: any page on home's address opens `/moving`. An Admin sees the steps and Cancel, a Member or a signed-out browser the sentence `SlipStream is restarting on another machine. This page reloads when it's back, in about 2 minutes.`
- API (Admin, a re-confirmed session for the writes): `GET /api/v1/nodes/{id}/handover/preview`, `POST /api/v1/nodes/{id}/handover` with `{continueWithout, timeZone}`, `GET /api/v1/handover`, `POST /api/v1/handover/cancel`, `POST /api/v1/handover/abandon` with `{typed}`. `GET /api/v1/status` carries `handover` on either machine.

## Driving it with fakeworld and playwright cli

Preconditions:

- A `handover` run with doctor passing, its Admin session open on home as in the skill's Drive. Each change needs a fresh run: **The change** and **Cancel** can't share one, and **Abandon** wants its own.
- late stopped before the preview, so the tell and the lead have a Node to name: `$FW node stop $RUN late`.
- For the reconfirm, shorten the window and wait past it: `PATCH /api/v1/identity/settings` with `{"reconfirmWindow": 60}`, then a minute.

Steps:

- **The dialog.** Open nas's Overview and the dialog, then read the preview.

  ```sh
  $FW exec $RUN -- curl -sS -X PATCH -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"reconfirmWindow":60}' '{nodes.home.url}/api/v1/identity/settings'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto {nodes.home.browserUrl}/nodes?view=roster
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Nodes list" }).getByRole("link", { name: /^Online nas / })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Make this the Controller…" })'
  $FW exec $RUN --proof handover/handover-dialog -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/handover/handover-dialog/dialog.aria.yml
  $FW exec $RUN --proof handover/handover-dialog -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/<nas id>/handover/preview'
  ```

- **The change.** After the window lapses, confirm, enter the PIN, and screenshot `/moving`. To hold the steps on screen, stall the link both ways, then clear it.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog").getByRole("button", { name: "Make nas the Controller" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("dialog", { name: "Confirm it'"'"'s you" }).getByRole("textbox", { name: "PIN", exact: true })' 2468
  $FW fault set $RUN hold-home link/home stall
  $FW fault set $RUN hold-nas link/nas stall
  $FW exec $RUN --proof handover/handover-progress -- curl -sS '{nodes.home.url}/api/v1/status'
  $FW exec $RUN --proof handover/handover-progress -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/handover/handover-progress/moving.png
  $FW fault clear $RUN hold-home
  $FW fault clear $RUN hold-nas
  ```

- **After.** Read both machines and the lead, then start late.

  ```sh
  $FW exec $RUN --proof handover/handover-after -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.nas.url}/api/v1/nodes'
  $FW exec $RUN --proof handover/handover-after -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.nas.url}/api/v1/history'
  $FW exec $RUN --proof handover/handover-after -- ls {nodes.home.dataDir}
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto {nodes.home.browserUrl}/nodes
  $FW exec $RUN --proof handover/handover-following -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/handover/handover-following/lead.aria.yml
  $FW node start $RUN late
  ```

- **Cancel.** On a fresh run, set both stalls once the tab is on `/moving`, so the copy waits, click Cancel, and clear both faults right after the click so home's Discard reaches nas.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("main").getByRole("button", { name: "Cancel" })'
  $FW exec $RUN --proof handover/handover-cancel -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes'
  ```

- **Abandon.** On a fresh run, start the change and stop nas once `GET /api/v1/handover` on home reads `committed`, wait 2 minutes, then click `Make home the Controller again…` and type `nas is off`.

## Gotchas

- The preview and the start each time four 1 MiB Checks through nas when the pair has no Transfer rate yet, so a throttle or stall on `link/home` or `link/nas` before the start slows or refuses the start itself. Set link faults only once the tab is on `/moving`.
- A throttle on one link front didn't slow the copy in the build that wrote this file, so hold the change with a stall on both fronts.
- The `handover` library copies about 74 KB, so the change takes seconds. Stall the link to read the steps.
- `world.api` and `{apiKey}` reach home's own listener: once home is a Worker they answer through nas only while home serves, and refuse connections while it restarts.
- A tab on home's address can land on its own Worker page for a moment after the change, until home's Serving reaches nas; the page then opens Home on nas's app.
- seedbox and edge follow at their next dial, so the lead counts fewer Workers for a few seconds after nas starts.
- A session made on the paused home doesn't travel to nas: that browser signs in again after the change.
