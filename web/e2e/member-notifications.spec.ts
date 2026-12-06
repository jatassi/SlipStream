import type { BrowserContext, Locator, Page } from "@playwright/test";
import { z } from "zod";

import { front, identity } from "../harness/manifest.ts";
import { signIn } from "../harness/sign-in.ts";
import { type World, expect, test } from "./fixtures.ts";
import { isPhone } from "./shell.ts";

test.use({ scenario: "requests", launchSeconds: 180 });
test.describe.configure({ timeout: 180_000 });

const longDivision = "Long Division";
const meadowlark = "Meadowlark";

const Listing = z.object({
  rows: z.array(z.object({ id: z.string(), label: z.string(), delayed: z.boolean() })),
});
const MyFeed = z.object({ unread: z.number() });

async function requestFor(world: World, label: string, view: string) {
  const { rows } = Listing.parse((await world.api("GET", `/api/v1/requests?view=${view}`)).body);
  return rows.find((row) => row.label === label);
}

const bell = (page: Page) =>
  page.getByRole("button", { name: /^Notifications(?:, \d+ unread)?$/u });

const bellWords = (unread: number) =>
  unread === 0 ? "Notifications" : `Notifications, ${unread} unread`;

// The page asks, as only the browser reaches the Node by its name.
async function unreadOf(page: Page): Promise<number> {
  const answer = await page.evaluate(async () => {
    const response = await fetch("/api/v1/account/notifications?limit=1");
    return response.text();
  });
  return MyFeed.parse(JSON.parse(answer)).unread;
}

const feed = (page: Page) => page.getByRole("dialog", { name: "Notifications" });

// Meadowlark's third failed Grab tells Lin, who follows it, that it is Delayed, so
// nothing else reaches her bell while the test reads it.
async function linAfterMeadowlark(world: World, newContext: () => Promise<BrowserContext>) {
  await expect
    .poll(async () => (await requestFor(world, meadowlark, "in-progress"))?.delayed, {
      timeout: 60_000,
    })
    .toBe(true);
  const context = await newContext();
  const lin = await context.newPage();
  await signIn(lin, identity(world.manifest, "lin@example.test"));
  const other = await context.newPage();
  await other.goto("/portal");
  return { lin, other };
}

const approvedRow = (page: Page) =>
  feed(page)
    .getByRole("list", { name: "Notifications" })
    .getByRole("link", { name: new RegExp(`approved your Request for ${longDivision}`, "u") });

// Opening the list posts the seen mark, which tells every tab, this one too,
// to read the list again.
function listAfterSeen(page: Page) {
  let marked = false;
  page.on("request", (request) => {
    if (
      request.method() === "POST" &&
      request.url().endsWith("/api/v1/account/notifications/seen")
    ) {
      marked = true;
    }
  });
  return page.waitForResponse((response) => {
    const url = new URL(response.url());
    return (
      marked &&
      url.pathname === "/api/v1/account/notifications" &&
      url.searchParams.get("limit") === "30"
    );
  });
}

async function hearsApproval(world: World, lin: Page, other: Page): Promise<string> {
  const before = await unreadOf(lin);
  await expect(bell(lin)).toHaveAccessibleName(bellWords(before));
  await expect(bell(other)).toHaveAccessibleName(bellWords(before));
  const id = (await requestFor(world, longDivision, "pending"))?.id ?? "";
  expect((await world.api("POST", `/api/v1/requests/${id}/approve`, {})).status).toBe(200);
  await expect(bell(lin)).toHaveAccessibleName(bellWords(before + 1));
  await expect(bell(other)).toHaveAccessibleName(bellWords(before + 1));

  const reread = listAfterSeen(lin);
  await bell(lin).click();
  await expect(bell(other)).toHaveAccessibleName("Notifications");
  await reread;
  await expect(approvedRow(lin)).toHaveAccessibleName(/^Unread /u);
  return id;
}

async function opensRequest(lin: Page, id: string) {
  await approvedRow(lin).click();
  await expect(lin).toHaveURL(new RegExp(`/portal/requests/${id}$`, "u"));
  await expect(lin.getByRole("heading", { name: longDivision, level: 1 })).toBeVisible();
}

// A phone's Request page has no bell, so Lin goes Home first.
async function opensSettings(lin: Page) {
  await lin
    .getByRole("navigation", { name: isPhone(lin) ? "Tabs" : "Portal" })
    .getByRole("link", { name: "Home", exact: true })
    .click();
  await expect(bell(lin)).toHaveAccessibleName("Notifications");
  await bell(lin).click();
  await feed(lin).getByRole("link", { name: "Notification settings" }).click();
  await expect(lin).toHaveURL(/\/portal\/account#notifications$/u);
  const settings = lin.getByRole("region", { name: "Notifications" });
  await expect(settings).toBeInViewport();
  return settings;
}

// Lin's Email has Approved off.
async function turnsApprovedOn(lin: Page, settings: Locator) {
  const approved = settings.getByRole("switch", { name: "Approved" });
  await approved.click();
  await expect(approved).toBeChecked();
  await lin.reload();
  await expect(approved).toBeChecked();
}

async function addsDiscord(world: World, lin: Page, settings: Locator) {
  await settings.getByRole("button", { name: "Add a connection" }).click();
  const choosing = lin.getByRole("dialog", { name: "Add a connection" });
  await choosing.getByRole("radio", { name: "Discord" }).check();
  await choosing.getByRole("button", { name: "Next" }).click();
  const adding = lin.getByRole("dialog", { name: "Add Discord" });
  const sink = front(world.manifest, "notify-sink", "home");
  await adding
    .getByRole("textbox", { name: "Webhook URL" })
    .fill(`${sink}/api/webhooks/4200000000000000000/lin-token`);
  const notify = world.fw.capture("notify");
  const sent = (await notify.list()).at(-1)?.seq ?? 0;
  await adding.getByRole("button", { name: "Test" }).click();
  await expect(adding.getByText("The Test passed.")).toBeVisible();
  await notify.wait({ where: { profile: "discord" }, after: sent });
  await adding.getByRole("button", { name: "Save" }).click();
  await expect(adding).toBeHidden();
}

async function deletesDiscord(lin: Page, settings: Locator) {
  const connections = settings.getByRole("list", { name: "Notification connections" });
  await expect(connections.getByRole("listitem", { name: "Discord" })).toBeVisible();
  await connections.getByRole("button", { name: "Delete Discord" }).click();
  await lin
    .getByRole("dialog", { name: "Delete Discord?" })
    .getByRole("button", { name: "Delete connection" })
    .click();
  await expect(connections).toBeHidden();
}

test("Lin hears an Admin approve her Request in both her tabs, opens it, and sets up her notifications", async ({
  world,
  newContext,
}) => {
  const { lin, other } = await linAfterMeadowlark(world, newContext);
  const id = await hearsApproval(world, lin, other);
  await opensRequest(lin, id);
  const settings = await opensSettings(lin);
  await turnsApprovedOn(lin, settings);
  await addsDiscord(world, lin, settings);
  await deletesDiscord(lin, settings);
});
