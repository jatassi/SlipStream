# Requests

A Member requests a Work, or some of its seasons and episodes, from the portal. A Request within the Member's weekly limit is approved at once and searches; any other waits Pending for an Admin. The Admin's Requests queue lists Pending, In progress, Available and Denied with counts, opens the approval sheet to approve with a trim, approve and search by hand on the Work page, or deny with a reason, and approves, denies or deletes several at once from the bulk bar with one toast for the batch. Each Request's stage is derived from the Work tree, so it moves to Searching, Downloading, Processing and Available as files land, and reads Delayed when nothing arrives in time. A Member's auto-approve and limits sit on their Account page and in a Signup link's form, the defaults in Settings > Requests, and Home's Needs you counts the Pending and Delayed Requests.

## Sub-features

- `requests-scenario` the `requests` Scenario launches with four Pending Requests (Lin's seasons 1 and 2 of `Harbor Nights` with a note and `Long Division`, Noor's season 3 of `The Lantern Keepers` with its new episodes and `The Salt Road`) and Sam's three, approved automatically: `The Quiet Orchard`, Available once its Release imports, `Meadowlark`, Delayed once its third rar-only Grab fails, and the specials and seasons 1 and 2 of `The Lantern Keepers`, In progress while the specials' pack stalls (P-308).
- `requests-member-request` a Member's `POST /api/v1/account/requests` answers 201 within the limit with the Request approved, Pending past it or with auto-approve off, 409 `already_available` for a Work whose file is Kept, and 409 `already_requested` with the Requests to follow for a Request another active Request covers (P-296, P-308).
- `requests-member-stream` a Member's own stream carries `requests.my-changed` for their Requests, read with `sse capture --as <email>`.
- `requests-queue` `Requests` in the sidebar opens `/requests/pending`, the tray `Pending` (a region named by the view, with its count) holding the list `Requests` with a poster, the title, what was requested and by whom, the note, the age and the stage beside a status dot (`Delayed` leads it on a warn dot), and page tabs `Pending`, `In progress`, `Available` and `Denied` with counts; the phone shows them as a segmented control (P-297, P-298, P-309).
- `requests-sheet-trim` a Pending title opens the dialog `Pending Request`; clearing `Season 2` and adding `Note on what you left out` before `Approve` stores only season 1 and the note, and the Request leaves Pending (P-299, P-301).
- `requests-by-hand` `Approve and search by hand` approves without searching and opens the Work page at `/works/<id>` with Manual search over the approved Items that are out; an Item that airs later stays monitored and out of the search (P-300).
- `requests-batch-deny` picking rows with `Select <title>` shows the toolbar `Selected Requests`; `Deny…` opens `Deny 2 Requests` with one `Reason`, and `Deny` toasts how the batch went in `Messages` and reads each Request `denied` (P-299, P-302).
- `requests-account-section` a Member's Account page holds `Requests` with `Approve Requests automatically`, this week's use, and a `Movies a week` choice of `Use the default`, `Set a limit` (`Movie Request limit`) or `No limit`, saved to `GET /api/v1/accounts/{id}/requests` (P-303, P-304, P-305).
- `requests-signup-link` `New Signup link` holds a `Requests` group after the Media Servers checklist with the same fields, and the made link lists the grant on `GET /api/v1/signup-links` (P-306).
- `requests-settings` Settings > Requests, after Sign-in in Access, holds `Take Requests` and the default limit per type, with the Delayed time, the longest gap between searches and the Member searches a minute under Details (P-292, P-293, P-344).
- `requests-home` Home's Needs you lists `4 Requests are waiting for you`, linking to Pending, and `n Requests are Delayed`, linking to In progress, leaving out a count of 0 (P-032).

## How to get to it (user POV)

- Desktop shell: the sidebar's `Requests`. Phone shell: `More`, then `Requests`. Home's Needs you lines. A Pending row's title opens the approval sheet; any other row's title opens its Work page.
- An Account's page from `Accounts`; `New Signup link` on Accounts; Settings > Access > `Requests`.
- A Member: the portal's pages, in [member portal](./member-portal.md), and the API under `/api/v1/account/requests` with their session cookie.
- API: `GET /api/v1/requests?view=pending|in-progress|available|denied`, `GET /api/v1/requests/{id}`, `POST /api/v1/requests/{id}/approve` and `/deny`, `DELETE /api/v1/requests/{id}`, `POST /api/v1/requests/approve`, `/deny` and `/delete`, `GET` and `PUT /api/v1/requests/settings`, `GET` and `PUT /api/v1/accounts/{id}/requests`, `GET /api/v1/requests/usage`, `GET /api/v1/counts`.

## Driving it with fakeworld and playwright cli

Preconditions:

- A `requests` run with doctor passing: `dist/fakeworld start --binary dist/slipstream --scenario requests --run-dir $RUN`.
- The `{runId}-admin-desktop` and `{runId}-admin-phone` sessions from the skill's Drive, signed in as Ada.
- The Members' emails and PINs are in the manifest's `members`: Sam `sam@example.test` 1357, Lin `lin@example.test` 9753, Noor `noor@example.test` 8642, Kim `kim@example.test` 4826 (an Admin who also uses the portal) and Rae `rae@example.test` 3179 (turned off once the Requests are made).

Steps:

- **Read the seeded queue.** Four Pending, Sam's The Quiet Orchard Available with `approval` `auto`, and `pendingRequests` 4 in the counts.

  ```sh
  $FW exec $RUN --proof requests/requests-scenario -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/requests?view=pending'
  $FW exec $RUN --proof requests/requests-scenario -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/requests?view=available'
  $FW exec $RUN --proof requests/requests-scenario -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/counts'
  ```

- **Request as a Member.** Capture Sam's stream, sign him in with a cookie jar, then request Harbor Lights (Kept file: 409 `already_available`) and Long Division (unreleased, within his limit: 201 approved). His stream then holds `requests.my-changed`.

  ```sh
  $FW sse capture $RUN --as sam@example.test
  $FW exec $RUN -- curl -sS -c {runDir}/sam.jar -H 'Content-Type: application/json' -d '{"email":"sam@example.test","pin":"1357"}' '{nodes.home.url}/api/v1/session'
  $FW exec $RUN --proof requests/requests-member-request -- curl -sS -i -b {runDir}/sam.jar -H 'Content-Type: application/json' -d '{"contentType":"movie","key":"9000007"}' '{nodes.home.url}/api/v1/account/requests'
  $FW exec $RUN --proof requests/requests-member-request -- curl -sS -i -b {runDir}/sam.jar -H 'Content-Type: application/json' -d '{"contentType":"movie","key":"9100002"}' '{nodes.home.url}/api/v1/account/requests'
  $FW sse list $RUN --as sam@example.test --event requests.my-changed
  ```

- **Home.** Home's Needs you reads the Pending line; the screenshot is the proof.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/'
  $FW exec $RUN --proof requests/requests-home -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-home/home-desktop.png
  ```

- **The queue and the sheet with a trim.** Open Pending, then `Harbor Nights`, clear `Season 2`, write a note and `Approve`. The Request reads back with season 1 only.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/requests/pending'
  $FW exec $RUN --proof requests/requests-queue -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-queue/queue-desktop.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Requests" }).getByRole("button", { name: "Harbor Nights" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop uncheck 'getByRole("dialog", { name: "Pending Request" }).getByRole("checkbox", { name: "Season 2" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Note on what you left out" })' "Season 2 next week."
  $FW exec $RUN --proof requests/requests-sheet-trim -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-sheet-trim/sheet-desktop.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Pending Request" }).getByRole("button", { name: "Approve", exact: true })'
  $FW exec $RUN --proof requests/requests-sheet-trim -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/requests/<id>'
  ```

- **By hand.** Open Noor's `The Lantern Keepers` and choose `Approve and search by hand`; the Work page, already in the library from Sam's Request, opens with Manual search.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Requests" }).getByRole("button", { name: "The Lantern Keepers" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Approve and search by hand" })'
  $FW exec $RUN --proof requests/requests-by-hand -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-by-hand/work-desktop.png
  ```

- **Batch deny.** Back on Pending pick `Long Division` and `The Salt Road`, choose `Deny…`, type a `Reason` and `Deny`. On the phone the bar's actions sit in `Actions for the selected Requests`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/requests/pending'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("checkbox", { name: "Select Long Division" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("checkbox", { name: "Select The Salt Road" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("toolbar", { name: "Selected Requests" }).getByRole("button", { name: "Deny…" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("dialog", { name: "Deny 2 Requests" }).getByRole("textbox", { name: "Reason" })' "Not this month."
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Deny 2 Requests" }).getByRole("button", { name: "Deny", exact: true })'
  $FW exec $RUN --proof requests/requests-batch-deny -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-batch-deny/toast-desktop.png
  $FW exec $RUN --proof requests/requests-batch-deny -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/requests?view=denied'
  ```

- **The Account section and the Signup link.** On Lin's page turn on `Approve Requests automatically`, choose `Set a limit` under `Movies a week`, type 3 and `Save`; then `New Signup link` shows the same fields in its `Requests` group.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/accounts/<lin id>'
  $FW exec $RUN --proof requests/requests-account-section -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-account-section/account-desktop.png
  $FW exec $RUN --proof requests/requests-account-section -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/accounts/<lin id>/requests'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/accounts'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "New Signup link" })'
  $FW exec $RUN --proof requests/requests-signup-link -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-signup-link/link-desktop.png
  ```

- **Settings.** Settings > Requests shows the switch and the defaults; the API answers the same values.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/requests'
  $FW exec $RUN --proof requests/requests-settings -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/requests/requests-settings/settings-desktop.png
  $FW exec $RUN --proof requests/requests-settings -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/requests/settings'
  ```

  Repeat the screenshots in `{runId}-admin-phone` for the phone shell.

## Gotchas

- Sam's seeded Requests spend two of his 3 movies this week, so the next movie he requests is approved and the one after it waits Pending.
- Meadowlark reads Delayed about a minute after launch, from its failed cell, never from the Delayed time, which can't go below a day.
- The Works nobody requests: `Pine Hollow` (TMDB 9000008), released with one Release; `Starfall` (9100003), out on 2099-03-14; and `The Paper Kite` (9100004), with no release date. Every season of `The Lantern Keepers` is requested: Sam's names the specials and seasons 1 and 2 (level keys `1001000` to `1001002`), Noor's season 3 (`1001003`). Their titles keep the typed substrings apart: "sal" finds only The Salt Road, "star" only Starfall and "pine" only Pine Hollow.
- Every Work's poster is a recorded poster of a real film or series, so the title on the poster isn't the Work's.
- Sam's access to `Living room Plex` is `active`, and plex.tv holds `jo-plex` (`jo@example.test`) for a new Member's Plex sign-in. Email goes to fakes/smtp, so the `mail` capture holds two emails from launch, Ada's notice of Sam's Plex sign-in and Sam's `You can watch Living room Plex on Plex`. Filter by recipient and `after` seq.
- Each Content Type with many Items needs at least one pick: a series Request with no `levels` or `items` answers 422 `invalid`. Level keys are TVDB season ids, `<series id>` times 1000 plus the season number, as `getMemberWork` lists them.
- The Admin capture starts at launch; a Member's stream is captured only from `sse capture` on, so capture before the step whose events you read.
- Backlog search and RSS sync are off, so only Requests and the Admin search. Approving searches at once unless it was by hand.
- The browser tier's `web/e2e/requests.spec.ts` drives the queue, the sheet, by hand, batch deny, the Account section and the Signup link on both shells; `e2e/requests_test.go` drives a Member's auto-approval to Available.
