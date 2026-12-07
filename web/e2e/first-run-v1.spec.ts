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

// The address step saves the address Reset links carry. The steps between
// it and SlipStream v1 have their own spec, so they're skipped by API, and
// the Admin's TVDB key is saved as Settings would, since TVDB answers
// nothing without one.
async function toTheV1Step(page: Page): Promise<void> {
  await page.goto("/");
  await expect(heading(page, "Where people reach SlipStream")).toBeVisible();
  await page.getByRole("button", { name: "Continue" }).click();
  await expect(heading(page, "Add a passkey")).toBeVisible();
  const skipped = await page.evaluate(async () => {
    const key = await fetch("/api/v1/metadata/providers/tvdb/key", {
      method: "PUT",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ key: "fake-world-tvdb-key" }),
    });
    const steps = ["passkey", "backup", "media", "language", "roots", "downloads", "trash", "targets"];
    const statuses = [key.status];
    for (const step of steps) {
      const response = await fetch(`/api/v1/first-run/steps/${step}`, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ outcome: "skipped" }),
      });
      statuses.push(response.status);
    }
    return statuses;
  });
  expect(skipped.every((status) => status === 200)).toBe(true);
  await page.goto("/setup/slipstream-v1");
  await expect(heading(page, "Bring in SlipStream v1")).toBeVisible();
}

const Library = z.object({ rows: z.array(z.object({ label: z.string() })) });

const libraryLabels = async (page: Page): Promise<string[]> =>
  Library.parse(
    await page.evaluate(async () => (await fetch("/api/v1/library?contentType=movie")).json()),
  ).rows.map((row) => row.label);

test("a new Admin brings in SlipStream v1 from where it was found, sends Reset links and adds the folder v1 never listed", async ({
  page,
  world,
}) => {
  await claim(page, world);
  await toTheV1Step(page);
  const found = page
    .getByRole("list", { name: "SlipStream v1 databases found" })
    .getByRole("listitem");
  await expect(found.getByText(/^Found on home: .+slipstream\.db$/u)).toBeVisible();
  await found.getByRole("button", { name: "Use this file" }).click();
  const bringIn = page.getByRole("button", { name: "Bring in", exact: true });
  await expect(bringIn).toBeVisible({ timeout: 60_000 });

  const folders = page.getByRole("list", { name: "Library folders" }).getByRole("listitem");
  for (const folder of await folders.all()) {
    await folder.getByRole("button", { name: "Add a library root" }).click();
    const dialog = page.getByRole("dialog", { name: "Add a library root" });
    await dialog.getByRole("button", { name: "Add", exact: true }).click();
    await expect(dialog).toBeHidden();
  }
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

  await bringIn.click();
  await expect(
    page.getByText(
      "Brought in 2 movies, 1 series, 2 people, 2 Requests and 1 notification connection.",
    ),
  ).toBeVisible({ timeout: 120_000 });
  const mail = world.fw.capture("mail");
  await page.getByRole("button", { name: "Send Reset links" }).click();
  for (const to of ["maya@example.test", "theo@example.test"]) {
    const { data } = Mail.parse(await mail.wait({ where: { to: JSON.stringify([to]) } }));
    expect(data.subject).toBe(`Set your PIN for ${new URL(world.node.browserUrl).hostname}`);
    expect(data.text).toMatch(new RegExp(`${world.node.browserUrl}/reset#token=[\\w-]+`, "u"));
  }

  await page.getByRole("button", { name: "Continue" }).click();
  await expect(heading(page, "First setup")).toBeVisible();
  await page.getByRole("link", { name: "1 folder waits in Pending imports" }).click();
  const stray = page.getByRole("listitem", { name: "Copper Kettle (2012) {tmdb-9000105}" });
  await expect(stray.getByText("Copper Kettle (2012) wasn't in SlipStream v1.")).toBeVisible();
  await stray.getByRole("button", { name: "Add", exact: true }).click();
  await expect(stray).toHaveCount(0);
  await expect.poll(() => libraryLabels(page)).toContain("Copper Kettle");
});
