import type { Page } from "@playwright/test";
import { z } from "zod";

import { front, node } from "../harness/manifest.ts";
import { type World, expect, expectAccessible, test } from "./fixtures.ts";
import { ok } from "./relay.ts";
import { isPhone } from "./shell.ts";

test.use({ scenario: "remote-ipv6-only", at: "atlas" });
test.describe.configure({ timeout: 300_000 });

const checked = { timeout: 120_000 };

/**
 * Plex wanted at plex.v6only.localhost, which has an AAAA record and no A
 * record, with atlas opening router ports automatically. The AAAA offers
 * IPv6 with the switch off too, so atlas opens the pinhole now.
 */
async function wantPlexOverIPv6(world: World) {
  const atlas = node(world.manifest, "atlas").nodeId;
  await ok(world, "PATCH", `/api/v1/remote-access/nodes/${atlas}/settings`, {
    values: { "reachability.mapPorts": true },
  });
  const { port } = new URL(front(world.manifest, "plex", "atlas"));
  const { servers } = z
    .object({ servers: z.array(z.object({ id: z.string() })) })
    .parse(await ok(world, "GET", "/api/v1/media-servers"));
  await ok(world, "POST", "/api/v1/remote-access/exposures", {
    kind: "media-server",
    serverId: servers[0]?.id,
    public: `http://plex.v6only.localhost:${port}`,
  });
  await world.fw
    .capture("gateway-requests")
    .wait({ where: { protocol: "pcp", op: "map", family: "ipv6" }, after: 0, timeout: 60_000 });
}

const plex = (page: Page) => page.getByRole("region", { name: "Plex" });

const hops = (page: Page) => plex(page).getByRole("list", { name: "Hops of Plex" });

const hopChecks = (page: Page, title: string) =>
  isPhone(page)
    ? page.getByRole("dialog", { name: title })
    : page.getByRole("complementary", { name: title });

async function expectVerdict(page: Page, verdict: string) {
  await expect(plex(page).getByRole("button", { name: verdict, exact: true })).toBeVisible(checked);
}

test("IPv6 is enough turns on from the Origin hop through the confirm dialog, folds Plex's route as IPv6 only, and turns off from the route menu", async ({
  adminPage: page,
  world,
}) => {
  await wantPlexOverIPv6(world);
  await page.goto("/nodes/remote-access");
  await expectVerdict(page, "Needs a relay");

  await hops(page)
    .getByRole("button", { name: /^Origin\b/u })
    .click();
  const origin = hopChecks(page, "Origin · Plex");
  await origin.getByRole("switch", { name: "IPv6 is enough" }).click();
  const confirm = page.getByRole("dialog", { name: "Turn on IPv6 is enough for Plex?" });
  await expect(confirm.getByRole("paragraph")).not.toHaveCount(0);
  await expectAccessible(page);
  await confirm.getByRole("button", { name: "Turn on", exact: true }).click();
  await expect(confirm).toHaveCount(0);

  await expectVerdict(page, "Reachable");
  await expect(hops(page)).toHaveCount(0);
  await expect(plex(page).getByRole("button", { name: "Not tested", exact: true })).toHaveCount(0);
  await expect(plex(page).getByRole("button", { name: "IPv6 only", exact: true })).toBeVisible();

  await plex(page).getByRole("button", { name: "Plex actions" }).click();
  const toggle = page.getByRole("menuitemcheckbox", { name: /^IPv6 is enough/u });
  await expect(toggle).toBeChecked();
  await toggle.click();
  await expectVerdict(page, "Needs a relay");
});
