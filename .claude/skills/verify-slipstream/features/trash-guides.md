# TRaSH Guides

An Admin starts Targets from TRaSH Guides' quality profiles and keeps them current. Settings > Targets and Profiles > TRaSH Guides leads with one sentence on where the library stands and its one action, lists the tracked Targets, Custom Formats and file names with their `Changed here` counts, adds a Target from any quality profile, sets TRaSH Guides' file names, and opens the review sheet for changes from TRaSH Guides that wait for the Admin. The Custom Formats list and each editor mark what came from TRaSH Guides. First setup's TRaSH Guides step is in [First setup](./first-run.md).

## Sub-features

- `trash-lead` the section's tray `TRaSH Guides` reads `Nothing here comes from TRaSH Guides yet.` with `Add a Target from TRaSH Guides` before anything is tracked, `Your Custom Formats and Targets follow TRaSH Guides as of <Mon D>.`, such as `as of Nov 27`, once something is, with `, apart from N changes you made` after edits, `SlipStream needs to reach GitHub once to read TRaSH Guides as of <Mon D>.` with `Check now` while this server lacks the snapshot the library follows, `N changes from TRaSH Guides need your review.` with `Review the changes` while Reviews wait, and `SlipStream hasn't been able to check TRaSH Guides since <when>. <cause>` with `Check now` after a failed download. `Last update` shows the latest `TRaSH Guides changes applied` History entry, `New Custom Formats` lists each Target's new choices, and `Checks` holds `Changes from TRaSH Guides` (`Apply automatically`, `Let me review first` or `Don't check`), `TRaSH Guides check runs every` and `Check now` (P-349).
- `trash-tracked` the `Targets`, `Custom Formats` and `File names` trays list each tracked thing by name with its app, `N changed here` and `N waiting for your review`, a Target or format linking to its editor, and a menu with `Reset to TRaSH Guides…` (once changed) and `Keep as my own`; `Details` holds the commit, its date, the last check, each thing's trash_id and a Target's `Score set` with its hover (P-349).
- `trash-add-target` `Add a Target from TRaSH Guides` opens a dialog with `Kind of media`, `Quality profile` (the recommended one marked `Recommended`), the plain sentence, what the tiers can't refuse, `Target name`, `Add these Custom Formats too` with TRaSH Guides' default groups and formats ticked, and `Download it first in` with every Profile unticked. A quality profile already tracked reads `It's already the Target <name>.` with `Open it`. `Add` saves through the Impact sheet and the Target joins the `Targets` tray (P-349).
- `trash-file-names` `Use TRaSH Guides' file names` in the `File names` tray and on each Naming card opens a dialog with `Names for` (`Match my Media Servers`, `TRaSH Guides' standard names`, `Plex`, `Jellyfin`, `Emby`); `Preview` saves through the Impact sheet, and each written template joins the `File names` tray by its Naming label, such as `Movie file` (P-349).
- `trash-marks` a tracked Custom Format's row in Settings > Custom Formats carries `From TRaSH Guides`, `Changed here` once edited, its app where both apps have its name, and `Keep as my own` in its menu. A tracked Target's or format's editor leads with `From TRaSH Guides`, `Changed here: <fields>`, a Target's conflict-set warning, `Reset to TRaSH Guides…` and `Keep as my own`. The Target editor's score list names the app beside a format both apps have (P-349).
- `trash-review` the review sheet `Changes from TRaSH Guides` shows each waiting field with `Yours` and `TRaSH Guides`, `Conflict` with its hover for a field changed in both, and the choices `Keep yours` and `Use TRaSH Guides`, or `Apply` and `Skip` for a held change, or `Delete` and `Keep as my own` for a thing TRaSH Guides removed. `Apply all` picks Apply for every held change, and `Save N choices` saves them with one Impact (P-349).

## How to get to it (user POV)

- Desktop shell: the sidebar's `Settings`, then `TRaSH Guides` under Targets and Profiles, `/settings/trash-guides`. The Naming section's cards hold `Use TRaSH Guides' file names` for Movies and TV. A tracked Target's editor is `/settings/targets/<id>` and a format's `/settings/custom-formats/<id>`.
- Phone shell: `More`, then `Settings`, then `TRaSH Guides`; the dialogs and the review sheet open as bottom sheets.
- API (Admin): `GET /api/v1/trash-guides`, `GET /api/v1/trash-guides/quality-profiles?app=radarr|sonarr`, `POST /api/v1/trash-guides/targets`, `POST /api/v1/trash-guides/file-names`, `POST /api/v1/trash-guides/first-run`, `GET` and `POST /api/v1/trash-guides/reviews`, `GET /api/v1/trash-guides/tracking`, `DELETE /api/v1/trash-guides/tracking/{id}`. Saves take the Impact's `preview`, `unwanted` and `confirm` query.

## Driving it with fakeworld, playwright cli and curl

Preconditions:

- A `first-run` run taken through first setup with the recommended rows of [First setup](./first-run.md)'s TRaSH Guides step, then `Go to Home`, so `{runId}-admin-desktop` is signed in as Grace Hopper and the Targets `1080p` and `WEB-1080p` are tracked.
- fake-trash serves snapshot A until the `trash-next` cue, then snapshot B, whose edits are listed in `cmd/arr-sync/trashnext.go`.

Steps:

- **Read the section.** The lead reads `Your Custom Formats and Targets follow TRaSH Guides as of <Mon D>.`, `Targets` lists `1080p` (Radarr) and `WEB-1080p` (Sonarr), and `Custom Formats` lists every format they brought.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/trash-guides'
  $FW exec $RUN --proof trash-guides/trash-lead -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/trash-guides/trash-lead/section.aria.yml
  $FW exec $RUN --proof trash-guides/trash-tracked -- curl -sS '{nodes.home.url}/api/v1/trash-guides/tracking'
  ```

- **Add a Target.** Open `Add a Target from TRaSH Guides`, pick `UHD Bluray + WEB` and `Add`. The toast reads `Added the Target 2160p.` and `Targets` holds three rows.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Add a Target from TRaSH Guides" }).first()'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog").getByRole("combobox", { name: "Quality profile" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("option", { name: "UHD Bluray + WEB" })'
  $FW exec $RUN --proof trash-guides/trash-add-target -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/trash-guides/trash-add-target/dialog.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog").getByRole("button", { name: "Add", exact: true })'
  ```

- **Set the file names.** `Use TRaSH Guides' file names`, then `Preview`. With no files nothing is renamed, the toast reads `Movies now uses TRaSH Guides' file names.` and `File names` lists `Movie file` and `Movie folder`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: /^Use TRaSH Guides. file names$/ })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Preview" })'
  $FW exec $RUN --proof trash-guides/trash-file-names -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("region", { name: "File names" })' --filename={runDir}/proof/trash-guides/trash-file-names/tray.aria.yml
  ```

- **Make a Conflict and review it.** Score `HD Bluray Tier 01` 1700 at `1080p` in its editor (snapshot A scores it 1800), play `trash-next` (B scores it 1850) and run the check. The lead then reads `1 change from TRaSH Guides needs your review.`; `Review the changes` opens the sheet, whose `1080p` section shows `Score for HD Bluray Tier 01` with `Conflict`, `Yours` 1700 and `TRaSH Guides` 1850. `Use TRaSH Guides` and `Save 1 choice` set it to 1850.

  ```sh
  $FW cue $RUN trash-next '{}'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/trash-guides/check", { method: "POST" }).then((r) => r.status)'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Review the changes" })'
  $FW exec $RUN --proof trash-guides/trash-review -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("dialog", { name: "Changes from TRaSH Guides" })' --filename={runDir}/proof/trash-guides/trash-review/sheet.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("region", { name: "1080p" }).getByRole("radio", { name: "Use TRaSH Guides" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Save 1 choice" })'
  ```

- **Read the marks.** Settings > Custom Formats shows `From TRaSH Guides` on each tracked row, and `AMZN` twice, once with `Radarr` and once with `Sonarr`. The `1080p` editor leads with `From TRaSH Guides` and `Keep as my own`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/custom-formats'
  $FW exec $RUN --proof trash-guides/trash-marks -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("table", { name: "Custom Formats" })' --filename={runDir}/proof/trash-guides/trash-marks/formats.aria.yml
  ```

## Gotchas

- The check runs through its endpoint, its task `trash-check`, or first setup's `Continue`; until it runs after `trash-next`, nothing waits for review and the lead keeps its follows sentence.
- Adding a Target with no Profile ticked changes no Work, so the Impact sheet commits without showing; tick a Profile on a run with Works to see it.
