import type { Page } from "@playwright/test";
import { z } from "zod";

import { type World, expect, test } from "./fixtures.ts";

test.use({ scenario: "first-run" });
test.describe.configure({ timeout: 240_000 });

const heading = (page: Page, name: string) => page.getByRole("heading", { name, level: 1 });

const Mail = z.object({
  data: z.object({ to: z.array(z.string()), subject: z.string(), text: z.string() }),
});

// The claim answers with the session cookie, so it runs in the page, where
// the browser reaches the Node's name.
async function claim(page: Page, world: World): Promise<void> {
  await page.goto("/setup");
  const status = await page.evaluate(
    async (setupCode) => {
      const response = await fetch("/api/v1/setup/controller", {
        method: "POST",
        headers: { "X-Setup-Code": setupCode, "Content-Type": "application/json" },
        body: JSON.stringify({
          email: "grace@example.test",
          displayName: "Grace Hopper",
          pin: "1357",
        }),
      });
      return response.status;
    },
    await world.setupCode(),
  );
  expect(status).toBe(201);
}

// The address step saves the address Reset links carry, typed in because a
// browser on the Node's IP address is offered the machine's name. The steps between
// it and SlipStream v1 have their own spec, so they're skipped by API, and
// the Admin's TVDB key is saved as Settings would, since TVDB answers
// nothing without one.
async function toTheV1Step(page: Page, world: World): Promise<void> {
  await page.goto("/");
  await expect(heading(page, "Where people reach SlipStream")).toBeVisible();
  await page.getByRole("textbox", { name: "Address" }).fill(world.node.browserUrl);
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(heading(page, "Where people reach SlipStream")).toBeHidden();
  const steps = [
    "passkey",
    "backup",
    "media",
    "language",
    "roots",
    "downloads",
    "trash",
    "targets",
  ];
  const puts: [string, unknown][] = [
    ["/api/v1/metadata/providers/tvdb/key", { key: "fake-world-tvdb-key" }],
    ...steps.map((step): [string, unknown] => [
      `/api/v1/first-run/steps/${step}`,
      { outcome: "skipped" },
    ]),
  ];
  const skipped = await page.evaluate(
    (calls) =>
      Promise.all(
        calls.map(
          async ([path, body]) =>
            (
              await fetch(path, {
                method: "PUT",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(body),
              })
            ).status,
        ),
      ),
    puts,
  );
  expect(skipped.every((status) => status === 200)).toBe(true);
  await page.goto("/setup/slipstream-v1");
  await expect(heading(page, "Bring in SlipStream v1")).toBeVisible();
}

const Library = z.object({ rows: z.array(z.object({ label: z.string() })) });

const libraryLabels = async (page: Page): Promise<string[]> =>
  Library.parse(
    await page.evaluate(async (): Promise<unknown> =>
      (await fetch("/api/v1/library?contentType=movie")).json(),
    ),
  ).rows.map((row) => row.label);

async function addRoot(page: Page, folder: number): Promise<void> {
  await page
    .getByRole("list", { name: "Library folders" })
    .getByRole("button", { name: "Add a library root" })
    .nth(folder)
    .click();
  const dialog = page.getByRole("dialog", { name: "Add a library root" });
  await dialog.getByRole("button", { name: "Add", exact: true }).click();
  await expect(dialog).toBeHidden();
}

async function preview(page: Page): Promise<void> {
  const found = page
    .getByRole("list", { name: "SlipStream v1 databases found" })
    .getByRole("listitem");
  await expect(found.getByText("Found on home:", { exact: true })).toBeVisible();
  await expect(found.getByText(/slipstream\.db$/u)).toBeVisible();
  await found.getByRole("button", { name: "Use this file" }).click();
  await expect(page.getByRole("button", { name: "Bring in", exact: true })).toBeVisible({
    timeout: 60_000,
  });
  await addRoot(page, 0);
  await addRoot(page, 1);
  const theo = page.getByRole("textbox", { name: "Email for theo" });
  await theo.fill("theo@");
  await theo.blur();
  await expect(theo).toHaveAccessibleDescription("Enter an email like name@example.com.");
  await theo.fill("theo@example.test");
  await theo.blur();
  await expect(theo).not.toHaveAccessibleDescription("Enter an email like name@example.com.");
  await expect(
    page.getByText(
      "SlipStream will bring in 2 movies, 1 series, 2 people, 2 Requests and 1 notification connection. 13 settings stay behind. Details lists why.",
    ),
  ).toBeVisible();
}

async function bringInAndSend(page: Page, world: World): Promise<void> {
  await page.getByRole("button", { name: "Bring in", exact: true }).click();
  await expect(
    page.getByText(
      "Brought in 2 movies, 1 series, 2 people, 2 Requests and 1 notification connection.",
    ),
  ).toBeVisible({ timeout: 120_000 });
  const mail = world.fw.capture("mail");
  await page.getByRole("button", { name: "Send Reset links" }).click();
  const sent = await Promise.all(
    ["maya@example.test", "theo@example.test"].map(async (to) =>
      Mail.parse(await mail.wait({ where: { to: JSON.stringify([to]) } })),
    ),
  );
  for (const { data } of sent) {
    expect(data.subject).toBe(`Set your PIN for ${new URL(world.node.browserUrl).hostname}`);
    expect(data.text).toMatch(new RegExp(`${world.node.browserUrl}/reset#token=[\\w-]+`, "u"));
  }
  await expect(page.getByText("Sent 2 of 2 emails.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Download the list" })).toBeVisible();
}

test("a new Admin brings in SlipStream v1 from where it was found, sends Reset links and adds the folder v1 never listed", async ({
  page,
  world,
}) => {
  await claim(page, world);
  await toTheV1Step(page, world);
  await preview(page);
  await bringInAndSend(page, world);

  await page.getByRole("button", { name: "Continue" }).click();
  await expect(heading(page, "First setup")).toBeVisible();
  await page.getByRole("link", { name: "1 folder waits in Pending imports." }).click();
  const stray = page.getByRole("listitem", { name: "Copper Kettle (2012) {tmdb-9000105}" });
  await expect(stray.getByText("Copper Kettle (2012) wasn't in SlipStream v1.")).toBeVisible();
  await stray.getByRole("button", { name: "Add", exact: true }).click();
  await expect(stray).toHaveCount(0);
  await expect.poll(() => libraryLabels(page)).toContain("Copper Kettle");
});
