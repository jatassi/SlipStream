import type { Page } from "@playwright/test";
import { z } from "zod";

import { type World, expect, expectAccessible, test } from "./fixtures.ts";
import { openNode } from "./shell.ts";

test.use({ scenario: "handover", launchSeconds: 180 });
test.describe.configure({ timeout: 600_000 });

const Nodes = z.object({ nodes: z.array(z.object({ name: z.string(), self: z.boolean() })) });

// home answers for itself until its Serving reaches nas.
async function controllerOf(world: World): Promise<string | undefined> {
  const answer = await world.api("GET", "/api/v1/nodes");
  return answer.status === 200
    ? Nodes.parse(answer.body).nodes.find(({ self }) => self)?.name
    : undefined;
}

// The re-confirm window's least is a minute, so the sign-in's confirm lapses a minute after it shrinks.
async function shortenReconfirm(world: World): Promise<number> {
  const shortened = await world.api("PATCH", "/api/v1/identity/settings", { reconfirmWindow: 60 });
  expect(shortened.status, "the re-confirm window drops to a minute").toBe(200);
  return Date.now() + 61_000;
}

async function lapse(at: number): Promise<void> {
  await expect
    .poll(() => Date.now(), {
      message: "the sign-in's confirm is past the window",
      timeout: 70_000,
    })
    .toBeGreaterThan(at);
}

const links = ["link/home", "link/nas"] as const;

// A small library changes machines in seconds, faster than the tab polls
// home's status, so the change can end before the tab sees it pause. The
// stall arms when home restarts paused, after the start has checked nas and
// before the copy, and holds home there while axe reads the page.
async function holdTheChange(world: World): Promise<() => Promise<void>> {
  await Promise.all(
    links.map((target) =>
      world.fw.fault.set({
        id: `hold-${target}`,
        target,
        fault: "stall",
        after: { kind: "node.restarted" },
      }),
    ),
  );
  return async () => {
    await Promise.all(links.map((target) => world.fw.fault.clear(`hold-${target}`)));
  };
}

const lead = (page: Page) => page.getByRole("main").getByText(/ is the Controller\. /u);

test("Make nas the Controller re-confirms, shows the steps on home's address while it pauses, and comes back to nas's app", async ({
  adminPage: page,
  world,
}) => {
  await world.fw.node("stop", "late");
  const lapsesAt = await shortenReconfirm(world);

  await openNode(page, "nas");
  const nasPath = new URL(page.url()).pathname;
  await page.getByRole("button", { name: "Make this the Controller…" }).click();
  const dialog = page.getByRole("dialog", { name: "Make nas the Controller?" });
  const confirm = dialog.getByRole("button", { name: "Make nas the Controller" });
  await expect(confirm).toBeEnabled({ timeout: 60_000 });
  await expect(dialog.getByRole("checkbox")).toHaveCount(0);
  await expect(dialog).toContainText(/\blate is offline\b/u);
  await expectAccessible(page);

  await lapse(lapsesAt);
  const release = await holdTheChange(world);
  await confirm.click();
  const reconfirm = page.getByRole("dialog", { name: "Confirm it's you" });
  await reconfirm.getByRole("textbox", { name: "PIN", exact: true }).fill(world.admin().pin);

  await expect(page).toHaveURL(/\/moving\?from=/u, { timeout: 60_000 });
  const steps = page.getByRole("main").getByRole("listitem");
  await expect(steps).toHaveCount(5);
  await expect(steps.first()).toContainText("Pausing changes");
  await expect(steps.last()).toContainText("Restarting home as a Worker");
  await expectAccessible(page);
  await release();

  // home serves nas's app once it reaches nas as a Worker, and its own Worker page until then.
  await expect(page).toHaveURL(new RegExp(`(${nasPath}|:\\d+/)$`, "u"), { timeout: 240_000 });
  await expect.poll(() => controllerOf(world), { timeout: 60_000 }).toBe("nas");

  await page.goto("/nodes");
  // seedbox and edge follow at their next dial, and the stopped late can't.
  await expect(lead(page)).toContainText(/^nas is the Controller\. 3 of 4 .* late /u, {
    timeout: 120_000,
  });
  await expectAccessible(page);

  await world.fw.node("start", "late");
  await expect(lead(page)).toHaveCount(0, { timeout: 120_000 });
});
