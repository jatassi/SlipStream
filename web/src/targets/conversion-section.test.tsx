import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { TargetsTarget } from "../api/gen/model";
import { changeOp, noImpact } from "../test/impact";
import { renderApp } from "../test/render-app";
import { keeper, targetHandlers } from "../test/targets";

const refusals = [
  {
    problem: { code: "codec_filtered", field: "Codec", facts: { codec: "h264" } },
    shows: /H\.264/u,
  },
  {
    problem: { code: "codec_filtered", field: "Audio", facts: { audio: "stereo_aac" } },
    shows: /stereo AAC/u,
  },
  {
    problem: { code: "quality_unranked", field: "MaxHeight", facts: { height: "1080" } },
    shows: /1080p/u,
  },
  {
    problem: {
      code: "outside_size",
      field: "Kbps",
      facts: { kbps: "900", minKbps: "1398", maxKbps: "4474" },
    },
    shows: /900 kbps.*1080p.*1,398 kbps to 4,474 kbps/u,
  },
  {
    problem: { code: "outside_size", field: "Kbps", facts: { kbps: "900", minKbps: "1398" } },
    shows: /at least 1,398 kbps/u,
  },
  {
    problem: { code: "steps_audio_filtered", field: "steps.addStereo", facts: {} },
    shows: /can't add a stereo track/u,
  },
] as const;

test.each(refusals)(
  "Conversion settings the server refuses with $problem.code on $problem.field name what refuses",
  async ({ problem, shows }) => {
    const sent: unknown[] = [];
    const refusing = http.post("*/api/v1/targets", async ({ request }) => {
      sent.push(await request.json());
      return HttpResponse.json(
        {
          status: 422,
          code: "conversion_refused",
          title: "These Conversion settings can't make a file this Target accepts",
          problems: [problem],
        },
        { status: 422, headers: { "Content-Type": "application/problem+json" } },
      );
    });
    renderApp({ path: "/settings/targets/new", handlers: [...targetHandlers(), refusing] });
    await userEvent.fill(page.getByRole("textbox", { name: "Name" }), "Phone");
    await userEvent.click(
      page.getByRole("switch", { name: "Make this Target's files from another Target's" }),
    );
    await userEvent.fill(page.getByRole("textbox", { name: "Video bitrate in kbps" }), "900");
    await userEvent.click(page.getByRole("button", { name: "Create Target" }));
    await expect.element(page.getByRole("alert")).toMatchTextContent(shows);
    expect(sent).toEqual([
      expect.objectContaining({
        conversion: {
          codec: "h264",
          maxHeight: 1080,
          kbps: 900,
          depth: 8,
          range: "sdr",
          keepDolbyVision: false,
          curve: "bt2390",
          audio: "copy",
          dropCommentary: true,
          container: "mkv",
          runOnNodeId: null,
        },
      }),
    ]);
  },
);

const phone: TargetsTarget = {
  ...keeper,
  conversion: {
    codec: "hevc",
    maxHeight: 720,
    kbps: 2000,
    depth: 10,
    range: "sdr",
    keepDolbyVision: false,
    curve: "bt2390",
    audio: "stereo_aac",
    dropCommentary: true,
    container: "mp4",
    runOnNodeId: null,
    version: 2,
    older: 3,
    causes: [],
  },
};
const row = (workId: string, title: string, files: number) => ({
  workId,
  title,
  files,
  seconds: 3600,
  bytes: 1_000_000_000,
  addedAt: "2026-11-01T00:00:00Z",
  requested: false,
});
const remake = {
  older: 3,
  rows: [
    row("0199e1f2-7a3b-7c4d-8e5f-0000000000b1", "Heat", 1),
    row("0199e1f2-7a3b-7c4d-8e5f-0000000000b2", "Ronin", 2),
  ],
};
test("a save while files made with older settings remain remakes only the picked Works", async () => {
  const op = changeOp(
    "put",
    `*/api/v1/targets/${phone.id}`,
    (query) => (query.get("preview") === "true" ? { ...noImpact, remake } : noImpact),
    { target: phone },
  );
  renderApp({
    path: `/settings/targets/${phone.id}`,
    handlers: [...targetHandlers([phone]), op.handler],
  });
  await expect.element(page.getByText("3 files were made with older settings.")).toBeVisible();
  await userEvent.click(page.getByRole("button", { name: "Save", exact: true }));
  const dialog = page.getByRole("dialog");
  await userEvent.click(dialog.getByRole("checkbox", { name: "Ronin" }));
  await userEvent.click(dialog.getByRole("button", { name: "Save and remake 2 files" }));
  await expect
    .poll(() => op.sent.at(-1)?.query)
    .toEqual({
      unwanted: "delete",
      confirm: "0",
      confirmRemake: "2",
    });
  expect(op.sent.at(-1)?.body).toEqual(
    expect.objectContaining({ remake: ["0199e1f2-7a3b-7c4d-8e5f-0000000000b2"] }),
  );
});

test("turning on Conversion settings starts the bitrate at the Target's default", async () => {
  renderApp({ path: `/settings/targets/${keeper.id}`, handlers: targetHandlers() });
  await userEvent.click(
    page.getByRole("switch", { name: "Make this Target's files from another Target's" }),
  );
  await expect
    .element(page.getByRole("textbox", { name: "Video bitrate in kbps" }))
    .toHaveValue(String(keeper.defaultKbps));
});
