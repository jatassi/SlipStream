# Relay Node

A Relay Node is a paired server with a public IPv4 address that holds the Relaying Role and forwards players to routes at home that nothing outside can reach. Set up a Relay Node walks the Admin through choosing the server, giving it Relaying, choosing what goes through it, the name's DNS records, the certificate the Controller gets for that name, Plex's custom server access URLs and the Address, and every step reads where it stands from SlipStream, so closing the dialog keeps each step done. The relay never holds the certificate: a player's TLS ends on the Controller. Each Relay Node has a Relay section with what it forwards, its traffic and its listeners, Replace relay, and while Relaying moves to another server, what the move waits on and Stop the old relay.

## Sub-features

- `relay-setup-open` Nodes › Remote access's `Remote access options` menu offers `Set up a Relay Node…`, which opens the dialog `Set up a Relay Node` holding the list of the same name: one item per step, the first step not done marked `aria-current="step"` and each done step's name starting `Step <n>, done:`. A route that reads Needs a relay offers the same dialog from its card's `Set up a Relay Node` button. With no route needing one and no relay assigned, the dialog leads with `You don't need one. Every route is reachable.`
- `relay-setup-server` `Choose the server it runs on` lists each paired Node with a public IPv4 address as a radio `<name> · <IPv4>` in the group `Server`, with its caveats; with none it shows the VPS requirements, `Make a Join Code` and, when the Controller can't take a connection, a Node address field.
- `relay-setup-role` `Give <name> the Relaying Role` opens `Review the change`, whose `Apply` gives the Node Relaying. The step reads `<name> has the Relaying Role.` and is done once the relay is connected and listening on every port it forwards; a port it can't listen on reads `Free port <port> on <name>. Another program is using it.`
- `relay-setup-routes` `Choose what goes through it` has one checkbox per route set up for use away from home, ticked to start where the route needs a relay, and `Save`; `Add a port` opens the named port form (transport, public port, Node, local address). `PATCH /api/v1/remote-access/exposures/{id}` with `{"relayed":true}` is the same change.
- `relay-setup-dns` with the UI and portal ticked, `Set the name's DNS records` saves `Name` (`PUT /api/v1/certificates/name`), shows the A and AAAA records to set as read-only fields with copy buttons, what relay-fra's own lookup found, and `<name> names only <relay>.` once it does; `GET /api/v1/remote-access/relay-setup` answers `dns.verdict` `only`.
- `relay-setup-certificate` `Get the certificate` shows Let's Encrypt's terms link and `Accept and get the certificate` (`POST /api/v1/certificates/terms`), then the stage from `GET /api/v1/certificates`: `waiting-for-name` until the relay's lookup and listeners pass the name gate, `ordering`, then `valid` with `The certificate for <name> is valid until …`. `Use another CA or your own certificate` holds the other sources. (P-351)
- `relay-setup-plex` `Add it to Plex` shows, while SlipStream's write to Plex is off, `Custom server access URLs` holding relay-fra's IPv4 and IPv6 URLs to add by hand; once Plex lists them and Remote access checks Plex again, the step reads `Plex lists relay-fra's address.`
- `relay-setup-address` `Use the name as your Address` offers `Use https://<name> as your Address` once the certificate is valid, and then reads `Your Address is https://<name>.`; `Done` is done once every step is.
- `relay-portal` a player reaches `https://<name>` through relay-fra: the certificate chains to the CA's root and names the name, the portal signs in with the PIN, offers `Sign in faster here with a passkey`, registers one (201) and signs in with it (200), and fake-outside records the player's connections arriving at relay-fra. (P-351)
- `relay-section` Nodes › relay-fra › `Relay` (`/nodes/<id>/relay`) shows the tray `Routes` with the table `Routes through relay-fra` (route, public port, where it goes, connections and rates), `This month (UTC)` and `Last 30 days`, the listeners per port and family under `Details`, and `Replace relay`; `GET /api/v1/nodes/{id}/relay` answers the same. The Node's Relaying reads `Holding <n> routes`, one per relayed route and at least one.
- `relay-replace` `Replace relay` opens `Replace the Relay Node`, whose servers leave out relay-fra; `Move the Relaying Role to relay-ams` and the Review's `Apply` make relay-ams the holder and relay-fra Draining (`GET /api/v1/remote-access/relay-setup` answers `holder` relay-ams, `draining` relay-fra). relay-fra keeps forwarding while the name's records still name it.
- `relay-move` during a move the Relay section leads with the `Moving` callout `Moving the relay to relay-ams`, what it waits on (the DNS records, plex.tv listing relay-ams's URL) and `Stop the old relay`, whose confirm `Stop forwarding on relay-fra` writes relay-fra's Relaying off; the move ends and `draining` is empty. On phone the callout is a row that opens a sheet holding the button.

## How to get to it (user POV)

- Desktop shell: Nodes › `Remote access` › `Remote access options` › `Set up a Relay Node…`, or a Needs a relay card's `Set up a Relay Node`. A Relay Node's page tab `Relay`, `/nodes/<id>/relay`, holds `Replace relay`. A Nodes Health item for an offline relay links `Replace relay`.
- Phone shell: the same menu on the pushed `Remote access` page; the dialog is a sheet. A Node's section list holds `Relay`; the move's callout is a row that opens a sheet.
- A player: `https://<name>` through the outside dialer, as the Scenario's player.
- API (Admin): `GET /api/v1/remote-access/relay-setup`, `PATCH /api/v1/remote-access/exposures/{id}` (`relayed`), `POST /api/v1/remote-access/exposures` (`kind` `named-port`), `POST /api/v1/remote-access/exposures/{id}/plex-urls`, `GET /api/v1/certificates`, `PUT /api/v1/certificates/name`, `PUT /api/v1/certificates/source`, `PUT /api/v1/certificates/files`, `POST /api/v1/certificates/terms`, `GET /api/v1/nodes/{id}/relay`, `PUT /api/v1/nodes/roles`, `POST /api/v1/nodes/{id}/write-offs`.
- Host CLI: none.

## Driving it with fakeworld, curl and playwright cli

Preconditions:

- A `remote-relay` run for the setup and the portal, or `remote-relay-move` for Replace relay, with doctor passing, and the `{runId}-admin-desktop` session open. `A` below is `curl -sS -H 'X-Api-Key: {apiKey}' -H 'Content-Type: application/json'`.
- Both Scenarios join relay-fra holding Relaying. For the setup walk, take it off first, so the dialog gives it, and want the UI and portal and Plex at the home's carrier address, which nothing outside reaches; checking Plex reads each Node's network, which is what lists the servers in the first step:

  ```sh
  BASIS=$($FW exec $RUN -- $A '{nodes.atlas.url}/api/v1/nodes/roles' | jq -r .basis)
  $FW exec $RUN -- $A -X PUT --data-binary "{\"basis\":\"$BASIS\",\"set\":[{\"nodeId\":\"{nodes.relay-fra.nodeId}\",\"roles\":[]}]}" '{nodes.atlas.url}/api/v1/nodes/roles'
  $FW exec $RUN -- $A -X POST -d '{"kind":"ui-portal"}' '{nodes.atlas.url}/api/v1/remote-access/exposures'
  $FW exec $RUN -- $A -X POST -d '{"kind":"media-server","serverId":"<Plex id from GET /remote-access suggestions>","public":"http://203.0.113.50:32400"}' '{nodes.atlas.url}/api/v1/remote-access/exposures'
  ```

Steps:

- **Walk the dialog.** Open `{nodes.atlas.browserUrl}/nodes/remote-access`, then `Remote access options`, `Set up a Relay Node…`. Check `relay-fra · 198.51.100.8`, `Give relay-fra the Relaying Role`, `Apply`; tick `SlipStream UI and portal` and `Plex`, `Save`; type `slipstream.relay.localhost` in `Name`, `Save`. Snapshot the list after each step: the current step moves to the next.

  ```sh
  $FW exec $RUN --proof relay/relay-setup-role -- $A '{nodes.atlas.url}/api/v1/remote-access/relay-setup'
  $FW exec $RUN --proof relay/relay-setup-dns -- $A '{nodes.atlas.url}/api/v1/certificates'
  ```

- **Add the URLs in Plex.** Read `Custom server access URLs`, play the Admin's own edit in Plex, close the dialog, `Run again`, and reopen it: `Add it to Plex` is done.

  ```sh
  $FW cue $RUN plex-set-prefs '{"customConnections":"<the field's value>"}'
  ```

- **Certificate and Address.** `Accept and get the certificate`; once the stage is `valid`, `Use https://slipstream.relay.localhost as your Address`. The last item reads `Step 8, done: Done`.
- **The portal as a player.** The browser tier's `web/e2e/relay-setup.spec.ts` drives this: it verifies the served chain against fake-acme's `GET /roots/0`, pins the leaf's SPKI in a Chromium that reaches the outside dialer as the player `phone`, and registers and uses a passkey at `https://slipstream.relay.localhost`. Proof from the run:

  ```sh
  $FW outside-connections list $RUN --where player=phone --where node=relay-fra
  ```

- **Replace relay** on `remote-relay-move`: relay the UI and portal (`PATCH …/exposures/<id>` `{"relayed":true}`) and set the name, wait until `relay-setup`'s `candidates` list relay-ams, then on `{nodes.atlas.browserUrl}/nodes/{nodes.relay-fra.nodeId}/relay` choose `Replace relay`, check `relay-ams · 192.0.2.80`, `Move the Relaying Role to relay-ams`, `Apply`, `Close`. `Stop the old relay`, then `Stop forwarding on relay-fra`.

  ```sh
  $FW exec $RUN --proof relay/relay-replace -- $A '{nodes.atlas.url}/api/v1/remote-access/relay-setup'
  $FW exec $RUN --proof relay/relay-section -- $A '{nodes.atlas.url}/api/v1/nodes/{nodes.relay-fra.nodeId}/relay'
  ```

## Gotchas

- A Needs a relay card needs atlas's class to read carrier-grade NAT, which takes the gateway's WAN address from UPnP. `remote-relay`'s home router answers UPnP, so with no Node holding Relaying its routes read Needs a relay; `remote-relay-move`'s lists no `mapping`, so there the setup opens from the page menu.
- The certificate's name gate wants relay-fra listening on 443 in every family it has an address in. relay-fra's scripted network has a global IPv6, so on a host whose kernel has no IPv6 the relay binds IPv4 alone and the stage stays `waiting-for-name` with the DNS step reading `only`. Drive `relay-setup-certificate` and `relay-portal` on a host with IPv6, or prove the rest with `PUT /api/v1/certificates/files` and your own pair.
- No candidate shows until a wanted route's check has read each Node's network. The UI and portal alone with no Address is skipped and reads nothing, so want Plex too.
- The setup's DNS step answers `only` because fake-dns names `slipstream.relay.localhost` with relay-fra's addresses. A Replace's move waits on DNS until you stop the old relay, since no cue renames the name to relay-ams.
- Chromium can't sign in to a SOCKS5 proxy and sends a `.localhost` name past any proxy. The browser spec's `web/e2e/player.ts` greets the outside dialer as the player and passes `<-loopback>` as the proxy bypass.
