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

async function openSetup(page: Page) {
  await page.getByRole("button", { name: "Remote access options" }).click();
  await page.getByRole("menuitem", { name: "Set up a Relay Node…" }).click();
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
 * Plex's write ships unmeasured, so the Admin adds the URLs in Plex by
 * hand, closes the dialog to run the check again, and reopens it where it
 * stood to get the certificate and use the name as the Address.
 */
async function finish(page: Page, world: World, dialog: Locator) {
  const urls = await dialog
    .getByRole("textbox", { name: "Custom server access URLs" })
    .inputValue();
  expect(urls).toContain("http://198.51.100.8:");
  await world.fw.cue("plex-set-prefs", { customConnections: urls });
  await dialog.getByRole("button", { name: "Close", exact: true }).click();
  await expect(dialog).toHaveCount(0);
  await page.getByRole("button", { name: "Run again", exact: true }).click();

  const { dialog: resumed, steps } = await openSetup(page);
  await expect(steps.getByRole("listitem").filter({ hasText: "Add it to Plex" })).toContainText(
    ", done:",
    settled,
  );
  await resumed.getByRole("button", { name: "Accept and get the certificate" }).click();
  try {
  await expect
    .poll(async () => {
      const { stage, cause } = certificate.parse(await ok(world, "GET", "/api/v1/certificates"));
      return cause === undefined ? stage : `${stage}: ${cause}`;
    }, settled)
    .toBe("valid");
  } catch (error) {
    const { readFile } = await import("node:fs/promises");
    for (const n of world.manifest.nodes as unknown as { name: string; log: string }[]) {
      const text = await readFile(n.log, "utf8").catch(() => "");
      console.log(`DEBUG ${n.name}`, text.split("\n").filter((l) => /certif|acme|challenge|tls|relay|WARN|ERROR/iu.test(l) && !/"level":"DEBUG"/u.test(l)).slice(-60).join("\n"));
    }
    const first = (world.manifest.nodes as unknown as { log: string }[])[0]?.log ?? "";
    const world_ = await readFile(first.replace(/nodes\/[^/]+$/u, "world.log"), "utf8").catch(() => "");
    console.log("DEBUG world", world_.split("\n").filter((l) => /validation|acme|pebble|WARN|ERROR/iu.test(l)).slice(-80).join("\n"));
    const { readdir } = await import("node:fs/promises");
    const runDir = first.replace(/\/nodes\/[^/]+$/u, "");
    console.log("DEBUG files", (await readdir(runDir, { recursive: true }).catch(() => [])).filter((f) => !String(f).includes("proof")).slice(0, 200).join(" "));
    for (const f of await readdir(runDir, { recursive: true }).catch(() => [] as string[])) {
      if (/acme|fakes?\/.*\.log$/u.test(String(f))) {
        const t = await readFile(`${runDir}/${String(f)}`, "utf8").catch(() => "");
        console.log(`DEBUG file ${String(f)}`, t.split("\n").slice(-40).join("\n"));
      }
    }
    throw error;
  }
  await resumed
    .getByRole("button", { name: `Use https://${portalName} as your Address` })
    .click(settled);
  await expect(steps.getByRole("listitem").last()).toContainText(", done: Done", settled);
  await expect(current(steps)).toHaveCount(0);
}

// The Admin walks Set up a Relay Node to Done: relay-fra gets Relaying, the
// UI and portal and Plex go through it, the name's records name only
// relay-fra, Pebble issues the certificate and Plex lists relay-fra's URLs.
// A player then reaches the portal at the name through the outside dialer,
// trusting Pebble's root, and registers and signs in with a passkey there.
test(
  "the Admin sets up a Relay Node to Done, and a player registers a passkey at its name",
  { tag: "@cdp" },
  async ({ adminPage: page, world, playwright }) => {
    await nothingRelayed(world);
    await page.goto("/nodes/remote-access");
    await finish(page, world, await relayBothRoutes(page));

    await passkeyAsPlayer(playwright.chromium, world.manifest, "phone", portalName, world.admin());
    const arrivals = await world.fw
      .capture("outside-connections")
      .list({ where: { player: "phone", node: "relay-fra" } });
    expect(arrivals.length, "the player's connections that reached relay-fra").toBeGreaterThan(0);
  },
);
