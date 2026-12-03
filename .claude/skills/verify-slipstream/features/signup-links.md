# Signup links and joining

An Admin issues a Signup link for an email on Accounts. SlipStream emails it when email is set up and always shows it to copy, lists it as pending until it is used, and lets the Admin copy it again, send it again or withdraw it. The person invited opens the link on its Invite, then walks Joining's chapters under a bar of named segments: a name and a PIN typed twice, a passkey on a device with its own authenticator, the Media Server's sign-in and app when the link offers one, and a map of the portal's four places, which opens Home signed in. A dead link says in one sentence why.

## Sub-features

- `signup-link-issue` `New Signup link` on Accounts takes an email, answers `Emailed it to <email>.` with the link in the read-only field `Signup link`, and lists it under `Pending Signup links` (P-307).
- `signup-link-email` the email reaches the `mail` capture with the subject `Ada Okafor invited you to <host>`, the button and the raw link in its text part.
- `signup-link-pending` a pending link's `Actions for <email>` menu has `Copy link`, `Send again` (a new link, the old one withdrawn) and `Withdraw` (P-307).
- `signup-link-account-exists` an email that already has an Account is refused on the field with `<email> already has an Account.`, and the form links `their Account page` to change their Requests and Media Servers there.
- `signup-link-address` with no address set, `Make the link` answers `Set SlipStream's address first, so links point somewhere people can reach` over the field `SlipStream's address`, filled with the address in use; `Make the link` again saves it and makes the link, which reads `Email isn't set up. Copy the link and send it yourself.` when no email server is saved.
- `signup-join` the link opens on the Invite (`<Admin> invited you`, `Get started`, `You'll sign in as <email>.`, with no bar), then Name (`What's your name?`, `Next: choose a PIN`) and PIN (`Choose a 4-digit PIN`) under the `Chapters` bar, and ends on the map (`Here's where things are, <name>`, `Go to Home`) and the portal's Home signed in as the new Member (P-310). `Passkey` (`Use a passkey`, `Not now`) shows only where the Node offers passkeys and the device has its own authenticator. The bar counts the same steps on `/signup` and `/welcome`.
- `signup-join-reload` a reload on `/signup?step=name` keeps the link, which the tab holds until the PIN redeems it; a reload on `?step=pin` goes back to Name, whose name lived in history state.
- `signup-join-skip` the Media Server chapter's `Skip` goes to the map, Back goes to the previous step on the same page, and the first `/welcome` step has no Back.
- `signup-join-phone` the same flow on the phone shell takes the PIN on the 80px keypad.
- `signup-dead-link` a used link says `This link was already used, and each link works only once. Sign in, or ask Ada Okafor for a new one.` with `Sign in`; a made-up one names nobody.
- `signup-link-request-grant` a link posted with `requests` (auto-approve and a weekly limit per Content Type) lists them on the pending link, keeps them through `Send again`, and once used reads back on `GET /api/v1/accounts/{id}/requests`. A limit for a type Members can't request answers 409 `request_type_unknown`, and one outside 0 to 100 answers 422 `request_limit_out_of_range`. The form's `Requests` group, after the Media Servers checklist, holds `Approve Requests automatically` and a `<Type> a week` choice per requestable type, prefilled from the defaults ([requests](./requests.md)).
- `signup-link-share-at-sign-in` on a run with a Plex server shown to Members, such as `media-servers`, the form's `Media Servers` checklist ticks `Share when they sign in` under the Plex server, and the pending link lists it with `shareAtSignIn: true` on `GET /api/v1/signup-links`. The Member's Plex sign-in then shares at once ([member media access](./member-media-access.md)).
- `signup-signed-in-visitor` a signed-in visitor reads `You're signed in as <name>. Sign out to use this link.`

## How to get to it (user POV)

- Desktop shell: the sidebar's `Accounts`, then `New Signup link`. Phone shell: `More`, then `Accounts`. Both shells: the palette's `New Signup link`.
- The person invited: the link from the dialog's `Signup link` field or from the email, `{nodes.home.browserUrl}/signup#token=…`, on desktop or phone.
- API: `POST /api/v1/signup-links {email, mediaServers?, requests?}`, each Plex grant with `plexHome` and `shareAtSignIn`, `GET /api/v1/signup-links`, `GET /api/v1/signup-links/{id}`, `POST /api/v1/signup-links/{id}/resend`, `DELETE /api/v1/signup-links/{id}`; the page's `GET` and `POST /api/v1/signup-links/by-token/{token}[/account]`.

## Driving it with fakeworld and playwright cli

Preconditions:

- A `home` run with doctor passing, its address set to `{nodes.home.browserUrl}` and email going to the `smtp` front, which the Scenario does at launch.
- The `{runId}-admin-desktop` session from the skill's Drive, and a second session for the person invited, opened with no saved state: `{runId}-lin-phone` from `browser/phone/playwright-cli.json`.

Steps:

- **Issue a link.** On Accounts choose `New Signup link`, enter `lin@example.test` and choose `Make the link`. The dialog reads `Emailed it to lin@example.test.` and the field `Signup link` holds `{nodes.home.browserUrl}/signup#token=…`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/accounts'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "New Signup link" })'
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop fill 'getByRole("dialog", { name: "New Signup link" }).getByRole("textbox", { name: "Email" })' "lin@example.test"
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("button", { name: "Make the link" })'
  $FW exec $RUN --proof signup-links/signup-link-issue -- $PW cli -s={runId}-admin-desktop screenshot --filename={runDir}/proof/signup-links/signup-link-issue/dialog.png
  $FW exec $RUN --proof signup-links/signup-link-issue -- $PW cli -s={runId}-admin-desktop --raw eval 'document.querySelector("input[readonly]").value'
  ```

- **Read the email.** The capture holds one `smtp.message` to `lin@example.test`, sent before the dialog says `Emailed it to`, so `list` finds it. `open` copies `message.eml`, `message.html` and `message.txt`; the text part holds the same link.

  ```sh
  $FW mail list $RUN --where 'to=["lin@example.test"]'
  $FW mail open $RUN <seq> --proof signup-links/signup-link-email
  ```

- **Join on the phone.** Open the link from the email in the phone session. The Invite reads `Ada Okafor invited you` and `You'll sign in as lin@example.test.` with no bar. Choose `Get started`; Name shows the `Chapters` bar with `Account` part-filled. Type `Lin Wei` in `Your name`, choose `Next: choose a PIN`, tap `8642` on the keypad twice. The phone has no authenticator of its own, so the map follows: `Here's where things are, Lin Wei` with Home, Search, Requests and Account. `Go to Home` opens the portal's Home with the tab bar `Tabs`.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-lin-phone open --config={runDir}/browser/phone/playwright-cli.json '<link from message.txt>'
  $FW exec $RUN --proof signup-links/signup-join-phone -- $PW cli -s={runId}-lin-phone screenshot --filename={runDir}/proof/signup-links/signup-join-phone/welcome.png
  $FW exec $RUN -- $PW cli -s={runId}-lin-phone click 'getByRole("button", { name: "Get started" })'
  $FW exec $RUN -- $PW cli -s={runId}-lin-phone fill 'getByRole("textbox", { name: "Your name" })' "Lin Wei"
  $FW exec $RUN -- $PW cli -s={runId}-lin-phone click 'getByRole("button", { name: "Next: choose a PIN" })'
  $FW exec $RUN -- $PW cli -s={runId}-lin-phone run-code 'async page => { const keypad = page.getByRole("group", { name: "Keypad" }); for (const d of "86428642") { await keypad.getByRole("button", { name: d, exact: true }).click(); } }'
  $FW exec $RUN --proof signup-links/signup-join-phone -- $PW cli -s={runId}-lin-phone screenshot --filename={runDir}/proof/signup-links/signup-join-phone/map.png
  $FW exec $RUN -- $PW cli -s={runId}-lin-phone click 'getByRole("button", { name: "Go to Home" })'
  $FW exec $RUN --proof signup-links/signup-join -- $PW cli -s={runId}-lin-phone screenshot --filename={runDir}/proof/signup-links/signup-join/portal.png
  ```

- **See it used.** Accounts lists `Lin Wei` as a Member and the pending list no longer holds the link. Opening the link again in the phone session reads the signed-in visitor sentence; after `Sign out` it reads the used-link card.

  ```sh
  $FW exec $RUN --proof signup-links/signup-join -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/accounts'
  $FW exec $RUN --proof signup-links/signup-link-pending -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/signup-links'
  ```

- **Offer request settings.** Post a link with a grant, read it pending, send it again, then use it and read the Member's settings.

  ```sh
  $FW exec $RUN --proof signup-links/signup-link-request-grant -- curl -sS -X POST -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' '{nodes.home.url}/api/v1/signup-links' -d '{"email":"noor@example.test","requests":{"autoApprove":true,"limits":[{"contentType":"movie","weekly":3}]}}'
  $FW exec $RUN --proof signup-links/signup-link-request-grant -- curl -sS -X POST -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/signup-links/<id>/resend'
  $FW exec $RUN --proof signup-links/signup-link-request-grant -- curl -sS -X POST -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' '{nodes.home.url}/api/v1/signup-links' -d '{"email":"kit@example.test","requests":{"autoApprove":false,"limits":[{"contentType":"movie","weekly":101}]}}'
  $FW exec $RUN --proof signup-links/signup-link-request-grant -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/accounts/<account id>/requests'
  ```

- **Withdraw and resend.** Issue a link for `alan@example.test`, then from its `Actions for alan@example.test` menu choose `Send again`. The dialog `Send a new Signup link?` reads `A new link goes to alan@example.test, and the old one stops working.`; confirm `Send again` and a second email arrives, and the first link's page reads `This link was replaced or cancelled. Ask Ada Okafor whether they sent a new one.` `Withdraw` empties the list.

## Gotchas

- The tab keeps the link's token in `sessionStorage` from the first visit until the PIN redeems it, so a fresh session opens the link only from its full `#token=` address.
- The Passkey step reads the device's own authenticator, which a phone session from the run's config doesn't have; a Chromium session with a CDP virtual authenticator (`transport: internal`) shows it.

- The link is built on the configured address, `{nodes.home.browserUrl}`, never the Node's IP. Open it in a Chromium session from the run's config, whose host-resolver rules resolve `home.localhost`.
- The token sits in the fragment, so it never shows in a request log. Read it from the dialog's field or from `message.txt`.
- `mail wait` waits for a record after the last step's start, and SlipStream sends the email before the dialog answers, so after the click use `mail list`.
- The launch makes Grace through a Signup link before it saves the email setting, so the `mail` capture starts empty.
- Issuing a link is a Reconfirmed action. A session signed in under 15 minutes ago is confirmed; an older one gets the `Confirm it's you` dialog ([re-confirm](./reconfirm.md)).
- `signup-link-address` needs a Controller with no address: run it on `single-machine`, which has no Members, so the world leaves the address unset.
