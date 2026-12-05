import { mkdir } from "node:fs/promises";
import { join } from "node:path";

import type { Page } from "@playwright/test";
import { z } from "zod";

import { type World, expect } from "./fixtures.ts";
import { isPhone } from "./shell.ts";
import { clickWhenStill } from "./still.ts";

const Created = z.object({ id: z.string() });
const Added = z.object({ work: z.object({ id: z.string() }) });
const Library = z.object({
  rows: z.array(
    z.object({
      label: z.string(),
      monitored: z.string(),
      profileId: z.string(),
      rootId: z.string().nullable(),
    }),
  ),
});
const Cells = z.object({ cells: z.array(z.object({ state: z.string() })) });

export const orchard = "The Quiet Orchard";
export const saltRoad = "The Salt Road";

export async function rootAt(world: World, folder: string) {
  const path = join(world.manifest.scratchDir, folder);
  await mkdir(path, { recursive: true });
  const made = await world.api("POST", "/api/v1/roots", {
    contentType: "movie",
    nodeId: world.node.nodeId,
    path,
  });
  expect(made.status, `the ${folder} root is made`).toBe(201);
  return Created.parse(made.body).id;
}

export async function add(world: World, key: string, preset: "all" | "none") {
  const added = await world.api("POST", "/api/v1/works", { contentType: "movie", key, preset });
  expect(added.status, `movie ${key} is added`).toBe(200);
  return Added.parse(added.body).work.id;
}

// A UHD Profile beside the default one, holding a 2160p Target.
export async function makeUHD(world: World) {
  const uhd = await world.api("POST", "/api/v1/targets", {
    name: "2160p",
    tiers: [["remux-2160p", "bluray-2160p"], ["webdl-2160p"]],
    cutoff: "remux-2160p",
  });
  expect(uhd.status, "the 2160p Target is made").toBe(201);
  const profile = await world.api("POST", "/api/v1/profiles", {
    name: "UHD",
    contentType: "movie",
    targets: [{ targetId: Created.parse(uhd.body).id, sourcing: "download" }],
    editions: { kind: "any" },
    languages: [],
  });
  expect(profile.status, "the UHD Profile is made").toBe(201);
  return Created.parse(profile.body).id;
}

export const libraryRows = async (world: World) =>
  Library.parse((await world.api("GET", "/api/v1/library")).body).rows;

export const bar = (page: Page) => page.getByRole("toolbar", { name: "Selected Works" });
const barMenu = "Actions for the selected Works";
const desktopMore = new Set(["Set library root…", "Refresh metadata", "Delete…"]);

// A phone's bar holds its actions in a menu, and a desktop's holds the secondary ones in one.
export async function barAction(page: Page, name: string) {
  if (isPhone(page)) {
    await bar(page).getByRole("button", { name: barMenu }).click();
    await clickWhenStill(
      page.getByRole("menu", { name: barMenu }).getByRole("menuitem", { name, exact: true }),
    );
  } else if (desktopMore.has(name)) {
    await bar(page).getByRole("button", { name: "More actions" }).click();
    await page.getByRole("menu", { name: "More actions" }).getByRole("menuitem", { name }).click();
  } else {
    await bar(page).getByRole("button", { name, exact: true }).click();
  }
}

export const toasts = (page: Page) => page.getByRole("region", { name: "Messages" });

// A desktop toast lands over the bar's right end, and a pointer resting on a
// toast holds it there. A click on the bar that lands before the toast does
// leaves the pointer under it, so a spec closes the toast it read, as a
// person would, before it reaches for the bar again.
export async function readToast(page: Page, says: string | RegExp) {
  const toast = toasts(page).getByRole("listitem").filter({ hasText: says });
  await expect(toast).toBeVisible();
  await toast.getByRole("button", { name: "Dismiss" }).click();
}

// A card mounts its pick box once a pointer reaches it.
export async function pick(page: Page, ...labels: string[]) {
  for (const label of labels) {
    // oxlint-disable-next-line no-await-in-loop -- each pick is a hover and a click after the last
    await page.getByRole("main").getByRole("link", { name: label, exact: true }).hover();
    // oxlint-disable-next-line no-await-in-loop -- each pick is a hover and a click after the last
    await page.getByRole("checkbox", { name: `Select ${label}` }).click();
  }
}

// The Quiet Orchard, added and searched as a script would, with its WEB-DL imported.
export async function imported(world: World): Promise<string> {
  const workId = await add(world, "9000001", "all");
  const search = await world.api("POST", `/api/v1/works/${workId}/search`);
  expect(search.status, "its search starts").toBe(202);
  await expect
    .poll(
      async () =>
        Cells.parse((await world.api("GET", `/api/v1/works/${workId}/cells`)).body).cells.every(
          (cell) => cell.state === "upgradable",
        ),
      { message: "the WEB-DL is imported", timeout: 60_000 },
    )
    .toBe(true);
  return workId;
}
