import { z } from "zod";

import { type World, expect, test } from "./fixtures.ts";
import { add } from "./library.ts";

test.use({ scenario: "adjust" });
test.describe.configure({ timeout: 180_000 });

const heat = "Heat (1995)/Heat (1995) - 2160p HDR.mkv";
const Targets = z.object({
  targets: z.array(z.object({ id: z.string(), name: z.string() })),
});
const Files = z.object({
  files: z.array(
    z.object({
      path: z.string(),
      adjusted: z.object({ did: z.object({ added: z.array(z.string()) }) }).nullable(),
    }),
  ),
});
const Played = z.object({
  data: z.object({ result: z.object({ session: z.string() }) }),
});
const Row = z.object({
  action: z.string(),
  wait: z.object({ code: z.string() }).nullable(),
});
const Conversions = z.object({
  attention: z.array(Row),
  converting: z.array(Row),
  next: z.array(z.object({ rows: z.array(Row) })),
});

async function added(world: World, workId: string): Promise<readonly string[] | null> {
  const { files } = Files.parse((await world.api("GET", `/api/v1/works/${workId}/files`)).body);
  return files.find((file) => file.path === heat)?.adjusted?.did.added ?? null;
}

// Heat is grabbed as a script would and its file adjusted by 2160p HDR's
// choices on landing, then Living room Plex plays it, so the adjustment a
// changed choice queues holds its swap until the play stops.
async function playingAdjusted(world: World) {
  const workId = await add(world, "9000301", "all");
  expect((await world.api("POST", `/api/v1/works/${workId}/search`)).status).toBe(202);
  await expect
    .poll(() => added(world, workId), {
      message: "Heat's file is adjusted",
      timeout: 90_000,
    })
    .toEqual(["stereo"]);
  const items = world.fw.capture("plex-items");
  await expect
    .poll(async () => (await items.list()).length, {
      message: "Living room Plex lists Heat",
      timeout: 30_000,
    })
    .toBeGreaterThan(0);
  const played = Played.parse(
    await world.fw.cue("plex-play", {
      path: `/media/movies/${heat}`,
      user: "plex-admin",
      player: "Office PC",
      playerKey: "office-pc",
      video: "direct",
      audio: "direct",
      subtitles: "none",
    }),
  );
  const { targets } = Targets.parse((await world.api("GET", "/api/v1/targets")).body);
  const target = targets.find((entry) => entry.name === "2160p HDR");
  if (target === undefined) {
    throw new Error("the Scenario has no 2160p HDR");
  }
  return { workId, targetId: target.id, session: played.data.result.session };
}

test("turning on a choice adjusts the existing file, which the Grab's Conversion stop shows until it lands", async ({
  adminPage: page,
  world,
}) => {
  const { workId, targetId, session } = await playingAdjusted(world);

  await page.goto(`/settings/targets/${targetId}`);
  await page.getByRole("switch", { name: "Add a 5.1 Dolby Digital track" }).click();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  const dialog = page.getByRole("dialog", {
    name: /^Adjust existing .+ in 2160p HDR$/u,
  });
  await dialog.getByRole("button", { name: "Next" }).click();
  await dialog.getByRole("button", { name: /^Save and adjust 1 /u }).click();
  await expect(dialog).toBeHidden();

  await page.goto("/activity");
  const adjusting = page.getByRole("img", {
    name: "Heat is Available. Its file is being adjusted.",
  });
  await expect(adjusting).toBeVisible({ timeout: 60_000 });
  await expect
    .poll(
      async () => {
        const { attention, converting, next } = Conversions.parse(
          (await world.api("GET", "/api/v1/conversions")).body,
        );
        return [...attention, ...converting, ...next.flatMap((lane) => lane.rows)]
          .filter((row) => row.action === "adjust")
          .map((row) => row.wait?.code);
      },
      { message: "the adjustment waits for the play", timeout: 60_000 },
    )
    .toEqual(["playing"]);

  await world.fw.cue("plex-stop", { session });
  await expect
    .poll(() => added(world, workId), {
      message: "the adjusted file lands",
      timeout: 60_000,
    })
    .toEqual(["stereo", "ac3"]);
  await expect(adjusting).toBeHidden({ timeout: 30_000 });
});
