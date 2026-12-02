import { z } from "zod";

import { type World, expect } from "./fixtures.ts";

/** The relay Scenarios' name for the UI and portal, which fake-dns answers with relay-fra's addresses. */
export const portalName = "slipstream.relay.localhost";

export async function ok(world: World, method: string, path: `/api/v1/${string}`, body?: unknown) {
  const answer = await world.api(method, path, body);
  expect(answer.status, `${method} ${path}`).toBeLessThan(300);
  return answer.body;
}

const seat = z.object({ name: z.string() }).nullable();
const relaySetup = z.object({
  holder: seat,
  draining: seat,
  candidates: z.array(z.object({ name: z.string() })),
});

export const readRelaySetup = async (world: World) =>
  relaySetup.parse(await ok(world, "GET", "/api/v1/remote-access/relay-setup"));

/**
 * The UI and portal and atlas's Plex wanted, Plex at the home's carrier
 * address on Plex's own port, which nothing outside reaches. Checking Plex
 * reads each Node's network, which offers the servers with a public IPv4
 * address as Relay Nodes. It answers the UI and portal's Exposure id.
 */
export async function wantPortalAndPlex(world: World): Promise<string> {
  const { suggestions } = z
    .object({
      suggestions: z.array(z.object({ kind: z.string(), serverId: z.string().optional() })),
    })
    .parse(await ok(world, "GET", "/api/v1/remote-access"));
  const server = suggestions.find(({ kind }) => kind === "media-server")?.serverId;
  const exposure = z.object({ id: z.string() });
  const portal = exposure.parse(
    await ok(world, "POST", "/api/v1/remote-access/exposures", {
      kind: "ui-portal",
    }),
  );
  await ok(world, "POST", "/api/v1/remote-access/exposures", {
    kind: "media-server",
    serverId: server,
    public: "http://203.0.113.50:32400",
  });
  return portal.id;
}
