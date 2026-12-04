import { HttpResponse, http } from "msw";
import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import type { ConversionsFileAdjust, FilesListedFile } from "../../api/gen/model";
import { problem } from "../../test/handlers";
import { orchardId } from "../../test/library";
import { seedbox } from "../../test/nodes";
import { renderApp } from "../../test/render-app";
import { scannedFiles } from "../../test/scanned-files";
import { workServer } from "../../test/work-server";

const files = () => page.getByRole("list", { name: "Files", exact: true });
const goneFiles = () => page.getByRole("list", { name: "Gone files" });
const forget = () => goneFiles().getByRole("button", { name: /^Forget/u });
const notifications = () => page.getByRole("region", { name: "Messages" });
const goneId = scannedFiles.files[2]?.id;

test("a probed file shows its video, audio, subtitles and duration under Details", async () => {
  renderApp({
    path: `/works/${orchardId}`,
    handlers: workServer({ files: scannedFiles }).handlers,
  });
  const [uhd, hd] = [files().getByRole("listitem").nth(0), files().getByRole("listitem").nth(1)];
  await expect.element(uhd).toMatchTextContent(/2160p\.mkv/u);
  await expect.element(uhd.getByText("TrueHD Atmos · 7.1 · English")).not.toBeInTheDocument();

  await userEvent.click(uhd.getByRole("button", { name: "Details" }));

  for (const line of [
    "x265 · 3840×2160 · 10-bit · Dolby Vision profile 8, HDR10",
    "TrueHD Atmos · 7.1 · English",
    "Dolby Digital · 5.1 · French",
    "English, French (forced)",
    "1 h 52 min",
  ]) {
    // oxlint-disable-next-line no-await-in-loop -- each line is checked on the same open Details
    await expect.element(uhd.getByText(line, { exact: true })).toBeVisible();
  }
  await expect.element(hd).toMatchTextContent(/1080p\.mkv/u);
  await expect.element(hd.getByRole("button", { name: "Details" })).not.toBeInTheDocument();
});

test("a gone file reads gone since the day the scan found it missing, and Forget forgets it", async () => {
  const server = workServer({ files: scannedFiles });
  renderApp({ path: `/works/${orchardId}`, handlers: server.handlers });
  await expect
    .element(goneFiles().getByRole("listitem"))
    .toMatchTextContent(/720p\.mkvmovies\/The Quiet Orchard \(2021\) · Gone since Nov 3/u);

  await userEvent.click(forget());

  await expect.element(goneFiles()).not.toBeInTheDocument();
  expect(server.forgot).toEqual([[goneId]]);
  expect(files().getByRole("listitem").all()).toHaveLength(2);
});

test("Forget on a file another tab already forgot shows no failure", async () => {
  let answered = false;
  renderApp({
    path: `/works/${orchardId}`,
    handlers: [
      http.post("*/api/v1/files/forget", () => {
        answered = true;
        return problem(404, "file_not_found", "No file has that id");
      }),
      ...workServer({ files: scannedFiles }).handlers,
    ],
  });

  await userEvent.click(forget());

  await expect.poll(() => answered).toBe(true);
  await expect.element(forget()).not.toHaveAttribute("aria-busy");
  expect(notifications().query()).toBeNull();
});

test("a file back on disk can't be forgotten, and the toast says where it is", async () => {
  renderApp({
    path: `/works/${orchardId}`,
    handlers: [
      http.post("*/api/v1/files/forget", () =>
        HttpResponse.json(
          {
            status: 409,
            code: "files_not_gone",
            title: "Only gone files can be forgotten",
            detail:
              "movies/The Quiet Orchard (2021)/The Quiet Orchard (2021) - 720p.mkv is on disk.",
          },
          { status: 409, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
      ...workServer({ files: scannedFiles }).handlers,
    ],
  });

  await userEvent.click(forget());

  await expect
    .element(notifications())
    .toMatchTextContent(/^Failed.+The Quiet Orchard \(2021\) - 720p\.mkv/u);
  await expect.element(goneFiles()).toBeVisible();
});

const waitingFor = (adjust: Partial<ConversionsFileAdjust>): ConversionsFileAdjust => ({
  conversionId: "0199e1f2-7a3b-7c4d-8e5f-00000000a001",
  failure: null,
  nodeId: null,
  percent: null,
  place: null,
  start: null,
  state: "waiting",
  ...adjust,
});

const adjustStates = [
  {
    adjust: waitingFor({ place: 3, nodeId: seedbox.id }),
    says: /waiting to be adjusted\. It's 3rd in line on seedbox\./u,
    button: undefined,
  },
  {
    adjust: waitingFor({ state: "adjusting", nodeId: seedbox.id, percent: 42 }),
    says: /Adjusting this file on seedbox\./u,
    button: undefined,
  },
  {
    adjust: waitingFor({
      state: "failed",
      failure: { words: "The new file was 12 minutes shorter than the original." },
    }),
    says: /12 minutes shorter/u,
    button: "Adjust",
  },
  {
    adjust: waitingFor({ state: "canceled" }),
    says: /because you canceled it/u,
    button: "Adjust",
  },
  {
    adjust: waitingFor({ state: "not_adjusted", conversionId: null }),
    says: /isn't adjusted yet/u,
    button: "Adjust",
  },
  {
    adjust: waitingFor({ state: "older", conversionId: null }),
    says: /After download choices changed since then/u,
    button: "Adjust again",
  },
] as const;

const withAdjust = (file: Partial<FilesListedFile>) => ({
  ...scannedFiles,
  files: scannedFiles.files.map((each, index) => (index === 0 ? { ...each, ...file } : each)),
});

test.each(adjustStates)(
  "a file whose adjustment is $adjust.state says so, with $button where one can start",
  async ({ adjust, says, button }) => {
    const posted: string[] = [];
    renderApp({
      path: `/works/${orchardId}`,
      handlers: [
        http.post("*/api/v1/files/:fileId/adjust", ({ params }) => {
          posted.push(String(params["fileId"]));
          return HttpResponse.json({ conversionId: adjust.conversionId }, { status: 202 });
        }),
        ...workServer({ files: withAdjust({ adjust }) }).handlers,
      ],
    });
    const row = files().getByRole("listitem").nth(0);
    await expect.element(row).toMatchTextContent(says);
    if (adjust.state === "adjusting") {
      await expect
        .element(row.getByRole("progressbar", { name: "Adjusting this file" }))
        .toHaveAttribute("aria-valuenow", "42");
    }
    const adjusting = row.getByRole("button", { name: /^Adjust/u });
    if (button === undefined) {
      await expect.element(adjusting).not.toBeInTheDocument();
      return;
    }
    await userEvent.click(row.getByRole("button", { name: new RegExp(`^${button} `, "u") }));
    await expect.poll(() => posted).toEqual([scannedFiles.files[0]?.id]);
  },
);

test("an adjusted file says what adjusting it changed and that it stays MKV", async () => {
  renderApp({
    path: `/works/${orchardId}`,
    handlers: workServer({
      files: withAdjust({
        placedBy: "converted",
        adjusted: {
          version: 2,
          older: false,
          did: {
            container: "mkv",
            containerChanged: false,
            droppedLanguages: ["fr"],
            droppedCommentary: 2,
            added: ["stereo"],
            dolbyVision: false,
            stays: ["truehd"],
          },
        },
      }),
    }).handlers,
  });
  const row = files().getByRole("listitem").nth(0);
  await expect
    .element(row)
    .toMatchTextContent(
      /Adjusted after download: French audio dropped, 2 commentary tracks dropped, stereo track added\.This file stays MKV and keeps its TrueHD audio\./u,
    );
  await userEvent.click(row.getByRole("button", { name: "Details" }));
  await expect.element(row.getByText("SlipStream adjusted the downloaded file.")).toBeVisible();
});
