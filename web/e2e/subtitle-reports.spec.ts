import type { BrowserContext, Page } from "@playwright/test";
import { z } from "zod";

import { identity } from "../harness/manifest.ts";
import { signIn } from "../harness/sign-in.ts";
import { type World, expect, test } from "./fixtures.ts";
import { isPhone } from "./shell.ts";

// The requests Scenario takes about 65 s to launch, past the 60 s default.
test.use({ scenario: "requests", launchSeconds: 180 });
test.describe.configure({ timeout: 240_000 });

const heat = "/portal/works/movie/9000401";
const severance = "/portal/works/series/9100401";
const note = "No English release exists yet.";

// A report's search runs through the Subtitle Providers and a sync check.
const searched = 60_000;

async function memberPage(world: World, newContext: () => Promise<BrowserContext>, email: string) {
  const page = await (await newContext()).newPage();
  await signIn(page, identity(world.manifest, email));
  return page;
}

const MyFeed = z.object({ rows: z.array(z.object({ title: z.string() })) });

// The page asks, as only the browser reaches the Node by its name.
async function noticeTitles(page: Page): Promise<string[]> {
  const answer = await page.evaluate(async () => {
    const response = await fetch("/api/v1/account/notifications?limit=30");
    return response.text();
  });
  return MyFeed.parse(JSON.parse(answer)).rows.map(({ title }) => title);
}

const bell = (page: Page) =>
  page.getByRole("button", { name: /^Notifications(?:, \d+ unread)?$/u });

// A phone's Work page has no bell, so the Member reads it from Home.
async function readsNotice(page: Page, title: string) {
  await expect.poll(() => noticeTitles(page), { timeout: searched }).toContain(title);
  await page
    .getByRole("navigation", { name: isPhone(page) ? "Tabs" : "Portal" })
    .getByRole("link", { name: "Home", exact: true })
    .click();
  await bell(page).click();
  const notice = page
    .getByRole("dialog", { name: "Notifications" })
    .getByRole("list", { name: "Notifications" })
    .getByRole("link", { name: new RegExp(`^Unread ${title} `, "u") });
  await expect(notice).toBeVisible();
  return notice;
}

// The one language left to report titles the form.
async function report(page: Page, problem: string) {
  const form = page.getByRole("dialog", { name: "Report English subtitles" });
  await form.getByRole("radio", { name: problem }).check();
  await form.getByRole("button", { name: "Report", exact: true }).click();
  await expect(form).toBeHidden();
}

async function reportsHeat(page: Page) {
  await page.goto(heat);
  await expect(page.getByRole("heading", { name: "Heat", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Report subtitles" }).click();
  await report(page, "Out of sync");
  await expect(page.getByRole("main").getByText("English subtitles reported")).toBeVisible();
  await expect(page.getByRole("button", { name: "Report subtitles" })).toHaveCount(0);
}

async function reportsEpisode(page: Page) {
  await page.goto(severance);
  await expect(page.getByRole("heading", { name: "Severance", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: /^Season 2\b/u }).click();
  const more = page.getByRole("button", { name: "More for episode S02E03" });
  await more.click();
  await page.getByRole("menuitem", { name: "Report subtitles" }).click();
  await expect(page.getByRole("dialog", { name: "Report English subtitles" })).toContainText(
    "Episode S02E03 · Who Is Alive?",
  );
  await report(page, "No subtitles");
  await expect(page.getByRole("main").getByText("English subtitles reported")).toBeVisible();
  await expect(more).toHaveCount(0);
}

// The episode's report searches, finds nothing, and waits for Ada.
async function closesStuckReport(page: Page) {
  await page.goto("/");
  await page
    .getByRole("link", { name: "1 subtitle report is waiting for you" })
    .click({ timeout: searched });
  await expect(page).toHaveURL(/\/works\/[^/]+$/u);
  const needsYou = page.getByRole("region", { name: "Needs you" });
  const row = needsYou.getByRole("button", {
    name: /^Subtitles reported English subtitles on S02E03\b/u,
  });
  await row.click();
  await needsYou.getByRole("button", { name: "Close report", exact: true }).click();
  const closing = page.getByRole("dialog", {
    name: "Close the report on English subtitles for S02E03?",
  });
  await closing.getByRole("textbox", { name: "Note for Sam Reyes" }).fill(note);
  await closing.getByRole("button", { name: "Close report" }).click();
  await expect(closing).toBeHidden();
  await expect(row).toHaveCount(0);
}

test("Sam reports a movie's and an episode's subtitles, hears the movie fixed, and reads Ada's note when she closes the stuck one", async ({
  adminPage: ada,
  world,
  newContext,
}) => {
  const sam = await memberPage(world, newContext, "sam@example.test");
  await reportsHeat(sam);
  await reportsEpisode(sam);
  await readsNotice(sam, "New English subtitles for Heat");

  await closesStuckReport(ada);
  await sam.keyboard.press("Escape");
  const closed = await readsNotice(
    sam,
    "Your report on English subtitles for Severance S02E03 is closed",
  );
  await expect(closed).toContainText(note);
});
