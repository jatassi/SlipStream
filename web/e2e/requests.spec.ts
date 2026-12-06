import type { Page, TestInfo } from "@playwright/test";
import { z } from "zod";

import { type World, expect, test } from "./fixtures.ts";
import { toasts } from "./library.ts";
import { isPhone } from "./shell.ts";
import { clickWhenStill } from "./still.ts";

test.use({ scenario: "requests", launchSeconds: 180 });
test.describe.configure({ timeout: 120_000 });

const harborNights = "Harbor Nights";
const lanternKeepers = "The Lantern Keepers";
const longDivision = "Long Division";
const saltRoad = "The Salt Road";

const Request = z.object({
  id: z.string(),
  label: z.string(),
  stage: z.string(),
  workId: z.string().nullable(),
  picks: z.object({ levels: z.array(z.object({ label: z.string() })) }),
});
const Listing = z.object({ rows: z.array(Request) });
const MemberRequests = z.object({
  autoApprove: z.boolean(),
  types: z.array(
    z.object({
      contentType: z.string(),
      override: z.object({ weekly: z.number().nullable() }).nullable(),
    }),
  ),
});
const Links = z.object({
  links: z.array(
    z.object({
      email: z.string(),
      requests: z
        .object({
          autoApprove: z.boolean(),
          limits: z.array(z.object({ contentType: z.string(), weekly: z.number().nullable() })),
        })
        .nullable(),
    }),
  ),
});

async function pending(world: World): Promise<Map<string, string>> {
  const { rows } = Listing.parse((await world.api("GET", "/api/v1/requests?view=pending")).body);
  return new Map(rows.map((row) => [row.label, row.id]));
}

const read = async (world: World, id: string) =>
  Request.parse((await world.api("GET", `/api/v1/requests/${id}`)).body);

function idOf(requests: Map<string, string>, label: string): string {
  const id = requests.get(label);
  if (id === undefined) {
    throw new Error(`no Pending Request for ${label}`);
  }
  return id;
}

const shot = (page: Page, testInfo: TestInfo, name: string) =>
  page.screenshot({ path: testInfo.outputPath(`${name}.png`) });

async function openRequest(page: Page, label: string) {
  await page.getByRole("list", { name: "Requests" }).getByRole("button", { name: label }).click();
  return page.getByRole("dialog", { name: "Pending Request" });
}

const queueBar = (page: Page) => page.getByRole("toolbar", { name: "Selected Requests" });

const barMenu = "Actions for the selected Requests";

// A phone's bar holds its actions in a menu, and a desktop's shows them as buttons.
async function queueAction(page: Page, name: string) {
  if (isPhone(page)) {
    await queueBar(page).getByRole("button", { name: barMenu }).click();
    await clickWhenStill(
      page.getByRole("menu", { name: barMenu }).getByRole("menuitem", { name, exact: true }),
    );
  } else {
    await queueBar(page).getByRole("button", { name, exact: true }).click();
  }
}

async function denyTogether(page: Page, labels: readonly string[]) {
  for (const label of labels) {
    // oxlint-disable-next-line no-await-in-loop -- each pick is a click after the last
    await page.getByRole("checkbox", { name: `Select ${label}` }).click();
  }
  await queueAction(page, "Deny…");
  const deny = page.getByRole("dialog", { name: `Deny ${labels.length} Requests` });
  await deny.getByRole("textbox", { name: "Reason" }).fill("Not this month.");
  await deny.getByRole("button", { name: "Deny", exact: true }).click();
  await expect(toasts(page)).toBeVisible();
}

test("an Admin approves a Request with a trim, one to search by hand, and denies two together", async ({
  adminPage: page,
  world,
}, testInfo) => {
  const requests = await pending(world);
  await page.goto("/requests/pending");
  await expect(
    page.getByRole("list", { name: "Requests" }).getByRole("button", { name: harborNights }),
  ).toBeVisible();
  await shot(page, testInfo, "queue");

  const sheet = await openRequest(page, harborNights);
  await sheet.getByRole("checkbox", { name: "Season 2" }).setChecked(false);
  await sheet
    .getByRole("textbox", { name: "Note on what you left out" })
    .fill("Season 2 next week.");
  await shot(page, testInfo, "sheet-trim");
  await sheet.getByRole("button", { name: "Approve", exact: true }).click();
  await expect(sheet).toBeHidden();
  const trimmed = idOf(requests, harborNights);
  await expect
    .poll(async () => {
      const r = await read(world, trimmed);
      return { pending: r.stage === "pending", levels: r.picks.levels.map((l) => l.label) };
    })
    .toEqual({ pending: false, levels: ["Season 1"] });

  const byHand = await openRequest(page, lanternKeepers);
  // The page leaves only once the Manual search has started; Firefox aborts a request still in flight.
  const started = page.waitForResponse(
    (response) =>
      response.request().method() === "POST" && response.url().endsWith("/manual-search"),
  );
  await byHand.getByRole("button", { name: "Approve and search by hand" }).click();
  await page.waitForURL(/\/works\/[^/]+$/u);
  await started;
  const { workId } = await read(world, idOf(requests, lanternKeepers));
  expect(new URL(page.url()).pathname).toBe(`/works/${workId}`);
  await shot(page, testInfo, "by-hand");

  await page.goto("/requests/pending");
  await denyTogether(page, [longDivision, saltRoad]);
  await shot(page, testInfo, "batch-deny");
  await expect
    .poll(() =>
      Promise.all([longDivision, saltRoad].map((label) => read(world, idOf(requests, label)))),
    )
    .toMatchObject([{ stage: "denied" }, { stage: "denied" }]);
});

test("an Admin sets a Member's Request limits and issues a Signup link that grants them", async ({
  adminPage: page,
  world,
}, testInfo) => {
  const lin = world.manifest.members.find((m) => m.email === "lin@example.test");
  if (lin === undefined) {
    throw new Error("the requests Scenario has no Lin");
  }
  await page.goto(`/accounts/${lin.id}`);
  await page.getByRole("switch", { name: "Approve Requests automatically" }).click();
  await page
    .getByRole("radiogroup", { name: "Movies a week" })
    .getByRole("radio", { name: "Set a limit" })
    .click();
  await page.getByRole("textbox", { name: "Movie Request limit" }).fill("3");
  await shot(page, testInfo, "account-section");
  await page.getByRole("button", { name: "Save" }).click();
  await expect
    .poll(async () => {
      const m = MemberRequests.parse(
        (await world.api("GET", `/api/v1/accounts/${lin.id}/requests`)).body,
      );
      return {
        autoApprove: m.autoApprove,
        movie: m.types.find((t) => t.contentType === "movie")?.override,
      };
    })
    .toEqual({ autoApprove: true, movie: { weekly: 3 } });

  const email = "kai@example.test";
  await page.goto("/accounts");
  await page.getByRole("button", { name: "New Signup link" }).click();
  const dialog = page.getByRole("dialog", { name: "New Signup link" });
  await dialog.getByRole("textbox", { name: "Email" }).fill(email);
  const grant = dialog.getByRole("group", { name: "Requests" });
  await grant.getByRole("switch", { name: "Approve Requests automatically" }).click();
  await grant
    .getByRole("radiogroup", { name: "Series a week" })
    .getByRole("radio", { name: "No limit" })
    .click();
  await shot(page, testInfo, "signup-link-fields");
  await dialog.getByRole("button", { name: "Make the link" }).click();
  await dialog.getByRole("button", { name: "Done" }).click();
  const { links } = Links.parse((await world.api("GET", "/api/v1/signup-links")).body);
  expect(links.find((l) => l.email === email)?.requests).toEqual({
    autoApprove: true,
    limits: [{ contentType: "series", weekly: null }],
  });
});
