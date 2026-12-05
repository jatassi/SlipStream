import { z } from "zod";

import { front } from "../harness/manifest.ts";
import { expect, test } from "./fixtures.ts";
import { toasts } from "./library.ts";
import { openSettingsSection } from "./shell.ts";

const Sent = z.object({ profile: z.string(), status: z.number(), dump: z.string() });

test("a Webhook added with two headers passes its Test at the sink, and a new Work rings the bell", async ({
  adminPage: page,
  world,
}) => {
  await openSettingsSection(page, "Notifications");
  await page.getByRole("button", { name: "Add a connection" }).click();
  const choose = page.getByRole("dialog");
  await choose.getByRole("radio", { name: "Webhook" }).click();
  await choose.getByRole("button", { name: "Next" }).click();
  const sheet = page.getByRole("dialog", { name: "Add Webhook" });
  await sheet
    .getByLabel("URL", { exact: true })
    .fill(`${front(world.manifest, "notify-sink", "home")}/hook/slipstream/webhook-token`);
  await sheet.getByRole("button", { name: "Details" }).click();
  await sheet.getByLabel("Headers").fill("X-Key: one\nX-Room: den");
  await sheet.getByRole("button", { name: "Test" }).click();
  await expect(sheet.getByText("The Test passed. home sent the message.")).toBeVisible();
  const sent = Sent.parse(
    (await world.fw.capture("notify").wait({ where: { profile: "webhook" } })).data,
  );
  expect(sent.status).toBe(204);
  expect(sent.dump).toContain("X-Key: [set]\n");
  expect(sent.dump).toContain("X-Room: [set]\n");
  await sheet.getByRole("button", { name: "Save" }).click();
  await expect(toasts(page).getByText("Added Webhook")).toBeVisible();

  const added = await world.api("POST", "/api/v1/works", {
    contentType: "movie",
    key: "9000001",
    preset: "all",
  });
  expect(added.status, "The Quiet Orchard is added").toBe(200);
  await page.goto("/");
  await page.getByRole("button", { name: "Notifications, 1 unread" }).click();
  await expect(
    page.getByRole("dialog", { name: "Notifications" }).getByText(/Added The Quiet Orchard/u),
  ).toBeVisible();
});
