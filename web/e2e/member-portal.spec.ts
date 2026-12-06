import type { BrowserContext, Page } from "@playwright/test";
import { z } from "zod";

import type { Fakeworld } from "../harness/fakeworld.ts";
import { joiningOffersPasskey, signIn } from "../harness/sign-in.ts";
import { identity } from "../harness/manifest.ts";
import { type World, expect, test } from "./fixtures.ts";
import { toasts } from "./library.ts";
import { isPhone } from "./shell.ts";

test.use({ scenario: "requests", launchSeconds: 180, allow: ["plextv-auth"] });
test.describe.configure({ timeout: 180_000 });

const pineHollow = "Pine Hollow";
const lanternKeepers = "The Lantern Keepers";
const longDivision = "Long Division";
const starfall = "Starfall";
const plex = "Living room Plex";

const Request = z.object({
  id: z.string(),
  label: z.string(),
  stage: z.string(),
  watchers: z.number(),
  requester: z.object({ name: z.string() }).nullable(),
  picks: z.object({
    levels: z.array(z.object({ key: z.string() })),
    items: z.array(z.object({ key: z.string() })),
  }),
});
const Listing = z.object({ rows: z.array(Request) });
const Mail = z.object({ data: z.object({ subject: z.string() }) });
const Issued = z.object({ url: z.string() });
const PlexItem = z.object({
  data: z.object({ ratingKey: z.string(), files: z.array(z.string()) }),
});

async function requestFor(world: World, label: string, view: string, by?: string) {
  const { rows } = Listing.parse((await world.api("GET", `/api/v1/requests?view=${view}`)).body);
  return rows.find(
    (row) => row.label === label && (by === undefined || row.requester?.name === by),
  );
}

async function memberPage(world: World, newContext: () => Promise<BrowserContext>, email: string) {
  const page = await (await newContext()).newPage();
  await signIn(page, identity(world.manifest, email));
  return page;
}

const portalNav = (page: Page) =>
  page.getByRole("navigation", { name: isPhone(page) ? "Tabs" : "Portal" });

async function go(page: Page, place: "Home" | "Search" | "Requests") {
  await portalNav(page).getByRole("link", { name: place, exact: true }).click();
}

// Enter shows the full results, and Escape closes the suggestions over them.
async function search(page: Page, words: string) {
  if (new URL(page.url()).pathname !== "/portal/search") {
    await go(page, "Search");
  }
  const field = page.getByRole("main").getByRole("combobox", { name: "Search" });
  await field.fill(words);
  await field.press("Enter");
  await field.press("Escape");
}

// A Request lands through a search, a download and an import, which take longer than an assertion waits.
async function landed(world: World, label: string) {
  await expect
    .poll(async () => (await requestFor(world, label, "available"))?.stage, { timeout: 60_000 })
    .toBe("available");
}

// The library's Harbor Lights is ready to watch, and the catalog's Harbor Nights, a series, is to request.
async function searchAcrossTypes(page: Page) {
  await search(page, "Harbor");
  await expect(
    page
      .getByRole("region", { name: "Ready to watch" })
      .getByRole("link", { name: /^Harbor Lights\b/u }),
  ).toBeVisible();
  await expect(
    page.getByRole("region", { name: "Request" }).getByRole("link", { name: /^Harbor Nights\b/u }),
  ).toBeVisible();
}

type Capture = ReturnType<Fakeworld["capture"]>;

async function mailedAbout(mail: Capture, to: string, title: string): Promise<boolean> {
  const sent = await mail.list({ where: { to: JSON.stringify([to]) } });
  return sent.some((record) => Mail.parse(record).data.subject.includes(title));
}

// Plex hears of a landed file after the 10 s Wait before sending, then scans it.
const scanned = 30_000;

async function plexKeyOf(world: World, title: string): Promise<string | undefined> {
  const items = await world.fw.capture("plex-items").list();
  return items
    .map((record) => PlexItem.parse(record).data)
    .find(({ files }) => files.some((file) => file.includes(`/${title} (`)))?.ratingKey;
}

// Away from Home, a toast says the landed Work is ready, with Open in at
// Plex's item once Plex holds it. Home then shows it under Recently added and
// in its lead, which carries the same Open in, so Home raises no toast.
async function readyOnHome(world: World, page: Page, title: string) {
  await expect(toasts(page)).toContainText(title);
  await expect(toasts(page).getByRole("button", { name: "Open in Plex" })).toBeVisible({
    timeout: scanned,
  });
  await go(page, "Home");
  await expect(
    page
      .getByRole("region", { name: "Recently added" })
      .getByRole("link", { name: `${title}, Ready to watch` }),
  ).toBeVisible();
  const key = await plexKeyOf(world, title);
  await expect(
    page.getByRole("main").getByRole("button", { name: "Open in Plex" }),
  ).toHaveAttribute("href", new RegExp(`/details\\?key=/library/metadata/${key ?? "none"}$`, "u"));
}

test("Sam requests a movie in one tap and watches it reach Home, and Noor follows his Request", async ({
  world,
  newContext,
}) => {
  const mail = world.fw.capture("mail");
  // Ready to watch goes out at once, so Sam's email doesn't wait the 15-minute default.
  await world.api("PUT", "/api/v1/requests/settings", { values: { "requests.readyWait": 0 } });
  // Sam's seeded Request lands before he signs in, so Home's lead later counts only his new one.
  await landed(world, "The Quiet Orchard");
  const sam = await memberPage(world, newContext, "sam@example.test");
  const noor = await memberPage(world, newContext, "noor@example.test");

  await searchAcrossTypes(sam);

  await noor.goto("/portal/works/movie/9000008");
  await expect(noor.getByRole("heading", { name: pineHollow })).toBeVisible();

  await search(sam, "Pine");
  await sam.getByRole("link", { name: /^Pine Hollow\b/u }).click();
  await expect(sam.getByRole("heading", { name: pineHollow, level: 1 })).toBeVisible();
  await sam.getByRole("button", { name: "Request", exact: true }).click();
  await expect
    .poll(async () => (await requestFor(world, pineHollow, "in-progress"))?.requester?.name)
    .toBe("Sam Reyes");
  const samsRequest = (await requestFor(world, pineHollow, "in-progress"))?.id ?? "";

  await noor.getByRole("button", { name: "Request", exact: true }).click();
  await expect(noor.getByRole("button", { name: "Request", exact: true })).toBeHidden();
  await noor.getByRole("button", { name: "Follow", exact: true }).click();
  await expect
    .poll(
      async () =>
        Request.parse((await world.api("GET", `/api/v1/requests/${samsRequest}`)).body).watchers,
    )
    .toBe(1);
  await expect(noor.getByRole("region", { name: "Request you follow" })).toBeVisible();
  await expect(noor.getByRole("button", { name: "Following" })).toHaveCount(1);

  await go(sam, "Home");
  await go(sam, "Requests");
  await landed(world, pineHollow);
  await readyOnHome(world, sam, pineHollow);

  await expect.poll(() => mailedAbout(mail, "sam@example.test", pineHollow)).toBe(true);
});

test("Lin requests single episodes and a special through the sheet, and with Requests off cancels a Pending Request", async ({
  world,
  newContext,
}) => {
  const sams = await requestFor(world, lanternKeepers, "in-progress", "Sam Reyes");
  expect((await world.api("DELETE", `/api/v1/requests/${sams?.id ?? ""}`)).status).toBe(204);
  const lin = await memberPage(world, newContext, "lin@example.test");

  await lin.goto("/portal/works/series/1001");
  await lin.getByRole("button", { name: "Request more" }).click();
  const sheet = lin.getByRole("dialog", { name: lanternKeepers });
  await expect(sheet.getByText(/Noor Haddad/u).first()).toBeVisible();
  await sheet.getByRole("button", { name: "Episodes of season 2" }).click();
  await sheet.getByRole("checkbox", { name: /Fog Signal/u }).check();
  await sheet.getByRole("button", { name: "Episodes of specials" }).click();
  await sheet.getByRole("checkbox", { name: /Winter Watch/u }).check();
  await sheet.getByRole("button", { name: /^Request /u }).click();
  const lins = () => requestFor(world, lanternKeepers, "in-progress", "Lin Park");
  await expect.poll(lins).toBeDefined();
  const { picks } = (await lins()) ?? {};
  expect(picks?.levels).toEqual([]);
  expect(picks?.items.map(({ key }) => key).toSorted()).toEqual(["100101", "100122"]);
  await expect(sheet).toBeHidden();
  await expect(lin.getByRole("region", { name: "Your Request" })).toBeVisible();
  await expect(lin.getByRole("button", { name: "Request more" })).toBeVisible();

  await world.api("PUT", "/api/v1/requests/settings", { values: { "requests.open": false } });
  await search(lin, starfall);
  await expect(lin.getByText(/turned Requests off/u)).toBeVisible();
  await expect(lin.getByRole("button", { name: /^Request/u })).toHaveCount(0);
  await lin.goto("/portal/works/movie/9100003");
  await expect(lin.getByRole("main").getByText(/turned Requests off/u)).toBeVisible();

  await go(lin, "Requests");
  await lin.getByRole("link", { name: /^Pending/u }).click();
  await lin.getByRole("main").getByRole("link", { name: longDivision }).click();
  await lin.getByRole("button", { name: "Cancel Request" }).click();
  await lin
    .getByRole("dialog", { name: `Cancel your Request for ${longDivision}?` })
    .getByRole("button", { name: "Cancel Request" })
    .click();
  await expect.poll(() => requestFor(world, longDivision, "pending")).toBeUndefined();
});

const Servers = z.object({ servers: z.array(z.object({ id: z.string(), name: z.string() })) });

async function issueLink(world: World): Promise<string> {
  const { servers } = Servers.parse((await world.api("GET", "/api/v1/media-servers")).body);
  const server = servers.find((row) => row.name === plex)?.id;
  const { url } = Issued.parse(
    (
      await world.api("POST", "/api/v1/signup-links", {
        email: "jo@example.test",
        mediaServers: [{ server, shareAtSignIn: true }],
        requests: { autoApprove: true },
      })
    ).body,
  );
  return url;
}

const chapters = (page: Page) => page.getByRole("list", { name: "Chapters" }).getByRole("listitem");

async function enterPin(page: Page, label: string, pin: string): Promise<void> {
  const field = page.getByRole("textbox", { name: label, exact: true });
  await field.waitFor();
  const keypad = page.getByRole("group", { name: "Keypad" });
  if (await keypad.isVisible()) {
    for (const digit of pin) {
      // oxlint-disable-next-line no-await-in-loop -- each tap lands before the next, as a person's does
      await keypad.getByRole("button", { name: digit, exact: true }).click();
    }
    return;
  }
  await field.pressSequentially(pin);
}

test(
  "Jo joins from a Signup link through every chapter, requests a movie not out yet, and lands on Home",
  { tag: "@named-origin" },
  async ({ world, newContext }) => {
    const { pathname, hash } = new URL(await issueLink(world));
    const page = await (await newContext()).newPage();
    await page.goto(`${pathname}${hash}`);
    await expect(page.getByRole("list", { name: "Chapters" })).toHaveCount(0);
    await page.getByRole("button", { name: "Get started" }).click();

    await page.getByLabel("Your name").fill("Jo Rivers");
    const onSignup = await chapters(page).allTextContents();
    await page.getByRole("button", { name: "Next: choose a PIN" }).click();
    await enterPin(page, "PIN", "4826");
    await enterPin(page, "Type it again", "4826");
    await page.waitForURL(/\/welcome\//u);
    await expect(chapters(page)).toHaveText(onSignup);
    if (await joiningOffersPasskey(page)) {
      await page.getByRole("button", { name: "Not now" }).click();
    }
    await expect(page.getByRole("switch", { name: "Email me at jo@example.test" })).toBeChecked();
    await page.getByRole("button", { name: "Next: sign in" }).click();

    const opened = isPhone(page) ? undefined : page.context().waitForEvent("page");
    await page.getByRole("button", { name: "Continue with Plex" }).click();
    const auth = opened === undefined ? page : await opened;
    await auth.getByRole("combobox", { name: "Plex account" }).selectOption("jo-plex");
    await auth.getByRole("button", { name: "Allow" }).click();
    if (auth !== page) {
      await auth.close();
    }
    await expect(page).toHaveURL(/\/welcome\/get-app$/u);
    await page.getByRole("button", { name: "Skip" }).click();
    await page.getByRole("button", { name: "Next: request something new" }).click();

    await page.getByRole("combobox", { name: "Search" }).pressSequentially("Starf");
    await page.getByRole("option", { name: new RegExp(`^${starfall}`, "u") }).click();
    await page
      .getByRole("dialog", { name: starfall })
      .getByRole("button", { name: "Request for when it's out" })
      .click();
    await expect(page).toHaveURL(/\/welcome\/requested\?request=/u);
    await expect(page.getByRole("main")).toContainText("Mar 14, 2099");

    await page.getByRole("button", { name: "Next: a quick look around" }).click();
    await page.getByRole("button", { name: "Go to Home" }).click();
    await expect(page.getByRole("heading", { name: "Home", level: 1 })).toBeVisible();
    await expect(page.getByRole("region", { name: "Finish setting up" })).toBeVisible();
  },
);
