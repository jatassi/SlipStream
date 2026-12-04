# Adjusted after download

A Target's `After download` choices adjust each file a Grab downloads for it: a container, dropping audio in other languages and commentary, an added stereo track, an added 5.1 Dolby Digital track and converting Dolby Vision Profile 7 to Profile 8.1. Each adjustment is a Conversion with action `adjust` on a Node with the Converting Role. It reads the library file, writes a new one with the real tools (ffmpeg, and dovi_tool and mkvmerge for Profile 7), waits while a Media Server plays the original, and swaps the adjusted file into the library while the torrent's own file keeps its bytes and seeds. Changing the choices on a Target with files asks which Works to adjust again. The `adjust` Scenario's 2160p HDR Target adjusts to MP4, drops other languages and commentary and adds a stereo track. Its Heat remux has English TrueHD 5.1, French AC-3, German DTS, a Director's Commentary and an untagged track, so it stays MKV and gains a stereo track. Living room Plex runs on home.

## Sub-features

- `adjust-landing` a Grab of Heat imports by hard link and is adjusted on its own. `GET /api/v1/works/{id}/files` reads the 2160p HDR file with `adjusted.did` `droppedCommentary` 1, `added` `["stereo"]` and `stays` `["truehd","dts"]`, and an AAC 2-channel English track titled `Stereo, added by SlipStream` that isn't default. The History entry for the Grab's Import reads `placedBy` `link`, `fs match` finds the download's file byte for byte the release, and `GET /api/v1/torrents` reads it `seeding` (P-367).
- `adjust-target-editor` the Target editor's `After download` region has the lead sentence, the `Container` choice, the five switches with their help and `Details`. TrueHD, DTS, AAC, Dolby Digital, Dolby Vision Profile 7 and the enhancement layer are defined terms (buttons).
- `adjust-install-prompt` with the `Convert Dolby Vision Profile 7 to Profile 8.1` switch on and no converting Node that has proved it, a Node that lacks MKVToolNix gets an install prompt under the switch that names the Node and its OS's install step. The target's `stepsView` reads `mkvmergeMissing` and `dolbyVision7Proved`. In a Fake world every Node finds mkvmerge, so a live run proves the other branch: no prompt, and once the choice is saved the Node's `adjust_dv7` test run passes and `stepsView.dolbyVision7Proved` reads true. `web/src/targets/steps-section.test.tsx` proves the prompt itself.
- `adjust-dialog` saving a changed choice on a Target with adjusted files opens `Adjust existing Works in 2160p HDR` with the steps `Cost` and `Works`. The cost names the time, the space and the Node. The works step has `Adjust all`, `Choose Works` and `Adjust none` and a restating status, and its button reads `Save and adjust 1 Work`.
- `adjust-grab-stop` while the adjustment runs or waits, the Grab's row on Activity › Jobs reads Stage `Adjusting` with a track named `Heat is Available. Its file is being adjusted.`, and `GET /api/v1/grabs` reads its `conversion.stage`. The Conversions tab row reads `Adjusting the 2160p HDR file on home` with the play wait, and `GET /api/v1/conversions` reads `action` `adjust` with `wait.code` `playing`.
- `adjust-work-page` the Work page's Files row for the adjusted file reads `Adjusted after download:` with what changed, says which tracks keep it MKV, and while an adjustment is open reads `Adjusting this file on home.`. Its Details' Import method reads `SlipStream adjusted the downloaded file.`.
- `adjust-again` after `plex-stop` the second adjustment lands. The file reads `added` `["stereo","ac3"]` with one track titled `5.1 Dolby Digital, added by SlipStream` and the stereo track not doubled, the download's file still matches the release, the torrent still seeds, and the Grab's Stage reads `Imported` again.
- `adjust-node` Node › Converting › `Test runs` lists `Adjusting downloaded files` and, once a Target turns on the Profile 7 choice, `Dolby Vision Profile 7 to Profile 8.1`. `GET /api/v1/nodes/{id}/converting` reads proofs with `step` `adjust` and `adjust_dv7`. A Node whose Profile 7 test run reports `mkvmerge_missing` shows a `MKVToolNix missing` callout with the same install step.

## How to get to it (user POV)

- Desktop shell: `Settings`, `Targets`, a Target's `After download` section at `/settings/targets/<id>`; `Activity`, the `Jobs` table's Stage column at `/activity`; the `Conversions` tab at `/activity/conversions`; a Work page's `Files` at `/works/<id>`; a Node's `Converting` tab at `/nodes/<id>/converting`.
- Phone shell: the same pages through `Activity` and `More`. The Jobs row shows the track under the Stage word, and the Files row stacks its lines.
- API (Admin): `GET /api/v1/targets/{id}` (`steps`, `stepsVersion`, `stepsView`), `PUT /api/v1/targets/{id}` with `steps`, `GET /api/v1/works/{id}/files` (`adjusted`, `adjust`), `POST /api/v1/files/{fileId}/adjust`, `GET /api/v1/grabs` (`conversion`), `GET /api/v1/conversions` (`action`, `wait.code`), `GET /api/v1/nodes/{id}/converting` (`proofs[].step`), `GET /api/v1/history/{id}?zone=UTC` (`files[].placedBy`).
- Host CLI: none.

## Driving it with fakeworld and playwright cli

Preconditions:

- An `adjust` run launched and doctor passing, with `RUN`, `FW` and `PW` set as in the skill's Launch, and `{runId}-admin-desktop` and `{runId}-admin-phone` signed in.

Steps:

- **The curl walk: grab and land.** Add Heat (9000301) and search it. Then read the Work's files until the 2160p HDR file's `adjusted` isn't null, which takes about 10 seconds.

  ```sh
  $FW exec $RUN --proof adjust/adjust-landing -- curl -sS -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -X POST '{nodes.home.url}/api/v1/works' -d '{"contentType":"movie","key":"9000301","preset":"all"}'
  $FW exec $RUN --proof adjust/adjust-landing -- curl -sS -H 'X-Api-Key: {apiKey}' -X POST '{nodes.home.url}/api/v1/works/<work id>/search'
  $FW exec $RUN --proof adjust/adjust-landing -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/works/<work id>/files'
  $FW exec $RUN --proof adjust/adjust-landing -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/torrents'
  $FW exec $RUN --proof adjust/adjust-landing -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/history'
  $FW exec $RUN --proof adjust/adjust-landing -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/history/<Import entry id>?zone=UTC'
  $FW fs match $RUN "<home dataDir>/downloads/Movies/<info hash>/Heat.1995.2160p.UHD.BluRay.REMUX.HEVC.TrueHD.5.1-FKW.mkv" --release Heat.1995.2160p.UHD.BluRay.REMUX.HEVC.TrueHD.5.1-FKW
  $FW fs stat $RUN "<mediaDir>/movies/Heat (1995)/Heat (1995) - 2160p HDR.mkv"
  ```

  The History list has three `imported` entries. The one whose `links.grab` is set is the Grab's Import (`placedBy` `link`). `Adjusted Heat (1995) - 2160p HDR.mkv after download` is the swap. The library file has 1 link, since the adjusted file replaced the hard link.

- **Work page.** Open the Work, wait for the `Files` heading, and snapshot and screenshot on both shells.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/works/<work id>'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("heading", { name: "Files" }).first().waitFor({ timeout: 30000 }); }'
  ```

- **Editor.** Open 2160p HDR's editor and scroll to the region.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/targets/<2160p HDR id>'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop run-code 'async page => { const s = page.getByRole("region", { name: "After download" }); await s.waitFor({ timeout: 30000 }); await s.scrollIntoViewIfNeeded(); }'
  ```

- **Hold the swap with a play.** Living room Plex lists Heat only after SlipStream's refresh, so wait for a `plex-items` record, then play the library file. The answer's `result.session` is what `plex-stop` takes.

  ```sh
  $FW plex-items list $RUN
  $FW cue $RUN plex-play '{"path":"/media/movies/Heat (1995)/Heat (1995) - 2160p HDR.mkv","user":"plex-admin","player":"Office PC","playerKey":"office-pc","video":"direct","audio":"direct","subtitles":"none"}'
  ```

- **Turn a choice on and confirm.** Back on the editor, turn on the 5.1 Dolby Digital track and save. Then walk the dialog.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("switch", { name: "Add a 5.1 Dolby Digital track" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Save", exact: true })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog").getByRole("button", { name: "Next" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog").getByRole("button", { name: /^Save and adjust 1 / })'
  ```

- **The lit Conversion stop.** On both shells, open Activity and wait for the track. Then read the Grab and the Conversion.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/activity'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("img", { name: "Heat is Available. Its file is being adjusted." }).waitFor({ timeout: 60000 }); }'
  $FW exec $RUN --proof adjust/adjust-grab-stop -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/grabs'
  $FW exec $RUN --proof adjust/adjust-grab-stop -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/conversions'
  ```

  Open `/activity/conversions` for the row and `/works/<work id>` for `Adjusting this file on home.`.

- **Land it again.** Stop the play, then read the files until `added` reads `["stereo","ac3"]`, which takes about 30 seconds. Run `fs match` on the download again and read `/api/v1/torrents`.

  ```sh
  $FW cue $RUN plex-stop '{"session":"<session>"}'
  $FW exec $RUN --proof adjust/adjust-again -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/works/<work id>/files'
  ```

- **Profile 7 and the install prompt.** On the editor, turn on `Convert Dolby Vision Profile 7 to Profile 8.1`. No install prompt shows, since home finds mkvmerge. Save, and in the dialog pick `Next`, `Adjust none`, `Save`. Then read the Node's proofs and the Target's view.

  ```sh
  $FW exec $RUN --proof adjust/adjust-install-prompt -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/nodes/<home id>/converting'
  $FW exec $RUN --proof adjust/adjust-install-prompt -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/targets/<2160p HDR id>'
  ```

- **Node.** Open `/nodes/<home id>/converting` and press `Test runs`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Test runs", exact: true })'
  ```

## Gotchas

- The adjustment of the 6-second clip takes about 2 seconds, so the lit Conversion stop is visible only while a play holds the swap. Without the play, read the Grab's `conversion` instead.
- A `plex-play` before Living room Plex's refresh answers `no item`. Wait for a `plex-items` record first.
- No Fake world Node can lack mkvmerge: Nodes inherit the world's `PATH`, and this box and CI install MKVToolNix. The install prompt and the `MKVToolNix missing` callout are proved at component level, in `web/src/targets/steps-section.test.tsx` and `web/src/conversions/install-mkvtoolnix.test.tsx`.
- The Target isn't tied to a content type, so the dialog says `Works`, not `Movies`.
- Saving a changed choice raises the choices' version, so every adjusted file reads `older` and the dialog opens again. Pick `Adjust none` to save without adjusting.
- Making the 720p mobile file from the adjusted file waits while the 2160p HDR file's adjustment is open, so a `make` row can sit beside the `adjust` row.
