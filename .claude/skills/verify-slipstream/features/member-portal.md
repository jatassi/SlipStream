# Member portal

A Member finds something to watch, requests it and follows it until it's ready, on the portal's four places: Home, Search, Requests and Account. Search suggests Works as the Member types, under `Ready to watch` from the library and `Request` from the catalog, and with no query it is the library. A Work's page opens it in the Member's Media Server when it's ready, requests a movie in one tap and opens a sheet of seasons and episodes for a series. Requests lists Mine and All by view, and a Request's page shows its stage walk, its facts, Follow and Cancel. Every caption, tag and row says where a Work stands for the Member, including `Out <date>` or `Not out yet` for something unreleased, and moves live with no reload. When a Request becomes Available, the requester and each follower get an email, and an open portal shows a toast. With Requests off, everything but requesting and following keeps working. Joining from a Signup link walks the Account, Media Server, Library and Request chapters and lands on Home with `Finish setting up`.

## Sub-features

- `member-portal-places` the portal's places are `Home`, `Search`, `Requests` and `Account`: the desktop sidebar's links, with a `Search` field filling the top bar's 300px search slot that opens `/portal/search?q=`, and the phone's tabs in that order. A Work's page and a Request's page are pushed pages with Back on the phone. (P-318).
- `member-portal-suggest` typing `sal` into `Search` as Sam lists `The Salt Road` under the `Request` group with its tag `Pending`, and `pine` lists `Pine Hollow` with `Request`; typing `har` lists `Harbor Lights` under `Ready to watch` first. Enter with no row chosen opens the full results, and a row opens its Work's page. A repeat of the same words spends no search: Sam's `GET /api/v1/account/requests/search` answers twice for `sal` within the minute without `searching_too_often` (P-325).
- `member-portal-results` the full results hold the sections `Ready to watch` and `Request`, each a grid of posters whose link name and caption say where the Work stands: `Ready to watch`, `Pending`, `Downloading <n>%`, `Delayed` for Meadowlark, `Seasons 1 and 2 ready to watch` for The Lantern Keepers once part of it lands, `Out Mar 14, 2099` for Starfall, and none for a Work nobody requested. Each poster has at most one action: `Request`, `Request more`, `Request for when it's out`, `Follow` or `Following`. `Kinds of media` narrows both sections to Movies or Series (P-326, P-338).
- `member-portal-library` `Search` with no query is the library, headed `Ready to watch`: a poster grid of every Work with something ready to watch, sorted by `Sort by` (`Recently added`, `Title`), loading more on scroll, and Back restores the scroll. `GET /api/v1/account/library` walks the same Works page by page and never counts against the Member searches a minute (P-338).
- `member-portal-work-page` a Work's page shows the hero with its poster, facts and one chip, the overview, `About` with credits, cast, ratings and cuts, and for a series one section per season, Specials last, whose episodes read `Ready to watch`, `Not in the library` or `Out <date>`. `Your Request` shows the Member's own or followed Request as one row linking to its page. A Work that is ready to watch leads with `Open in Plex`, a link to Living room Plex that the run never clicks (P-329).
- `member-portal-one-tap` Sam's `Request` on Pine Hollow's page approves at once, with no sheet: the line under it reads `Your Request is approved.`, and Search's limit line then reads `You've used this week's 3 movie Requests. The next one waits for an Admin to approve it.` with when the limit renews. Pine Hollow moves through Searching, Downloading and Processing on its page, Home's `Your Requests` and Requests with no reload, and reaches `Ready to watch` with `Open in Plex`. The Admin's `GET /api/v1/works/{id}` shows the new Work under the movie type's default Profile and the `movies` root (P-321, P-323, P-328, P-330, P-333, P-334, P-335).
- `member-portal-ready` when Pine Hollow becomes Available, Sam's open tab toasts `Pine Hollow is ready to watch` with `Open in Plex`, Home's lead reads `Pine Hollow is ready to watch.`, and, with `requests.readyWait` at 0, the `mail` capture holds one email to Sam from his built-in Email with the subject `Pine Hollow is ready to watch`. Turning off the `Ready to watch` switch in Your Account's Notifications sends no email for the next one. Sam's stream carries `files.ready-changed` once for the import.
- `member-portal-home` Home leads with one sentence about what matters now, then `Your Requests`, a tray of the Member's own and followed Requests that are in progress or Pending with their stage and percent, and `Recently added`, one row of posters with `See all` to Search (P-320).
- `member-portal-sheet` after Ada deletes Sam's The Lantern Keepers, Lin's `Request more` opens the sheet `The Lantern Keepers`: seasons as checkboxes with `Episodes of Season 2` to open single episodes, Specials last, season 3 reading `Requested by Noor Haddad` and not pickable, landed episodes reading `Ready to watch` and not pickable, `New episodes as they air`, a note and the limit line. Picking season 2's `Fog Signal` and one special turns the submit into `Request 2 episodes`. Both are wanted by the Work Sam's Request added, so the Request is approved at once with `approval` `library`, and the answer reads `Your Request is approved.` (P-331, P-332).
- `member-portal-follow` Noor's `POST /api/v1/account/requests` for Pine Hollow answers 409 `already_requested` carrying Sam's Request, and Pine Hollow's page offers her `Follow`, which turns to `Following` at once and puts the Request in her Mine (P-330, P-337).
- `member-portal-requests` `Requests` holds `Whose Requests` (`Mine`, `All`) and `Sort by` (`Newest`, `Recently available`, `Title`) on one row and the views `Pending`, `In progress`, `Available` and `Denied` under it, with counts on Mine. It opens on the first view with anything in it, keeps the view in the address, and each row shows the poster, what was requested, its stage walk and percent, and on All the requester (P-322, P-323, P-324).
- `member-portal-request-page` a Request's page leads with a status line only where the trail doesn't already say it (Pending, Delayed, not out yet, Denied, gone), then the stage trail, the facts `Requested by`, `Requested on`, `Approved on`, `Ready to watch on` and `Followed by`, and `Follow` or `Unfollow` on another's Request. Meadowlark's line is the Delayed sentence with Searching `waiting`, never failed. The note shows only to the requester and followers (P-336).
- `member-portal-cancel` with Noor following Lin's Pending Long Division, Lin's `Cancel` opens `Cancel your Request for Long Division?` with `Noor Haddad follows this Request, so it becomes theirs.`, `Keep Request` and `Cancel Request`. Cancelling drops it from Lin's Mine and lists it as Noor's Pending Request (P-337).
- `member-portal-not-out` Starfall's search tag and its page's chip read `Out Mar 14, 2099`, and its sheet leads with the callout `Not out yet` and `It comes out on March 14, 2099.`, with the submit `Request for when it's out`. The Paper Kite reads `Not out yet` and `It doesn't have a release date yet.`
- `member-portal-held-no-file` The Paper Kite, added by Ada with no search, sits in the library with no file and stays requestable: its `Request for when it's out` is one tap, with no sheet (P-327).
- `member-portal-requests-off` with `Take Requests` off, Search and the request sheet lead with `An Admin has turned Requests off.`, no Request or Follow shows anywhere, and the library, Work pages, Requests, Cancel, Unfollow and Your Account keep working. A Signup link still opens, and Joining leaves out the Request chapter (P-312).
- `member-portal-admin` Ada in the portal sees no limit line and no Requests-off notice, and her Request reads approved at once.
- `member-portal-joining` Jo opens a new Signup link for `jo@example.test` on a phone: the Invite shows a wall of posters and `Watch movies and series from Ada Okafor's library`, then the `Chapters` bar names Account, Plex, Library and Request. After the PIN and Plex's sign-in as `jo-plex`, the access is `active` with no Share press. `Here's what's ready to watch` shows the library, `Now request something that isn't here` suggests `Starfall` as Jo types `star`, and its sheet offers `Request for when it's out`. `You requested Starfall` shows the Request, then the map's `Go to Home` lands on Home with `Finish setting up`. The bar reads the same on `/signup` and `/welcome`.

## How to get to it (user POV)

- Desktop shell, a Member: the sidebar's `Home`, `Search`, `Requests` and `Account`, and the top bar's `Search` field. Phone shell: the tab bar's `Home`, `Search`, `Requests` and `Account`.
- An Admin: `/portal` and every page under it, as a Member sees them with the three differences above.
- The person invited: a Signup link, `{nodes.home.browserUrl}/signup#token=…`, then `/welcome/<step>`.
- Pages: `/portal`, `/portal/search?q=&type=`, `/portal/works/<contentType>/<key>`, `/portal/requests?scope=&view=&sort=`, `/portal/requests/<id>`, `/portal/account`.
- API, with a Member's session cookie: `GET /api/v1/account/requests/status`, `GET /api/v1/account/requests/search?q=&contentType=`, `GET /api/v1/account/library?contentType=&q=&sort=added|title&limit=&cursor=`, `GET /api/v1/account/works/{contentType}/{key}`, `POST` and `GET /api/v1/account/requests`, `GET` and `DELETE /api/v1/account/requests/{id}`, `PUT` and `DELETE /api/v1/account/requests/{id}/following`. The live Signup link's `GET /api/v1/signup-links/by-token/{token}` carries `requests`, `library` and `posters`, served from `GET /api/v1/signup-links/posters/{token}`.
- Live events on a Member's stream: `requests.my-changed`, `requests.listed`, `files.ready-changed`, `media-servers.my-access-changed`.
- Host CLI: none.

## Driving it with fakeworld and playwright cli

Preconditions:

- A `requests` run with doctor passing: `dist/fakeworld start --binary dist/slipstream --scenario requests --run-dir $RUN`. Recipes here change the queue, so run them in this order on one run.
- The `{runId}-admin-desktop` session from the skill's Drive, signed in as Ada.
- A session per Member, signed in through the harness and loaded the same way: `bun web/harness/bin/sign-in.ts {runDir} sam@example.test desktop`, then `open --config={runDir}/browser/desktop/playwright-cli.json` and `state-load {runDir}/auth/sam@example.test-desktop.json` as `{runId}-sam-desktop`. Do the same for `lin@example.test` and `noor@example.test` on desktop, and `sam@example.test` on `phone` as `{runId}-sam-phone`. A cookie jar per Member for `curl`, as in [requests](./requests.md).

Steps:

- **Suggestions and the places.** Capture Sam's stream, open Home, then type into the top bar's field.

  ```sh
  $FW sse capture $RUN --as sam@example.test
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal'
  $FW exec $RUN --proof member-portal/member-portal-places -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-places/home-desktop.png
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop fill 'getByRole("combobox", { name: "Search" })' sal
  $FW exec $RUN --proof member-portal/member-portal-suggest -- $PW cli -s={runId}-sam-desktop snapshot 'getByRole("listbox")' --filename={runDir}/proof/member-portal/member-portal-suggest/sal.aria.yml
  $FW exec $RUN --proof member-portal/member-portal-suggest -- curl -sS -i -b {runDir}/sam.jar '{nodes.home.url}/api/v1/account/requests/search?q=sal'
  ```

  Repeat the screenshot in `{runId}-sam-phone` and read the tab bar's four tabs.

- **Results and the library.** Submit `the`, which finds The Quiet Orchard, The Salt Road, The Paper Kite and The Lantern Keepers, read both sections, then clear the field for the library and walk its API.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/search?q=the'
  $FW exec $RUN --proof member-portal/member-portal-results -- $PW cli -s={runId}-sam-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/member-portal/member-portal-results/the.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/search'
  $FW exec $RUN --proof member-portal/member-portal-library -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-library/library-desktop.png
  $FW exec $RUN --proof member-portal/member-portal-library -- curl -sS -b {runDir}/sam.jar '{nodes.home.url}/api/v1/account/library?limit=1'
  ```

- **One tap through Available.** Set `requests.readyWait` to 0 first, so the ready email doesn't wait the 15-minute default. Open Pine Hollow's page and choose `Request`. Keep Home open in `{runId}-sam-phone` to watch `Your Requests` move, then read the toast, the email and the Admin's Work.

  ```sh
  $FW exec $RUN -- curl -sS -X PUT -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"values":{"requests.readyWait":0}}' '{nodes.home.url}/api/v1/requests/settings'
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/works/movie/9000008'
  $FW exec $RUN -- $PW cli -s={runId}-sam-phone goto '{nodes.home.browserUrl}/portal'
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop click 'getByRole("button", { name: "Request", exact: true })'
  $FW exec $RUN --proof member-portal/member-portal-one-tap -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-one-tap/answer-desktop.png
  $FW exec $RUN --proof member-portal/member-portal-home -- $PW cli -s={runId}-sam-phone screenshot --filename={runDir}/proof/member-portal/member-portal-home/downloading-phone.png
  $FW exec $RUN --proof member-portal/member-portal-ready -- $PW cli -s={runId}-sam-desktop snapshot 'getByRole("region", { name: "Messages" })' --filename={runDir}/proof/member-portal/member-portal-ready/toast.aria.yml
  $FW exec $RUN --proof member-portal/member-portal-ready -- $FW mail list $RUN
  $FW exec $RUN --proof member-portal/member-portal-ready -- $FW sse list $RUN --as sam@example.test --event files.ready-changed
  $FW exec $RUN --proof member-portal/member-portal-one-tap -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/works/<pine hollow id>'
  ```

  The toast shows only in a tab that was open when the Request became Available. Read `Open in Plex`'s `href` from the snapshot; never click it.

- **Noor follows.** Noor's create answers 409 with Sam's Request; her page's `Follow` turns to `Following`.

  ```sh
  $FW exec $RUN --proof member-portal/member-portal-follow -- curl -sS -i -b {runDir}/noor.jar -H 'Content-Type: application/json' -d '{"contentType":"movie","key":"9000008"}' '{nodes.home.url}/api/v1/account/requests'
  $FW exec $RUN -- $PW cli -s={runId}-noor-desktop goto '{nodes.home.browserUrl}/portal/works/movie/9000008'
  $FW exec $RUN -- $PW cli -s={runId}-noor-desktop click 'getByRole("button", { name: "Follow", exact: true })'
  $FW exec $RUN --proof member-portal/member-portal-follow -- $PW cli -s={runId}-noor-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-follow/following-desktop.png
  ```

- **Lin's sheet.** Every episode of The Lantern Keepers is requested at launch, so Ada first deletes Sam's Request for it (`<id>` from `GET /api/v1/requests?view=in-progress`). Lin then opens the series, chooses `Request more`, opens season 2's episodes and picks `Fog Signal` and one special.

  ```sh
  $FW exec $RUN -- curl -sS -X DELETE -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/requests/<id>'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop goto '{nodes.home.browserUrl}/portal/works/series/1001'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("button", { name: "Request more" })'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("button", { name: "Episodes of Season 2" })'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop check 'getByRole("checkbox", { name: /Fog Signal/ })'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("button", { name: "Episodes of Specials" })'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop check 'getByRole("list", { name: "Episodes of Specials" }).getByRole("checkbox").first()'
  $FW exec $RUN --proof member-portal/member-portal-sheet -- $PW cli -s={runId}-lin-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-sheet/sheet-desktop.png
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("dialog").getByRole("button", { name: "Request 2 episodes" })'
  ```

- **Requests and a Request's page.** Open Requests as Lin, then All, then open Meadowlark's row and read its page.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop goto '{nodes.home.browserUrl}/portal/requests'
  $FW exec $RUN --proof member-portal/member-portal-requests -- $PW cli -s={runId}-lin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/member-portal/member-portal-requests/mine.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop goto '{nodes.home.browserUrl}/portal/requests?scope=all'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("link", { name: "Meadowlark" })'
  $FW exec $RUN --proof member-portal/member-portal-request-page -- $PW cli -s={runId}-lin-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-request-page/delayed-desktop.png
  ```

- **Cancel with a follower.** Noor follows Lin's Long Division (`<id>` from Lin's `GET /api/v1/account/requests`), then Lin cancels it from its page.

  ```sh
  $FW exec $RUN -- curl -sS -X PUT -b {runDir}/noor.jar '{nodes.home.url}/api/v1/account/requests/<id>/following'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop goto '{nodes.home.browserUrl}/portal/requests/<id>'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("main").getByRole("button", { name: "Cancel Request" })'
  $FW exec $RUN --proof member-portal/member-portal-cancel -- $PW cli -s={runId}-lin-desktop snapshot 'getByRole("alertdialog")' --filename={runDir}/proof/member-portal/member-portal-cancel/dialog.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("alertdialog").getByRole("button", { name: "Cancel Request" })'
  $FW exec $RUN --proof member-portal/member-portal-cancel -- curl -sS -b {runDir}/noor.jar '{nodes.home.url}/api/v1/account/requests?view=pending'
  ```

- **Not out yet, and a held Work with no file.** Open Starfall's page as Sam. Ada adds The Paper Kite with no search, and Sam's search for `paper` then requests it in one tap.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/works/movie/9100003'
  $FW exec $RUN --proof member-portal/member-portal-not-out -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-not-out/starfall-desktop.png
  $FW exec $RUN -- curl -sS -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"contentType":"movie","key":"9100004"}' '{nodes.home.url}/api/v1/works'
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/search?q=paper'
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop click 'getByRole("button", { name: "Request for when it" })'
  $FW exec $RUN --proof member-portal/member-portal-held-no-file -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-held-no-file/toast-desktop.png
  ```

- **Joining.** Ada issues `New Signup link` for `jo@example.test` with Living room Plex ticked and `Share when they sign in` left ticked, as in [signup links](./signup-links.md). Open the link in a fresh `{runId}-jo-phone` session from `browser/phone/playwright-cli.json`, join as `Jo Brennan` with a PIN, sign in to Plex as `jo-plex` as in [member media access](./member-media-access.md), then walk the Library and Request chapters.

  ```sh
  $FW exec $RUN --proof member-portal/member-portal-joining -- $PW cli -s={runId}-jo-phone screenshot --filename={runDir}/proof/member-portal/member-portal-joining/invite-phone.png
  $FW exec $RUN -- $PW cli -s={runId}-jo-phone click 'getByRole("button", { name: "Next: request something new" })'
  $FW exec $RUN -- $PW cli -s={runId}-jo-phone fill 'getByRole("combobox", { name: "Search" })' star
  $FW exec $RUN -- $PW cli -s={runId}-jo-phone click 'getByRole("option").filter({ hasText: "Starfall" })'
  $FW exec $RUN -- $PW cli -s={runId}-jo-phone click 'getByRole("dialog").getByRole("button", { name: "Request for when it" })'
  $FW exec $RUN --proof member-portal/member-portal-joining -- $PW cli -s={runId}-jo-phone screenshot --filename={runDir}/proof/member-portal/member-portal-joining/requested-phone.png
  $FW exec $RUN -- $PW cli -s={runId}-jo-phone click 'getByRole("button", { name: "Next: a quick look around" })'
  $FW exec $RUN -- $PW cli -s={runId}-jo-phone click 'getByRole("button", { name: "Go to Home" })'
  $FW exec $RUN --proof member-portal/member-portal-joining -- $PW cli -s={runId}-jo-phone screenshot --filename={runDir}/proof/member-portal/member-portal-joining/home-phone.png
  $FW exec $RUN --proof member-portal/member-portal-joining -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/media-servers/access'
  ```

- **Requests off, and an Admin.** Ada turns `Take Requests` off; Sam's Search and Pine Hollow's page lose Request and Follow and say why. Then Ada opens `/portal/search`.

  ```sh
  $FW exec $RUN -- curl -sS -X PUT -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"values":{"requests.open":false}}' '{nodes.home.url}/api/v1/requests/settings'
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/search?q=star'
  $FW exec $RUN --proof member-portal/member-portal-requests-off -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-requests-off/search-desktop.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/portal/search?q=star'
  $FW exec $RUN --proof member-portal/member-portal-admin -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/member-portal/member-portal-admin/search-desktop.png
  ```

  Turn `requests.open` back on afterwards if the run continues.

## Gotchas

- No live event refetches a search, so a results page read before another Member's Request keeps its old tag and action until it is read again. A held Work's page does refetch.
- Sam's seeded Requests spend two of his 3 movies this week, so Pine Hollow is approved at once and his next movie waits Pending. Lin's Requests always wait for Ada.
- Pine Hollow is the one released movie nobody requests, with a Release on Fixture Site. Starfall is out on 2099-03-14, Long Division on 2099-01-01 and The Paper Kite has no date. A search row for The Paper Kite reads `Request` until its page reads the type's rules.
- A search tag takes a movie's cinema date from the catalog; the Work's page and the sheet use the type's own rules, which can be later, and they win.
- A Pending Request on a Work not in the library reads `Pending` alone on its row and page, with no date, until the Work is held.
- Meadowlark reads Delayed about a minute after launch, from its failed cell.
- The ready email and Your Account's Email switches exist only while email is set up; the Scenario's `mail: true` sets it up.
- Every poster is a recorded poster of a real film or series, so the title on the poster isn't the Work's.
- The browser tier's `web/e2e/member-portal.spec.ts` walks these flows on `chromium-desktop` and `chromium-phone`.
