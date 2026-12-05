# Portal notifications

A Member hears about their own Requests and the Requests they follow: an Admin approved one, with what was left out and the note, or denied it, a season or the whole Request is ready to watch, an Admin removed it before it was done, a Request they followed is now theirs, or one is taking longer than usual. Each notice reaches the Member's notifications list behind the portal's bell, live, and, for the kinds they keep on, their built-in Email and their own connections. Ready to watch waits `requests.readyWait`, so seasons that land inside it arrive as one notice. A Member's connections send only to public addresses unless the Admin allows the local network, and one Health item reports Members' Emails stopped by the mail server. Admins get a link from Requests settings to each connection's New Request switch.

## Sub-features

- `portal-notifications-approved` with Kim following Lin's Pending Harbor Nights, Ada approves it keeping season 1 with a note: Lin's list gains `Ada Okafor approved your Request for Harbor Nights` with `Ada Okafor left out season 2.` and the quoted note, Kim's gains `Ada Okafor approved Lin Park's Request for Harbor Nights`, and nobody else's list changes. Lin's Email has Approved off, so the `mail` capture holds nothing for her (P-340).
- `portal-notifications-bell` the portal bell sits in the desktop top bar and the phone bar. Its name reads `Notifications, 1 unread` once the approval lands, with no reload; opening it shows the list `Notifications`, newest first, and clears the count, and a second tab's count clears too. A row opens the Request's page, and `Notification settings` opens Your Account at Notifications (P-319).
- `portal-notifications-seasons` Sam's The Lantern Keepers lands seasons 1 and 2 inside the 10-minute wait while the specials are held: one notice, `Seasons 1 and 2 of The Lantern Keepers are ready to watch`, reaches Sam's and Lin's lists, Sam's Discord at the sink and both Emails. Once the specials land, `The Lantern Keepers is ready to watch` follows with `That's everything you requested.` for Sam and `That's everything Sam Reyes requested.` for Lin (P-340).
- `portal-notifications-email` a Member's email has the notice's title as its subject and heading, the button `Open in Plex` when the Media Server lists the Work, a plain-text part, and the footer `You get these emails about Requests you made or follow. Turn them off in Your Account.` (P-340).
- `portal-notifications-removed` Ada's delete of Sam's Delayed Meadowlark gives Sam `Ada Okafor removed your Request for Meadowlark` with `You can request it again.` and Lin `Ada Okafor removed Sam Reyes's Request for Meadowlark` with `You can request it yourself.` A delete of the Available The Quiet Orchard gives no list a row (P-340).
- `portal-notifications-passed-on` with Noor following Lin's Pending Long Division, Lin's cancel gives Noor `The Request for Long Division is now yours` with `Lin Park canceled it.`, and Lin's list nothing. Noor's Email is off, so no email goes (P-340).
- `portal-notifications-account` Your Account's `Notifications` section holds `Email`, with the switches `Approved`, `Denied`, `Ready to watch`, `Removed by an Admin` and `Passed to you`, and `Connections`, with Sam's Discord, its state line, `Edit` and `Delete`. `Add a connection` opens the dialog of nine providers, then the form with `What to send`, Test and Save; `Delete` asks `Delete Discord 'Family'?` with `Keep connection` and `Delete connection` (P-316, P-339).
- `portal-notifications-connections-api` Sam's `createMyConnection` of a second Discord named `Discord` answers `notification_field_refused` on `name`, a Custom Script answers `notification_provider_not_offered`, a Test of a saved and an unsaved connection reaches the sink, and the Admin's `listNotificationConnections` lists none of Sam's connections (P-339).
- `portal-notifications-private` Kim's Webhook to `http://192.168.1.20:8123/hook` reads `Paused. 192.168.1.20 is on a private network, and SlipStream sends Member messages only to public addresses. An Admin can let Member connections send to your local network.` once a notice reaches it, and Health shows nothing for it. Ada turns on `Let Member connections send to your local network`, and the row no longer reads Paused (P-339).
- `portal-notifications-mail-paused` with `smtp-auth-failure` on, the Members' Emails pause one at a time and read `Paused. The mail server didn't accept SlipStream's sign-in. Emails start again once an Admin fixes it.`, and Health shows the Error `Emails to Members are paused` with `Open Email`. With the cue off, saving the mail settings clears the item and sends each paused Email.
- `portal-notifications-admin` Settings > Requests holds `Wait before sending Ready to watch` under Details and the link `Notifications for new Requests` to Settings > Notifications, where each Admin connection has a `New Request` switch; Settings > Notifications' `Delivery` holds `Let Member connections send to your local network` with its help line; and Clear History's dialog says every Member's notifications are emptied too (P-181, P-295).
- `portal-notifications-joining` Jo, joining from a Signup link with mail set up, reads the step `Hear about your Requests` after PIN and Passkey with `Email me at jo@example.test` on; Next makes Jo's Email with every switch on, read back from `GET /api/v1/account/notifications/connections`.

## How to get to it (user POV)

- Desktop shell, in the portal: the bell in the top bar, and `Account`, then the `Notifications` section. Phone shell: the bell among the portal bar's actions, opening a sheet, and the `Account` tab.
- An Admin in the portal: the same bell, over their own Requests and the ones they follow. The app's Your Account has no Notifications section.
- The Admin's lines: Settings > Requests (`/settings/requests`), Settings > Notifications (`/settings/notifications`), Health (`/health`) and History's Clear.
- API, with a Member's session cookie: `GET /api/v1/account/notifications?before=&limit=`, `POST /api/v1/account/notifications/seen`, `GET /api/v1/account/notifications/providers`, `GET` and `POST /api/v1/account/notifications/connections`, `POST /api/v1/account/notifications/connections/test`, `PATCH` and `DELETE /api/v1/account/notifications/connections/{id}`, `POST /api/v1/account/notifications/connections/{id}/test`, `PATCH /api/v1/account/notifications/email`, `POST /api/v1/account/notifications/email/test`.
- API, as the Admin: `PUT /api/v1/requests/settings` (`requests.readyWait`), `PATCH /api/v1/notifications/settings` (`notifications.memberLocal`), `GET /api/v1/system/health`, `PATCH /api/v1/mail/settings`.
- Live events: `notifications.my-changed` on a Member's stream, `history.cleared` on every stream.
- Host CLI: none.

## Driving it with fakeworld and playwright cli

Preconditions:

- A fresh `requests` run with doctor passing: `dist/fakeworld start --binary dist/slipstream --scenario requests --run-dir $RUN`. The steps change the queue, so run them in this order on one run.
- The `{runId}-admin-desktop` session from the skill's Drive, signed in as Ada.
- Member sessions as in [member portal](./member-portal.md): `{runId}-sam-desktop`, `{runId}-sam-phone`, `{runId}-lin-desktop`, and a second Lin tab, `{runId}-lin-desktop-2`.
- A cookie jar per Account, as in [requests](./requests.md): Ada 2468, Sam 1357, Lin 9753, Noor 8642, Kim 4826. Ada approves and deletes with her jar, not the API key, so each notice names her; one made with the API key reads `An Admin`.
- `SINK` is the Controller's sink front: `SINK=$(jq -r '.fronts[] | select(.target == "notify-sink" and .node == "home").url' $RUN/manifest.json)`.

Steps:

- **Kim follows, Ada approves trimmed.** Capture Lin's stream, have Kim follow Harbor Nights (`<id>` from `GET /api/v1/requests?view=pending`), and keep both Lin tabs on the portal. Ada approves season 1 with a note.

  ```sh
  $FW sse capture $RUN --as lin@example.test
  $FW exec $RUN -- curl -sS -X PUT -b {runDir}/kim.jar '{nodes.home.url}/api/v1/account/requests/<id>/following'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop goto '{nodes.home.browserUrl}/portal'
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop-2 goto '{nodes.home.browserUrl}/portal'
  $FW exec $RUN -- curl -sS -b {runDir}/ada.jar -H 'Content-Type: application/json' -d '{"picks":{"levels":["1002001"],"items":[]},"reason":"Season 2 comes later."}' '{nodes.home.url}/api/v1/requests/<id>/approve'
  $FW exec $RUN --proof portal-notifications/portal-notifications-approved -- curl -sS -b {runDir}/lin.jar '{nodes.home.url}/api/v1/account/notifications'
  $FW exec $RUN --proof portal-notifications/portal-notifications-approved -- curl -sS -b {runDir}/kim.jar '{nodes.home.url}/api/v1/account/notifications'
  $FW exec $RUN --proof portal-notifications/portal-notifications-approved -- curl -sS -b {runDir}/sam.jar '{nodes.home.url}/api/v1/account/notifications'
  $FW exec $RUN --proof portal-notifications/portal-notifications-approved -- $FW mail list $RUN --where 'to=["lin@example.test"]'
  ```

- **The bell, in two tabs.** Lin's bell reads `Notifications, 1 unread` in both tabs. Open it in the first, read the list, then the second tab's name.

  ```sh
  $FW exec $RUN --proof portal-notifications/portal-notifications-bell -- $PW cli -s={runId}-lin-desktop-2 snapshot 'getByRole("banner")' --filename={runDir}/proof/portal-notifications/portal-notifications-bell/before.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-lin-desktop click 'getByRole("button", { name: "Notifications, 1 unread" })'
  $FW exec $RUN --proof portal-notifications/portal-notifications-bell -- $PW cli -s={runId}-lin-desktop screenshot --filename={runDir}/proof/portal-notifications/portal-notifications-bell/open-desktop.png
  $FW exec $RUN --proof portal-notifications/portal-notifications-bell -- $PW cli -s={runId}-lin-desktop-2 snapshot 'getByRole("banner")' --filename={runDir}/proof/portal-notifications/portal-notifications-bell/after.aria.yml
  $FW exec $RUN --proof portal-notifications/portal-notifications-bell -- $FW sse list $RUN --as lin@example.test --event notifications.my-changed
  ```

  Click the row and read the address, `/portal/requests/<id>`. Repeat on `{runId}-sam-phone` once Sam has a row: the bell opens a sheet whose header holds `Notification settings`.

- **Kim's Webhook pauses, then the local network is allowed.** Kim's row reads paused after the approval reached it; Ada's Health lists nothing for it. Turn `notifications.memberLocal` on and read Kim's row again.

  ```sh
  $FW exec $RUN --proof portal-notifications/portal-notifications-private -- curl -sS -b {runDir}/kim.jar '{nodes.home.url}/api/v1/account/notifications/connections'
  $FW exec $RUN --proof portal-notifications/portal-notifications-private -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system/health'
  $FW exec $RUN -- curl -sS -X PATCH -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{"values":{"notifications.memberLocal":true}}' '{nodes.home.url}/api/v1/notifications/settings'
  $FW exec $RUN --proof portal-notifications/portal-notifications-private -- curl -sS -b {runDir}/kim.jar '{nodes.home.url}/api/v1/account/notifications/connections'
  ```

- **Seasons inside the wait, then the whole Request.** Wait for Sam's Discord message at the sink, read both lists and the emails, then clear `specials-held` and wait again.

  ```sh
  SEQ=$($FW notify wait $RUN --where profile=discord --where status=200 --timeout 20m | jq .seq)
  $FW notify open $RUN $SEQ --proof portal-notifications/portal-notifications-seasons
  $FW exec $RUN --proof portal-notifications/portal-notifications-seasons -- curl -sS -b {runDir}/lin.jar '{nodes.home.url}/api/v1/account/notifications'
  $FW exec $RUN --proof portal-notifications/portal-notifications-email -- $FW mail list $RUN --where 'to=["sam@example.test"]'
  $FW mail open $RUN <seq> --proof portal-notifications/portal-notifications-email
  $FW fault clear $RUN specials-held
  $FW notify wait $RUN --where profile=discord --where status=200 --after $SEQ --timeout 20m
  $FW exec $RUN --proof portal-notifications/portal-notifications-seasons -- curl -sS -b {runDir}/sam.jar '{nodes.home.url}/api/v1/account/notifications'
  ```

- **Mail refuses sign-in, Ada deletes Meadowlark.** Turn the cue on, delete Sam's Meadowlark (`<id>` from `GET /api/v1/requests?view=in-progress`), and poll Health until it reads the Error. Read Sam's Email row, turn the cue off and save the mail settings unchanged, then read Health and the capture.

  ```sh
  $FW cue $RUN smtp-auth-failure
  $FW exec $RUN -- curl -sS -X DELETE -b {runDir}/ada.jar '{nodes.home.url}/api/v1/requests/<id>'
  $FW exec $RUN --proof portal-notifications/portal-notifications-removed -- curl -sS -b {runDir}/lin.jar '{nodes.home.url}/api/v1/account/notifications'
  $FW exec $RUN --proof portal-notifications/portal-notifications-mail-paused -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system/health'
  $FW exec $RUN --proof portal-notifications/portal-notifications-mail-paused -- curl -sS -b {runDir}/sam.jar '{nodes.home.url}/api/v1/account/notifications/connections'
  $FW cue $RUN smtp-auth-failure '{"off": true}'
  $FW exec $RUN -- curl -sS -X PATCH -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json' -d '{}' '{nodes.home.url}/api/v1/mail/settings'
  $FW exec $RUN --proof portal-notifications/portal-notifications-mail-paused -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/system/health'
  $FW exec $RUN --proof portal-notifications/portal-notifications-mail-paused -- $FW mail list $RUN
  ```

  Then delete The Quiet Orchard (`view=available`) with Ada's jar and read that no list gained a row.

- **Passed to Noor.** Noor follows Lin's Long Division, and Lin cancels it.

  ```sh
  $FW exec $RUN -- curl -sS -X PUT -b {runDir}/noor.jar '{nodes.home.url}/api/v1/account/requests/<id>/following'
  $FW exec $RUN -- curl -sS -X DELETE -b {runDir}/lin.jar '{nodes.home.url}/api/v1/account/requests/<id>'
  $FW exec $RUN --proof portal-notifications/portal-notifications-passed-on -- curl -sS -b {runDir}/noor.jar '{nodes.home.url}/api/v1/account/notifications'
  ```

- **Sam's connections.** Add a Discord named `Family` at the sink, test it saved and unsaved, try a second `Discord` and a Custom Script, then read the Admin's list.

  ```sh
  $FW exec $RUN --proof portal-notifications/portal-notifications-connections-api -- curl -sS -b {runDir}/sam.jar -H 'Content-Type: application/json' --data-binary "{\"name\":\"Family\",\"provider\":\"discord\",\"on\":true,\"secrets\":{\"webhookUrl\":\"$SINK/api/webhooks/1180000000000000001/family-token\"}}" '{nodes.home.url}/api/v1/account/notifications/connections'
  $FW exec $RUN --proof portal-notifications/portal-notifications-connections-api -- curl -sS -X POST -b {runDir}/sam.jar '{nodes.home.url}/api/v1/account/notifications/connections/<id>/test'
  $FW exec $RUN --proof portal-notifications/portal-notifications-connections-api -- curl -sS -b {runDir}/sam.jar -H 'Content-Type: application/json' --data-binary "{\"name\":\"Draft\",\"provider\":\"discord\",\"secrets\":{\"webhookUrl\":\"$SINK/api/webhooks/1180000000000000002/draft-token\"}}" '{nodes.home.url}/api/v1/account/notifications/connections/test'
  $FW exec $RUN --proof portal-notifications/portal-notifications-connections-api -- curl -sS -b {runDir}/sam.jar -H 'Content-Type: application/json' --data-binary "{\"name\":\"Discord\",\"provider\":\"discord\",\"secrets\":{\"webhookUrl\":\"$SINK/api/webhooks/1180000000000000003/other-token\"}}" '{nodes.home.url}/api/v1/account/notifications/connections'
  $FW exec $RUN --proof portal-notifications/portal-notifications-connections-api -- curl -sS -b {runDir}/sam.jar -H 'Content-Type: application/json' -d '{"name":"Script","provider":"script"}' '{nodes.home.url}/api/v1/account/notifications/connections'
  $FW exec $RUN --proof portal-notifications/portal-notifications-connections-api -- curl -sS -H 'X-Api-Key: {apiKey}' '{nodes.home.url}/api/v1/notifications/connections'
  $FW notify list $RUN --where profile=discord
  ```

- **Your Account.** Open Sam's Notifications section on desktop and phone, open `Add a connection`, pick Discord, read the form, cancel, then `Delete` on `Family` and confirm.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop goto '{nodes.home.browserUrl}/portal/account#notifications'
  $FW exec $RUN --proof portal-notifications/portal-notifications-account -- $PW cli -s={runId}-sam-desktop snapshot 'getByRole("region", { name: "Notifications" })' --filename={runDir}/proof/portal-notifications/portal-notifications-account/section.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-sam-desktop click 'getByRole("button", { name: "Add a connection" })'
  $FW exec $RUN --proof portal-notifications/portal-notifications-account -- $PW cli -s={runId}-sam-desktop screenshot --filename={runDir}/proof/portal-notifications/portal-notifications-account/providers-desktop.png
  ```

- **The Admin's lines.** Read Settings > Requests, Settings > Notifications and History's Clear dialog as Ada, without clearing.

  ```sh
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop goto '{nodes.home.browserUrl}/settings/requests'
  $FW exec $RUN --proof portal-notifications/portal-notifications-admin -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/portal-notifications/portal-notifications-admin/requests.aria.yml
  $FW exec $RUN -- $PW cli -s={runId}-admin-desktop click 'getByRole("link", { name: "Notifications for new Requests" })'
  $FW exec $RUN --proof portal-notifications/portal-notifications-admin -- $PW cli -s={runId}-admin-desktop snapshot 'getByRole("main")' --filename={runDir}/proof/portal-notifications/portal-notifications-admin/notifications.aria.yml
  ```

- **Jo joins.** Make a Signup link for `jo@example.test` as in [member portal](./member-portal.md)'s Joining, walk to the step after Passkey, read it, choose Next, then read Jo's connections with Jo's session.

## Gotchas

- Ready to watch waits 10 minutes in this Scenario. Wait on the sink or poll the list rather than sleeping, and allow the wait plus a download.
- Lin's Email has Approved off and Noor's Email is off, so their missing emails are the proof, not a fault.
- The bell counts what arrived since the list was last opened. Read the count before opening the list in any tab of that Account.
- The Scenario's mail server requires sign-in, so its email setting holds a username, and `smtp-auth-failure` refuses that sign-in. A cue stays on until `{"off": true}`. A paused Email stays paused after the cue is off until the mail settings are saved.
- Kim's Webhook is an IP literal, so it is refused before any socket opens. Once `notifications.memberLocal` is on, nothing in the world listens at 192.168.1.20, so the row leaves Paused for a failing state rather than a sent one.
- `account/notifications/seen` and the Member connection ops belong to an Account. Drive them with a session cookie, never with the API key.
