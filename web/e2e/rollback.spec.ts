import { z } from "zod";

import { signIn } from "../harness/sign-in.ts";
import { type World, expect, expectAccessible, test } from "./fixtures.ts";

test.use({ scenario: "update-rollback" });
test.describe.configure({ timeout: 300_000 });

const Versions = z.object({ nodes: z.array(z.object({ version: z.string().nullable() })) });

const refused = (error: unknown): boolean =>
  error instanceof TypeError &&
  error.cause instanceof Error &&
  "code" in error.cause &&
  error.cause.code === "ECONNREFUSED";

// Home restarts into 9.0.1 too, and refuses connections until it is back.
async function everyNodeOn(world: World, version: string): Promise<boolean> {
  let answer;
  try {
    answer = await world.api("GET", "/api/v1/updates");
  } catch (error) {
    if (refused(error)) {
      return false;
    }
    throw error;
  }
  return (
    answer.status === 200 &&
    Versions.parse(answer.body).nodes.every((node) => node.version === version)
  );
}

// The rollback replaces the API key, so the world's key reads nothing after it.
async function updateEveryNode(world: World): Promise<void> {
  expect((await world.api("POST", "/api/v1/updates/install", { version: "9.0.1" })).status).toBe(
    202,
  );
  await expect.poll(() => everyNodeOn(world, "9.0.1"), { timeout: 120_000 }).toBe(true);
}

test("Roll back typed to confirm restores home's update Backup, signs everyone out, and both Nodes go back to 9.0.0", async ({
  adminPage: page,
  world,
}) => {
  await updateEveryNode(world);
  await page.goto("/settings/updates");
  const main = page.getByRole("main");
  await main.getByRole("button", { name: "Roll back" }).click();

  const dialog = page.getByRole("dialog", { name: "Roll back to 9.0.0?" });
  const confirm = dialog.getByRole("button", { name: "Roll back" });
  await expect(confirm).toBeDisabled();
  await expectAccessible(page);
  await dialog.getByRole("textbox", { name: "Type 9.0.0 to confirm" }).fill("9.0.1");
  await expect(confirm).toBeDisabled();
  await dialog.getByRole("textbox", { name: "Type 9.0.0 to confirm" }).fill("9.0.0");
  await confirm.click();
  // The dialog follows home across its restart and opens Sign in itself, so
  // the signed-out answers during the restart never send the tab there first.
  await expect(page.getByRole("dialog", { name: "Rolling back to 9.0.0" })).toBeVisible();
  await expect(page).toHaveURL(/\/sign-in$/u, { timeout: 120_000 });

  await signIn(page, world.admin());
  await page.goto("/settings/updates");
  const nodes = main.getByRole("list", { name: "Nodes" });
  await expect(nodes.getByRole("listitem", { name: "home" })).toContainText(/^home\s*9\.0\.0/u);
  await expect(nodes.getByRole("listitem", { name: "seedbox" })).toContainText(
    /^seedbox\s*9\.0\.0/u,
    { timeout: 120_000 },
  );
  await expect(main.getByRole("button", { name: "Roll back" })).toHaveCount(0);
  await expect(main.getByRole("button", { name: "Update now" })).toBeVisible();
});
