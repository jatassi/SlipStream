# Updates

The Controller checks GitHub for new versions, verifies each release's manifest against the keys built into it, and installs a new version on itself and every paired Worker, automatically in the Maintenance window after the wait or at once with Update now. Each Node quiesces ("Finishing jobs"), swaps its files, restarts and runs its start-up check, and goes back to the version it had when the check fails. A Docker Node updates only by hand. Roll back returns every Node to the previous version and restores the Backup taken before the update, from Settings > Updates or `slipstream update rollback` on the host. In the Fake world every Node of an `update-*` Scenario runs release 9.0.0 from a program folder of its own under `$RUN/nodes/<name>/program`, and fake-releasefeed offers 9.0.1, signed with the harness key.

## Sub-features

- `check` the Update check task finds 9.0.1 at start and on Check now: Settings > Updates leads with `9.0.1 is available. It installs on <day> at 4:00 AM, 24 hours after it was published.`, every Node row reads `9.0.0 Update available: 9.0.1`, What's new lists 9.0.1's notes, and Details reads `Last check that worked` with its time (P-267).
- `settings` Install updates, Versions to install and the Maintenance window up front, and under Details the wait (disabled under Only tell me) and Check for updates every, each saved through `PATCH /api/v1/update-settings` and kept after a reload (P-269).
- `update-now` Update now opens `Update to 9.0.1?`, which installs on every Node except nas-docker and gives the image to pull on it, with the jobs it stops. Then home swaps its files, restarts on 9.0.1 and passes. The Nodes list reads home `9.0.1 Up to date`, seedbox moves through `Downloading 9.0.1`, `Finishing jobs` and `Restarting` to `9.0.1 Up to date` live, and nas-docker reads `Needs a manual update` with its `Image` field holding `ghcr.io/jatassi/slipstream:9.0.1`. The lead asks for nas-docker's manual update, and What's new still lists 9.0.1. History records one Update installed (P-266, P-268, P-182).
- `signed-with-key` Details shows `Signed with key` with the key id that verified the version running now, and shows none on 9.0.0, which no update installed (P-266).
- `cancel` Cancel update before the swap ends the run with nothing changed. During a rollback the button reads Cancel rollback. `POST /api/v1/updates/cancel` with no run answers 409 `not_updating`, and once the files are replaced 409 `too_late_to_cancel` (P-266).
- `rollback` Roll back opens `Roll back to 9.0.0?` with the Backup's time and what is lost, and stays disabled until `Type 9.0.0 to confirm` holds 9.0.0. Then the dialog becomes `Rolling back to 9.0.0` and stays open while home restarts on 9.0.0, restores the update Backup, signs everyone out and runs Reconciling. Once home answers again it lands on `/sign-in`. seedbox follows home down to `9.0.0 Update available: 9.0.1`. Roll back is gone afterwards, and the lead reads `9.0.1 is available. SlipStream won't install it automatically. Install it when you're ready.`: Update now still installs 9.0.1, which no window does (P-266).
- `rollback-unavailable` with the update Backup deleted, Roll back is disabled and described by `The Backup taken before the update to 9.0.1 was deleted. To keep Roll back available longer next time, raise Keep the newest Backups taken before updates, restores and Controller changes in Settings > Backups.` (P-266).
- `rollback-offline` `slipstream update rollback --version 9.0.0` on the stopped home prints the dialog's lines, writes the record and moves the files, and the next start finishes the restore on 9.0.0 (P-266).
- `fake-world` each `update-*` Scenario launches its Nodes on 9.0.0 from their program folders, with the install kind in the Nodes list's Details (`Linux, amd64, Linux archive`, and `Docker` for nas-docker) (P-263).
- `launch-run` a deb or rpm unit starts `slipstream launch run`, which adopts a newly installed package into `/var/lib/slipstream/bin` so a packaged install updates without root. The package smoke proves it in CI, not the Fake world (P-271).

## How to get to it (user POV)

- Desktop: Settings > Updates (System, after Notifications). The lead sentence, then Update now, Cancel update (Cancel rollback during a rollback), Roll back and Check now, the settings up front, Nodes, What's new and Details.
- Phone: Settings, then Updates in the System list. The same section, one column.
- Node page: each Node's Overview shows its version and update state, read from `GET /api/v1/updates`.
- API on the Controller (Admin): `GET /api/v1/updates`, `POST /api/v1/updates/check`, `GET /api/v1/updates/install/preview`, `POST /api/v1/updates/install` with `{version}`, `POST /api/v1/updates/cancel`, `POST /api/v1/updates/nodes/{node}/retry`, `GET /api/v1/updates/rollback/preview`, `POST /api/v1/updates/rollback` with `{version, typed}`, and `GET`/`PATCH /api/v1/update-settings`. `updates.changed` and `nodes.changed` on the live stream refresh the section.
- Host CLI: `slipstream update now --version 9.0.1` and `slipstream update rollback [--version 9.0.0]`, through the running Controller, or offline against its stopped data dir.

## Driving it with fakeworld, playwright cli, curl and the host CLI

Preconditions:

- An `update-everywhere` run (`--scenario update-everywhere`) for **Check**, **Update now** and **Roll back unavailable**, in that order, with the `{runId}-admin-desktop` and `{runId}-admin-phone` sessions.
- A separate `update-rollback` run for **Roll back** and **Offline rollback**. The first world's 9.0.1 is spent once installed.
- `fakeworld start` builds the 9.0.0 and 9.0.1 pair from the worktree on its first launch and caches it by commit and fingerprint, so the first launch after a change takes a few minutes.

Steps:

- **Check.** Open Settings > Updates. The check ran at start. Open Details for the last check and the empty key.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/updates'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("main").getByRole("button", { name: "Details" })'
  $FW exec $RUN --proof updates/check -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/updates/check/before.aria.yml
  $FW exec $RUN --proof updates/check -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/updates'
  ```

- **Update now.** Press Update now, then the dialog's Update now. Watch the Nodes list until seedbox reads `9.0.1 Up to date`, without reloading.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("main").getByRole("button", { name: "Update now" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Update to 9.0.1?" }).getByRole("button", { name: "Update now" })'
  $FW exec $RUN --proof updates/update-now -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/updates/update-now/after.aria.yml
  $FW exec $RUN --proof updates/update-now -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/updates'
  $FW exec $RUN --proof updates/cancel -- curl -sS -X POST -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/updates/cancel'
  $FW exec $RUN --proof updates/update-now -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/history?groups=updates'
  ```

- **Roll back unavailable.** The newest good Backup can't be deleted, so take a manual one first, then delete the `update` Backup and reload.

  ```sh
  $FW exec $RUN -- curl -sS -X POST -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/backups'
  $FW exec $RUN -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/backups'
  $FW exec $RUN -- curl -sS -X DELETE -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/backups/<update id>'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop reload
  $FW exec $RUN --proof updates/rollback-unavailable -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/updates/rollback-unavailable/after.aria.yml
  ```

- **Roll back.** On `update-rollback`, install 9.0.1 over the API and wait until both Nodes report it, then roll back in the browser and sign in again.

  ```sh
  $FW exec $RUN -- curl -sS -X POST -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' --data-binary '{"version":"9.0.1"}' '{nodes.home.url}/api/v1/updates/install'
  $FW exec $RUN --proof updates/rollback -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/updates/rollback/preview'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/updates'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("main").getByRole("button", { name: "Roll back" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Type 9.0.0 to confirm" })' 9.0.0
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Roll back to 9.0.0?" }).getByRole("button", { name: "Roll back" })'
  $FW exec $RUN -- bun web/harness/bin/sign-in.ts {runDir} admin desktop
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop state-load {runDir}/auth/admin-desktop.json
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/updates'
  $FW exec $RUN --proof updates/rollback -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/updates/rollback/after.aria.yml
  ```

- **Offline rollback.** In a fresh `update-rollback` run with 9.0.1 installed, stop home and roll it back from its program folder, then start it.

  ```sh
  $FW node stop $RUN home
  $FW exec $RUN --proof updates/rollback-offline -- {runDir}/nodes/home/program/slipstream update rollback --data-dir {nodes.home.dataDir} --version 9.0.0
  $FW node start $RUN home
  ```

## Gotchas

- The rollback replaces the API key, so `{apiKey}` reads 401 after it. Read state through the browser after signing in again, or copy the new key from Settings > API key.
- An `update-*` world runs the pair `fakeworld start` built, not `dist/slipstream`. Doctor's build check still reads the worktree, so rebuild with `release build` after a change for the pair to rebuild too.
- 9.0.1 was published an hour before launch, inside the 24-hour wait, so only Update now installs it during a run.
- The host command refuses a `SLIPSTREAM_*` variable it doesn't know, such as a metadata key or `SLIPSTREAM_NATIVE_TOOLS` your shell exports. Run it under `env -u <name>` for each.
- `launch-run` needs a deb or rpm install, which the Fake world doesn't make. Report it as proved by CI's package smoke.
