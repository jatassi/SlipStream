import { z } from "zod";

import { type World, expect, expectAccessible, test } from "./fixtures.ts";

test.use({ scenario: "update-everywhere" });
test.describe.configure({ timeout: 300_000 });

const Listed = z.object({
  backups: z.array(z.object({ id: z.string(), trigger: z.string(), state: z.string() })),
});

async function backups(world: World): Promise<z.infer<typeof Listed>["backups"]> {
  return Listed.parse((await world.api("GET", "/api/v1/backups")).body).backups;
}

// The newest good Backup can't be deleted, so a manual one goes first.
async function deleteUpdateBackup(world: World): Promise<void> {
  const update = (await backups(world)).find(({ trigger }) => trigger === "update");
  if (update === undefined) {
    throw new Error("the update left no update Backup");
  }
  expect((await world.api("POST", "/api/v1/backups")).status).toBe(202);
  await expect
    .poll(async () =>
      (await backups(world)).some(
        ({ trigger, state }) => trigger === "manual" && state === "verified",
      ),
    )
    .toBe(true);
  expect((await world.api("DELETE", `/api/v1/backups/${update.id}`)).status).toBe(200);
}

test("Update now installs 9.0.1 on home and seedbox, leaves nas-docker to its Admin, and Roll back says why it goes", async ({
  adminPage: page,
  world,
}) => {
  await page.goto("/settings/updates");
  const main = page.getByRole("main");
  const nodes = main.getByRole("list", { name: "Nodes" });
  await expect(main).toContainText("9.0.1 is available.");
  await main.getByRole("button", { name: "Details" }).click();
  await expect(main.getByRole("term").filter({ hasText: "Last check that worked" })).toBeVisible();
  await expect(main.getByRole("term").filter({ hasText: "Signed with key" })).toHaveCount(0);
  await expect(main.getByRole("button", { name: "Roll back" })).toHaveCount(0);

  await main.getByRole("button", { name: "Update now" }).click();
  const dialog = page.getByRole("dialog", { name: "Update to 9.0.1?" });
  await expect(dialog).toContainText("No jobs are running");
  await expect(dialog).toContainText("nas-docker");
  await dialog.getByRole("button", { name: "Update now" }).click();

  await expect(nodes.getByRole("listitem", { name: "home" })).toContainText("9.0.1", {
    timeout: 120_000,
  });
  await expect(nodes.getByRole("listitem", { name: "seedbox" })).toContainText(
    /9\.0\.1\s*Up to date/u,
    { timeout: 120_000 },
  );
  const docker = nodes.getByRole("listitem", { name: "nas-docker" });
  await expect(docker).toContainText("9.0.0");
  await expect(docker.getByRole("textbox", { name: "Image" })).toHaveValue(
    "ghcr.io/jatassi/slipstream:9.0.1",
  );
  await expect(main.getByRole("term").filter({ hasText: "Signed with key" })).toBeVisible();
  await expect(main.getByRole("button", { name: "Update now" })).toHaveCount(0);
  await expect(main.getByRole("button", { name: "Roll back" })).toBeEnabled();
  await expectAccessible(page);

  await deleteUpdateBackup(world);
  await page.reload();
  const rollBack = main.getByRole("button", { name: "Roll back" });
  await expect(rollBack).toBeDisabled();
  await expect(rollBack).toHaveAccessibleDescription(
    /^The Backup taken before the update to 9\.0\.1 was deleted\./u,
  );
});
