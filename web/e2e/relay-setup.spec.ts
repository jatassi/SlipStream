import type { Locator, Page } from "@playwright/test";
import { z } from "zod";

import { node } from "../harness/manifest.ts";
import { type World, expect, test } from "./fixtures.ts";
import { passkeyAsPlayer } from "./player-passkey.ts";
import { ok, portalName, wantPortalAndPlex } from "./relay.ts";

test.use({ scenario: "remote-relay", at: "atlas" });
test.describe.configure({ timeout: 600_000 });

// The dialog reads its steps again every recheck, and a certificate takes
// Pebble's validation through the relay.
const settled = { timeout: 180_000 };

const roleBoard = z.object({ basis: z.string() });
const certificate = z.object({ stage: z.string(), cause: z.string().optional() });

/** atlas's Plex and its UI and portal wanted, and Relaying on no Node, so the dialog gives it. */
async function nothingRelayed(world: World) {
  const relay = node(world.manifest, "relay-fra").nodeId;
  const { basis } = roleBoard.parse(await ok(world, "GET", "/api/v1/nodes/roles"));
  await ok(world, "PUT", "/api/v1/nodes/roles", {
    basis,
    set: [{ nodeId: relay, roles: [] }],
  });
  await wantPortalAndPlex(world);
}

const current = (steps: Locator) => steps.locator('[aria-current="step"]');

/**
 * The red Needs a relay card's button opens the dialog. The phone shell
 * shows the card as a row whose sheet holds the button.
 */
async function openSetup(page: Page) {
  if (test.info().project.name.endsWith("-phone")) {
    const card = page.getByRole("button", { name: /^Needs a relay\s\S/u });
    await expect(card).toBeVisible(settled);
    await card.click();
  }
  const setUp = page.getByRole("button", { name: "Set up a Relay Node", exact: true });
  await expect(setUp).toBeVisible(settled);
  await setUp.click();
  const dialog = page.getByRole("dialog", { name: "Set up a Relay Node" });
  return {
    dialog,
    steps: dialog.getByRole("list", { name: "Set up a Relay Node" }),
  };
}

/** Steps 1 to 4: relay-fra gets Relaying, both routes go through it, and the name names only relay-fra. */
async function relayBothRoutes(page: Page) {
  const { dialog, steps } = await openSetup(page);
  await dialog.getByRole("radio", { name: /^relay-fra\b/u }).check();
  await dialog.getByRole("button", { name: "Give relay-fra the Relaying Role" }).click();
  await page
    .getByRole("dialog", { name: "Review the change" })
    .getByRole("button", { name: "Apply" })
    .click();
  await expect(current(steps)).toContainText("Choose what goes through it", settled);

  await dialog.getByRole("checkbox", { name: "SlipStream UI and portal" }).check();
  await dialog.getByRole("checkbox", { name: "Plex" }).check();
  await dialog.getByRole("button", { name: "Save", exact: true }).click();
  await expect(current(steps)).toContainText("Set the name's DNS records", settled);

  await dialog.getByRole("textbox", { name: "Name" }).fill(portalName);
  await current(steps).getByRole("button", { name: "Save" }).click();
  await expect(current(steps)).toContainText("Get the certificate", settled);
  return dialog;
}

/**
 * SlipStream adds the relay's URL to Plex's custom server access URLs once
 * Plex goes through the relay, then the Admin gets the certificate and uses
 * the name as the Address.
 */
async function finish(world: World, dialog: Locator) {
  const steps = dialog.getByRole("list", { name: "Set up a Relay Node" });
  await expect(steps.getByRole("listitem").filter({ hasText: "Add it to Plex" })).toContainText(
    ", done:",
    settled,
  );
  await dialog.getByRole("button", { name: "Accept and get the certificate" }).click();
  await expect
    .poll(async () => {
      const { stage, cause } = certificate.parse(await ok(world, "GET", "/api/v1/certificates"));
      return cause === undefined ? stage : `${stage}: ${cause}`;
    }, settled)
    .toBe("valid");
  await dialog
    .getByRole("button", { name: `Use https://${portalName} as your Address` })
    .click(settled);
  await expect(steps.getByRole("listitem").last()).toContainText(", done: Done", settled);
  await expect(current(steps)).toHaveCount(0);
}

// The Admin walks Set up a Relay Node to Done from the Needs a relay card,
// since atlas's router shows it behind carrier-grade NAT: relay-fra gets
// Relaying, the UI and portal and Plex go through it, the name's records
// name only relay-fra, Pebble issues the certificate and Plex lists
// relay-fra's URLs.
// A player then reaches the portal at the name through the outside dialer,
// trusting Pebble's root, and registers and signs in with a passkey there.
test(
  "the Admin sets up a Relay Node to Done, and a player registers a passkey at its name",
  { tag: "@cdp" },
  async ({ adminPage: page, world, playwright }) => {
    await nothingRelayed(world);
    await page.goto("/nodes/remote-access");
    await finish(world, await relayBothRoutes(page));

    await passkeyAsPlayer(playwright.chromium, world.manifest, "phone", portalName, world.admin());
    const arrivals = await world.fw
      .capture("outside-connections")
      .list({ where: { player: "phone", node: "relay-fra" } });
    expect(arrivals.length, "the player's connections that reached relay-fra").toBeGreaterThan(0);
  },
);
