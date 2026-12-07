# First setup

After the claim, the new Admin lands on first setup at `/setup/<step>`: a short run of steps that each say why they matter, with `Step n of m`, the steps ahead, `Back`, `Skip`, `Continue` and `Finish setup` on every one. The place is stored on the Controller, so a reload or another browser resumes on the same step, and any app URL brings the Admin back to it. A last screen lists each step as set or skipped, and `Go to Home` finishes setup for good.

## Sub-features

- `first-setup-frame` each step shows its title, one sentence on why it matters, `Step n of m` and `After this:` with the names of the steps ahead. `Skip`, `Continue`, `Back` and `Finish setup` work on every step, and `Finish setup` lands on Home (P-106).
- `first-setup-resume` a reload, a second browser or any app URL such as `/settings/address` opens the step the Admin is on, and a step completed elsewhere reads done (P-106).
- `first-setup-address` the address step suggests the address in use, warns that a plain-HTTP address can't hold a passkey, and `Continue` saves it (P-106).
- `first-setup-passkey` the passkey step shows only where the browser and address can hold a passkey, its `Add a passkey` runs registration, and the frame's `Skip` is its only Skip (P-106).
- `first-setup-media` the kinds of media step shows only when the binary registers more than one Content Type, turns one off, keeps the last one on, and shows `content_type_in_use` on its switch. The API refuses turning off the only type on with 409 `content_type_last`, which the switch shows as `At least one kind of media stays on. Turn on another before turning this one off.` The same switches lead Settings > Library roots (P-106).
- `first-setup-language` the language and region step fills in both from the browser's languages while they hold the defaults, says file names keep the English title, and `Continue` saves both at once (P-106).
- `first-setup-roots` the library roots step lists one row per enabled Content Type, `Add a folder` opens `Add a library root` with the type chosen and no Node picker while one Node holds Storage, and says Works wait for a root while one is missing (P-106).
- `first-setup-downloads` the downloads step lists each Downloading Node with its `torrent.downloads` folder, its free space, the different-drive recommendation when the Node's roots sit on another volume, and the restart notice after a change. A Node whose settings don't load says so in its own row with `Try again`, and the step keeps `Back`, `Skip` and `Finish setup` (P-106).
- `first-setup-trash` the TRaSH Guides step, `Start from TRaSH Guides`, has one select per enabled kind of media holding its app's quality profiles, the recommended one picked and marked `Recommended`, and last `Keep SlipStream's 1080p Target`. Under each select a sentence says what the new Target grabs and a `Target name` field holds its name, refused while another row or a Target that stays has it. A `File names` select offers `SlipStream's names`, `Plex`, `Jellyfin` and `Emby`. `Details` holds TRaSH Guides' date and, per row, the Custom Formats count, the qualities and what can't be refused by tier. `Continue` saves it all as one change and runs the TRaSH Guides check, and the next step lists the new Targets (P-349).
- `first-setup-targets` the Targets step says in one sentence what each enabled type's default Profile grabs, holds the Profile, qualities, cutoff and sizes under `Details`, and `Edit` opens the Target editor in place (P-106).
- `first-setup-slipstream-v1` the last step, `Bring in SlipStream v1`, shows while no Work exists. It suggests the v1 database where v1 keeps it on each Node (`Found on home: …/slipstream.db`, `Use this file`), looks up its records, saying `TMDB isn't responding. SlipStream retries automatically.` while TMDB doesn't answer and dropping the line once it does, reads it into a preview whose lead counts what comes over and what stays behind, maps each v1 library folder to a root (`Add a library root`), refuses a bad email with `Enter an email like name@example.com.` under the field, and `Bring in` writes it all. The report reads `Brought in …`, `Send Reset links` emails a `Set your PIN for {host}` link to each brought-in person with an email through v1's Email connection, and `Continue` lands on the last screen, whose `{n} folder waits in Pending imports` opens the stray folder with `{title} wasn't in SlipStream v1.` and `Add` (P-372).
- `first-setup-slipstream-v1-skip` `Skip` on the step leaves nothing brought in, and reads `Skipped` on the last screen (P-372).
- `first-setup-done` the last screen lists each shown step as `Set` or `Skipped`, a skipped step's `Set it in Settings` finishes and opens its place in Settings, while email isn't set up `Email isn't set up.` links `/settings/email` the same way, and after `Go to Home` no URL opens first setup again (P-106).

## How to get to it (user POV)

- Desktop and phone: claim a fresh Node as in [Setup](./setup.md), and the app opens `/setup/address`. While first setup is open, every app URL redirects to `/setup/<step>`. The last screen is `/setup/done`.
- A Member never sees first setup.
- API: `GET /api/v1/first-run` reads the steps and whether setup is open, `PUT /api/v1/first-run/steps/{id}` stores `done` or `skipped`, and `POST /api/v1/first-run/finish` ends it. `GET /api/v1/session` carries `firstRun` for an Admin.

## Driving it with fakeworld and playwright cli

Preconditions:

- A `first-run` run claimed through the page as in [Setup](./setup.md), so `{runId}-admin-desktop` is signed in as Grace Hopper on `/setup/address`. The release binary registers two Content Types, Movies and TV, so the steps read `Address`, `Passkey`, `Backup passphrase`, `Kinds of media`, `Language and region`, `Library roots`, `Downloads`, `TRaSH Guides`, `What SlipStream grabs`, `SlipStream v1`.
- The `first-run` Scenario writes a SlipStream v1 database on `home` where v1 keeps it, over `shelf-movies` and `shelf-series` in the media dir: two movies, a series, the stray folder `Copper Kettle (2012) {tmdb-9000105}`, the people `admin`, `maya@example.test` and `theo`, two Requests, a Transmission at home's `transmission` front and an Email connection to the `smtp` fake.
- For the passkey step, Chromium's virtual authenticator on the session's page, added with `run-code` as in [Passkeys](./passkeys.md).

Steps:

- **Read the frame.** The address step reads `Step 1 of 10` and `After this: Passkey, Backup passphrase, Kinds of media, Language and region, Library roots, Downloads, TRaSH Guides, What SlipStream grabs and SlipStream v1`, with the `Address` textbox holding `{nodes.home.browserUrl}`.

  ```sh
  $FW exec $RUN --proof first-run/first-setup-frame -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/first-run/first-setup-frame/address.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  ```

- **Add a passkey.** `Add a passkey` registers with the virtual authenticator and moves to `Kinds of media`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Add a passkey" })'
  $FW exec $RUN --proof first-run/first-setup-passkey -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("heading", { name: "Kinds of media", level: 1 }).waitFor({ timeout: 10000 }); }'
  ```

- **Keep one kind of media on.** The step reads `Step 4 of 10` with the switches `Movies` and `TV`, both on. Turning `Movies` off leaves `TV` on and disabled with `At least one kind of media stays on.` Turn `Movies` back on and continue.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("switch", { name: "Movies" })'
  $FW exec $RUN --proof first-run/first-setup-media -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-media/last-on.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("switch", { name: "Movies" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  ```

- **Save the language and region.** The comboboxes `Metadata language` and `Metadata region` hold what the browser's languages suggest. `Continue` saves both, and `GET /api/v1/metadata/settings` reads them back.

  ```sh
  $FW exec $RUN --proof first-run/first-setup-language -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/first-run/first-setup-language/before.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  $FW exec $RUN --proof first-run/first-setup-language -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/metadata/settings").then((r) => r.json()).then((b) => b.settings.map((s) => s.key + "=" + s.value).join(" "))'
  ```

- **Resume it.** Reload on `Library roots`, then open `/settings/address`. Both land on `/setup/roots`, whose `Movies` and `TV` rows each read `No folder yet` with `Add a folder`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop reload
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/address'
  $FW exec $RUN --proof first-run/first-setup-resume -- $PW cli -s={runId}-admin-desktop eval 'location.href'
  $FW exec $RUN --proof first-run/first-setup-roots -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/first-run/first-setup-roots/roots.aria.yml
  ```

- **Skip the roots and read the downloads.** `Skip` stores the step skipped. The downloads step's `Downloading Nodes` list holds `home` with its folder and free space.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Skip" })'
  $FW exec $RUN --proof first-run/first-setup-downloads -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/first-run/first-setup-downloads/downloads.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  ```

- **Start from TRaSH Guides.** The `Movies` select reads `HD Bluray + WEB · Recommended` with `Target name` `1080p`, and `TV` reads `WEB-1080p · Recommended` with `WEB-1080p`. Pick `Plex` in `File names` and `Continue`. With no Works yet nothing is previewed, and the step reads done.

  ```sh
  $FW exec $RUN --proof first-run/first-setup-trash -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("list", { name: "Start from TRaSH Guides" })' --filename={runDir}/proof/first-run/first-setup-trash/rows.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("combobox", { name: "File names" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("option", { name: "Plex" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  $FW exec $RUN --proof first-run/first-setup-trash -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/targets").then((r) => r.json()).then((b) => b.targets.map((t) => t.name).join(", "))'
  ```

- **Read the Targets.** The `Movies` and `TV` rows' sentences start `Grabs`. `Details` under TV opens the Profile, qualities, cutoff and sizes, and `Edit` opens the Target editor in a dialog.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Details" }).last()'
  $FW exec $RUN --proof first-run/first-setup-targets -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/first-run/first-setup-targets/details.png
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  ```

- **Skip SlipStream v1.** The step reads `Step 10 of 10` with the list `SlipStream v1 databases found`. `Skip` moves to the last screen.

  ```sh
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1-skip -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-slipstream-v1-skip/step.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Skip" })'
  ```

- **Finish.** The last screen at `/setup/done` lists `Library roots` and `SlipStream v1` as `Skipped` with `Set it in Settings` and every other step as `Set`, then `Email isn't set up.` with its own `Set it in Settings`, and offers `Add a Movie`, `Add a Series` and `Go to Home`. `Go to Home` opens `/`, a later `/setup/roots` lands on Home too, and `GET /api/v1/first-run` reads `"open":false`.

  ```sh
  $FW exec $RUN --proof first-run/first-setup-done -- $PW cli -s={runId}-admin-desktop snapshot --filename={runDir}/proof/first-run/first-setup-done/summary.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Go to Home" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/setup/roots'
  $FW exec $RUN --proof first-run/first-setup-done -- $PW cli -s={runId}-admin-desktop eval 'location.href'
  $FW exec $RUN --proof first-run/first-setup-done -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/first-run").then((r) => r.text())'
  ```

- **Bring in SlipStream v1.** On a fresh `first-run` run claimed as in [Setup](./setup.md), `Continue` on the address step, then `Skip` each step until `Bring in SlipStream v1`. The suggestion reads `Found on home:` and the database path. The release binary has no TVDB key, so save one through the session before `Use this file`. With TMDB answering 503, `Looking up your movies and series…` stays on screen with `TMDB isn't responding. SlipStream retries automatically.` under it, and `GET /api/v1/intake/runs/current` reads `"state":"fetching"` with `"notResponding":"TMDB"`. Clearing the fault lets the next retry, within 30 seconds, reach the preview, and the run no longer carries `notResponding`. The preview's lead reads `SlipStream will bring in 2 people and 1 notification connection.` until each row of `Library folders` gets a root through `Add a library root` and the dialog's `Add`.

  ```sh
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-slipstream-v1/found.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/metadata/providers/tvdb/key", { method: "PUT", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ key: "fake-world-tvdb-key" }) }).then((r) => r.status)'
  $FW fault set $RUN tmdb-down tmdb status=503
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Use this file" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText(/^TMDB isn.t responding\. SlipStream retries automatically\.$/u).waitFor({ timeout: 60000 }); }'
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-slipstream-v1/not-responding.aria.yml
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/intake/runs/current?source=slipstream-v1").then((r) => r.text())'
  $FW fault clear $RUN tmdb-down
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByRole("button", { name: "Bring in", exact: true }).waitFor({ timeout: 60000 }); }'
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/intake/runs/current?source=slipstream-v1").then((r) => r.text())'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Library folders" }).getByRole("button", { name: "Add a library root" }).nth(0)'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Add a library root" }).getByRole("button", { name: "Add", exact: true })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("list", { name: "Library folders" }).getByRole("button", { name: "Add a library root" }).nth(1)'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("dialog", { name: "Add a library root" }).getByRole("button", { name: "Add", exact: true })'
  ```

- **Fix an email.** `theo@` in `Email for theo`, then Tab, marks the field invalid with `Enter an email like name@example.com.` under it. `theo@example.test` clears it, and the lead reads `SlipStream will bring in 2 movies, 1 series, 2 people, 2 Requests and 1 notification connection. 13 settings stay behind. Details lists why.`

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Email for theo" })' 'theo@'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop press Tab
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("table", { name: "People" })' --filename={runDir}/proof/first-run/first-setup-slipstream-v1/email-error.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("textbox", { name: "Email for theo" })' 'theo@example.test'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop press Tab
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-slipstream-v1/ready.aria.yml
  ```

- **Bring it in and send Reset links.** `Bring in` ends on `Brought in 2 movies, 1 series, 2 people, 2 Requests and 1 notification connection.` `Send Reset links` emails `Set your PIN for home.localhost` to `maya@example.test` and `theo@example.test`, each with a `/reset#token=` link, from v1's Email connection's sender. The report then lists each link with `Sent`, `Copy` and `Download the list`, under `Sent 2 of 2 emails.`, and `Matching files` reads `Movies library root on home: 2 of 2 movies matched.` once home's first scan ends. The preview's settings rows carry SlipStream's names, such as `Search after adding a movie` and `Mail server (127.0.0.1)`, and the settings that stay behind are under `Details` with their reasons.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Bring in", exact: true })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop run-code 'async page => { await page.getByText(/^Brought in /u).waitFor({ timeout: 120000 }); }'
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-slipstream-v1/report.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Send Reset links" })'
  $FW mail wait $RUN --where 'to=["theo@example.test"]'
  $FW mail list $RUN
  ```

- **Add the folder v1 never listed.** `Continue` opens the last screen, where `SlipStream v1` reads `Set`. `1 folder waits in Pending imports` opens `/library/pending`, whose `Copper Kettle (2012) {tmdb-9000105}` row reads `Copper Kettle (2012) wasn't in SlipStream v1.` `Add` takes it out of the list, and the movie library lists `Copper Kettle` beside `Lanterns at Low Tide` and `Saltmarsh Radio`. exec reads `{…}` as a manifest token, so the row's name doubles its opening brace.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Continue" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("link", { name: "1 folder waits in Pending imports" })'
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/first-run/first-setup-slipstream-v1/pending.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("listitem", { name: "Copper Kettle (2012) {{tmdb-9000105}" }).getByRole("button", { name: "Add", exact: true })'
  $FW exec $RUN --proof first-run/first-setup-slipstream-v1 -- $PW cli -s={runId}-admin-desktop eval 'fetch("/api/v1/library?contentType=movie").then((r) => r.json()).then((b) => b.rows.map((row) => row.label).join(", "))'
  ```

## Gotchas

- While the SlipStream v1 step is todo and nothing is brought in, Library scans wait: a root made in the roots step doesn't scan until the step is skipped, brought in, or setup finishes.
- The v1 database lies inside the world: the `first-run` Scenario points `HOME`, `XDG_CONFIG_HOME` and `LOCALAPPDATA` of `home` at a folder in the run's scratch dir, so the suggestion never names the host's own v1.

- `first-run` is the only Scenario that leaves first setup open. Every Scenario that claims its Controller through the API finishes it, so recipes elsewhere land in the app.
- The passkey step needs `home.localhost` in Chromium. Firefox and WebKit reach the Node by IP address, so the step is hidden there and the steps read `Step 1 of 9`.
- The language step's suggestion follows the browser's languages, so what it fills in depends on the session's locale. It fills in only while the settings still hold the defaults.
- The media step and the Settings switches show only on a binary that registers more than one Content Type. The release binary registers Movies and TV, so both show.
- `Continue` on a step that already reads done moves on without a write. `Back` to a skipped step and `Continue` stores it done.
