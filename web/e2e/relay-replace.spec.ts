import { node } from "../harness/manifest.ts";
import { type World, expect, test } from "./fixtures.ts";
import { ok, portalName, readRelaySetup, wantPortalAndPlex } from "./relay.ts";
import { isPhone } from "./shell.ts";

test.use({ scenario: "remote-relay-move", at: "atlas" });
test.describe.configure({ timeout: 300_000 });

const settled = { timeout: 120_000 };

const seats = async (world: World) => {
  const { holder, draining } = await readRelaySetup(world);
  return { holder: holder?.name, draining: draining?.name };
};

// relay-fra relays the UI and portal at a name fake-dns answers with
// relay-fra's address. The Admin replaces it with relay-ams from its Relay
// section: relay-fra keeps forwarding while DNS still names it, until the
// Admin stops it, and relay-ams is then the one Relay Node.
test("Replace relay moves Relaying to the new server, and Stop the old relay ends the move", async ({
  adminPage: page,
  world,
}) => {
  const portal = await wantPortalAndPlex(world);
  await ok(world, "PATCH", `/api/v1/remote-access/exposures/${portal}`, {
    relayed: true,
  });
  await ok(world, "PUT", "/api/v1/certificates/name", { name: portalName });
  await expect
    .poll(async () => (await readRelaySetup(world)).candidates.map(({ name }) => name), settled)
    .toContain("relay-ams");

  await page.goto(`/nodes/${node(world.manifest, "relay-fra").nodeId ?? ""}/relay`);
  await page.getByRole("button", { name: "Replace relay" }).click();
  const dialog = page.getByRole("dialog", { name: "Replace the Relay Node" });
  await expect(dialog.getByRole("radio", { name: /^relay-fra\b/u })).toHaveCount(0);
  await dialog.getByRole("radio", { name: /^relay-ams\b/u }).check();
  await dialog.getByRole("button", { name: "Move the Relaying Role to relay-ams" }).click();
  await page
    .getByRole("dialog", { name: "Review the change" })
    .getByRole("button", { name: "Apply" })
    .click();
  await expect
    .poll(() => seats(world), settled)
    .toEqual({ holder: "relay-ams", draining: "relay-fra" });
  await dialog.getByRole("button", { name: "Close", exact: true }).click();
  await expect(dialog).toHaveCount(0);

  // On phone the move's callout is a row that opens a sheet holding its button.
  if (isPhone(page)) {
    await page.getByRole("button", { name: /^Moving\b/u }).click(settled);
  }
  await page.getByRole("button", { name: "Stop the old relay" }).click(settled);
  await page.getByRole("button", { name: "Stop forwarding on relay-fra" }).click();
  await expect
    .poll(() => seats(world), settled)
    .toEqual({ holder: "relay-ams", draining: undefined });
  await expect(page.getByText("relay-fra isn't a Relay Node now.")).toBeVisible(settled);
});
