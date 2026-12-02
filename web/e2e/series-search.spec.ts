import type { Page } from "@playwright/test";
import { z } from "zod";

import { workSearch } from "./cells.ts";
import { type World, expect, test } from "./fixtures.ts";
import {
  addSeries,
  episodeRow,
  expectLevels,
  lanternKeepers,
  openLevel,
  seasons,
  setEpisodeMonitored,
} from "./series.ts";

test.use({ scenario: "series" });
test.describe.configure({ timeout: 180_000 });

const Cells = z.object({
  cells: z.array(z.object({ itemId: z.string(), file: z.object({ id: z.string() }).nullish() })),
});
const Items = z.object({ items: z.array(z.object({ id: z.string(), label: z.string() })) });

const notifications = (page: Page) => page.getByRole("region", { name: "Messages" });
const searches = (page: Page) => page.getByRole("list", { name: "Searches" });
const grabbed = (page: Page) => searches(page).getByText("Grabbed 1 release");

/** The titles of the episodes that hold a library file. */
async function filed(world: World, workId: string): Promise<string[]> {
  const { items } = Items.parse((await world.api("GET", `/api/v1/works/${workId}`)).body);
  const { cells } = Cells.parse((await world.api("GET", `/api/v1/works/${workId}/cells`)).body);
  const held = new Set(cells.filter(({ file }) => file).map(({ itemId }) => itemId));
  return items.filter(({ id }) => held.has(id)).map(({ label }) => label);
}

async function searchEpisode(page: Page, code: string): Promise<void> {
  await seasons(page)
    .getByRole("button", { name: `Search ${code}` })
    .click();
}

test("the series' Search counts every wanted episode, and a season's only its monitored ones", async ({
  adminPage: page,
  world,
}) => {
  const workId = await addSeries(world, lanternKeepers, { preset: "first" });
  await page.goto(`/works/${workId}`);
  await setEpisodeMonitored(page, "S01E02", false);
  await workSearch(page).click();
  await expect(notifications(page)).toContainText("Searching 2 episodes");
  // The season pack fills both wanted episodes, so one Grab does.
  await expect(grabbed(page)).toHaveCount(1);

  // Turning S02E01 on searches it, and the Fake world has no release of it.
  await openLevel(page, "Season 2");
  await setEpisodeMonitored(page, "S02E01", true);
  await expect(searches(page)).toContainText(/^Found nothingMonitoring turned on/u);
  await searchEpisode(page, "S02E01");
  await expect(notifications(page)).toContainText("Searching 1 episode");
  await expect(searches(page)).toContainText(/^Found nothingSearch/u);
  await seasons(page).getByRole("button", { name: "Search Season 2" }).click();
  await expect(notifications(page)).toContainText("Searching 1 episode");
});

test("turning an episode on grabs its release, and the episode keeps its file once TVDB's order no longer lists it", async ({
  adminPage: page,
  world,
}) => {
  const workId = await addSeries(world, lanternKeepers, { preset: "none" });
  await page.goto(`/works/${workId}`);
  await openLevel(page, "Specials");
  await setEpisodeMonitored(page, "S00E02", true);
  await expect(searches(page)).toContainText(/^Grabbed 1 releaseMonitoring turned on/u);
  await expect.poll(() => filed(world, workId), { timeout: 90_000 }).toEqual(["A Winter Light"]);

  const dvd = await world.api("PUT", `/api/v1/works/${workId}/options`, {
    type: { order: "dvd" },
    preview: false,
  });
  expect(dvd.status, "the order changes to DVD").toBe(200);
  await page.reload();
  await expectLevels(page, [
    /^Season 1 /u,
    /^Season 2 /u,
    /^Specials Not monitored · /u,
    /^No longer listed by TVDB Not monitored · 1 episode$/u,
  ]);
  const gone = seasons(page).getByRole("button", { name: /^No longer listed by TVDB /u });
  await gone.click();
  await expect(gone).toHaveAttribute("aria-expanded", "true");
  await expect(episodeRow(page, "S00E02")).toContainText("No longer listed by TVDB");
  expect(await filed(world, workId)).toEqual(["A Winter Light"]);
});
