import type { Page } from "@playwright/test";
import { z } from "zod";

import { type World, expect, test } from "./fixtures.ts";
import { clickWhenStill } from "./still.ts";

test.use({ scenario: "first-run" });
test.describe.configure({ timeout: 180_000 });

// The page makes each call, because the claim's session cookie lives in the
// browser and only the browser maps the Node's name.
function call(
  page: Page,
  method: string,
  path: `/api/v1/${string}`,
  body?: unknown,
): Promise<{ status: number; body: unknown }> {
  return page.evaluate(
    async ([m, p, b]) => {
      const response = await fetch(p, {
        method: m,
        ...(b === undefined
          ? {}
          : { headers: { "Content-Type": "application/json" }, body: JSON.stringify(b) }),
      });
      const text = await response.text();
      return { status: response.status, body: text === "" ? null : (JSON.parse(text) as unknown) };
    },
    [method, path, body] as const,
  );
}

async function claim(page: Page, world: World): Promise<void> {
  await page.goto("/setup");
  const status = await page.evaluate(
    async (setupCode) =>
      (
        await fetch("/api/v1/setup/controller", {
          method: "POST",
          headers: { "X-Setup-Code": setupCode, "Content-Type": "application/json" },
          body: JSON.stringify({ email: "grace@example.test", displayName: "Grace", pin: "1357" }),
        })
      ).status,
    await world.setupCode(),
  );
  expect(status).toBe(201);
}

// The steps before TRaSH Guides have their own specs, so they are passed by the API.
async function toTrashStep(page: Page): Promise<void> {
  for (const step of ["address", "passkey", "backup", "media", "language", "roots", "downloads"]) {
    // oxlint-disable-next-line no-await-in-loop -- first setup takes its steps in order
    const reply = await call(page, "PUT", `/api/v1/first-run/steps/${step}`, {
      outcome: step === "roots" || step === "passkey" ? "skipped" : "done",
    });
    expect(reply.status, `the ${step} step is passed`).toBe(200);
  }
  await page.goto("/setup");
  await expect(
    page.getByRole("heading", { name: "Start from TRaSH Guides", level: 1 }),
  ).toBeVisible();
}

const Targets = z.object({
  targets: z.array(
    z.object({
      id: z.string(),
      name: z.string(),
      tiers: z.array(z.array(z.string()).nullable()),
      cutoff: z.string(),
      filters: z.array(z.unknown()),
      holdSeconds: z.number(),
      propers: z.string(),
      sizes: z.array(z.unknown()),
      scores: z.object({
        formats: z.array(z.object({ formatId: z.string(), score: z.number() })),
        minimum: z.number(),
        upgradeUntil: z.number(),
        increment: z.number(),
      }),
    }),
  ),
});

const TrashStatus = z.object({ checkedAt: z.string().nullable() });

// Continue runs the check, which downloads TRaSH Guides.
async function checkedOnContinue(page: Page): Promise<void> {
  await expect
    .poll(async () => TrashStatus.parse((await call(page, "GET", "/api/v1/trash-guides")).body), {
      message: "Continue ran the check, which downloaded TRaSH Guides",
      timeout: 30_000,
    })
    .toMatchObject({ checkedAt: expect.any(String) });
}

// Check now starts once the check Continue started is done.
async function checkNow(page: Page): Promise<void> {
  await expect
    .poll(async () => (await call(page, "POST", "/api/v1/trash-guides/check")).status, {
      message: "Check now starts",
      timeout: 30_000,
    })
    .toBe(202);
}

const Formats = z.object({ formats: z.array(z.object({ id: z.string(), name: z.string() })) });

// HD Bluray Tier 01 scores 1800 in TRaSH Guides' snapshot A and 1850 in B.
// Scoring it 1700 here first makes B's change a Conflict.
async function editTierScore(page: Page, targetName: string): Promise<void> {
  const { formats } = Formats.parse((await call(page, "GET", "/api/v1/custom-formats")).body);
  const tier = formats.find((format) => format.name === "HD Bluray Tier 01");
  const { targets } = Targets.parse((await call(page, "GET", "/api/v1/targets")).body);
  const target = targets.find((one) => one.name === targetName);
  expect(tier, "the Target brought HD Bluray Tier 01").toBeDefined();
  expect(target, `the Target ${targetName} exists`).toBeDefined();
  if (tier === undefined || target === undefined) {
    return;
  }
  const { id, scores, ...rest } = target;
  const edited = await call(page, "PUT", `/api/v1/targets/${id}`, {
    ...rest,
    scores: {
      ...scores,
      formats: scores.formats.map(({ formatId, score }) => ({
        formatId,
        score: formatId === tier.id ? 1700 : score,
      })),
    },
  });
  expect(edited.status, "the score is edited").toBe(200);
}

// Nothing came from TRaSH Guides after first setup, so Last update holds no
// entry, though History already holds others, such as new Health items.
async function expectNoLastUpdate(page: Page): Promise<void> {
  await page.goto("/settings/trash-guides");
  await expect(page.getByText(/follow TRaSH Guides as of/u)).toBeVisible();
  await expect(page.getByRole("region", { name: "Last update" })).toHaveCount(0);
}

// Needs you leads to the review sheet, where the Conflict takes TRaSH Guides' score.
async function takeTrashScoreFromNeedsYou(page: Page): Promise<void> {
  await page.goto("/");
  const waiting = page
    .getByRole("region", { name: "Needs you" })
    .getByRole("link", { name: /changes? from TRaSH Guides needs? your review\./u });
  await expect(waiting).toBeVisible({ timeout: 30_000 });
  await waiting.click();
  await expect(page.getByText(/changes? from TRaSH Guides needs? your review\./u)).toBeVisible();
  await page.getByRole("button", { name: "Review the changes" }).click();
  const sheet = page.getByRole("dialog", { name: "Changes from TRaSH Guides" });
  const tier = sheet.getByRole("region", { name: "1080p" });
  await expect(tier.getByText("Score for HD Bluray Tier 01")).toBeVisible();
  await expect(tier.getByText("Conflict")).toBeVisible();
  await tier.getByRole("radio", { name: "Use TRaSH Guides" }).click();
  await sheet.getByRole("button", { name: "Save 1 choice" }).click();
}

test("an Admin starts from TRaSH Guides in first setup and resolves a Conflict in the review sheet", async ({
  page,
  world,
}) => {
  await claim(page, world);
  await toTrashStep(page);

  const rows = page.getByRole("list", { name: "Start from TRaSH Guides" });
  await expect(rows.getByRole("combobox", { name: "Movies" })).toContainText("Recommended");
  await expect(rows.getByRole("combobox", { name: "TV" })).toContainText("Recommended");
  await rows.getByRole("combobox", { name: "File names" }).click();
  await clickWhenStill(page.getByRole("option", { name: "Plex" }));
  await page.getByRole("button", { name: "Continue" }).click();

  await expect(
    page.getByRole("heading", { name: "What SlipStream grabs", level: 1 }),
  ).toBeVisible();
  const grabs = page.getByRole("list", { name: "What SlipStream grabs" });
  await expect(grabs.getByRole("listitem", { name: "Movies" })).toContainText("Edit 1080p");
  await expect(grabs.getByRole("listitem", { name: "TV" })).toContainText("Edit WEB-1080p");

  await checkedOnContinue(page);
  await editTierScore(page, "1080p");
  const finished = await call(page, "POST", "/api/v1/first-run/finish");
  expect(finished.status, "first setup is finished").toBe(204);

  await expectNoLastUpdate(page);

  await world.fw.cue("trash-next", {});
  await checkNow(page);

  await takeTrashScoreFromNeedsYou(page);

  await expect(page.getByRole("region", { name: "Messages" })).toContainText("Saved your choice.");
  const { targets } = Targets.parse((await call(page, "GET", "/api/v1/targets")).body);
  const scored = targets.find((one) => one.name === "1080p")?.scores.formats ?? [];
  expect(scored.map((one) => one.score)).toContain(1850);

  await expect(page.getByRole("region", { name: "Last update" })).toContainText(
    "Applied changes from TRaSH Guides",
  );
});
