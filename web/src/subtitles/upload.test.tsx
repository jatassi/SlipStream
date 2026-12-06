import { expect, test } from "vitest";
import { page, userEvent } from "vitest/browser";

import { problem } from "../test/handlers";
import { orchardId } from "../test/library";
import { renderApp } from "../test/render-app";
import { scannedFiles } from "../test/scanned-files";
import {
  met,
  missing,
  openOrchard,
  subtitleRow,
  subtitlesServer,
  uhdSubtitles,
} from "../test/subtitles-work";
import { workServer } from "../test/work-server";

const title = "English subtitle for The Quiet Orchard (2021) - 2160p.mkv";
const cue = "1\n00:00:01,000 --> 00:00:02,000\nHello\n";

function open(world: Omit<Parameters<typeof subtitlesServer>[0], "work">) {
  const subtitles = subtitlesServer({
    work: { reports: [], files: [uhdSubtitles([missing("en", "none_passed")])] },
    ...world,
  });
  renderApp({
    path: `/works/${orchardId}`,
    handlers: [...subtitles.handlers, ...workServer({ files: scannedFiles }).handlers],
  });
  return subtitles;
}

async function openUpload() {
  await userEvent.click(
    page
      .getByRole("list", { name: "Subtitles" })
      .getByRole("listitem")
      .filter({ hasText: "English" })
      .getByRole("button", { name: "Upload" }),
  );
  const dialog = page.getByRole("dialog", { name: title });
  await expect.element(dialog).toBeVisible();
  return dialog;
}

test("a file over 5 MB is refused before anything is sent", async () => {
  const world = open({});
  const dialog = await openUpload();
  await userEvent.upload(
    dialog.getByLabelText("Subtitle file"),
    new File([new Uint8Array((5 << 20) + 1)], "big.srt"),
  );
  await expect.element(dialog.getByText("Use a subtitle file of 5 MB or smaller.")).toBeVisible();
  expect(world.calls).toEqual([]);
});

test("a dropped file is sent in base64, and a refusal shows in the dialog", async () => {
  const world = open({
    upload: () =>
      problem(
        409,
        "audio_not_scanned",
        "SlipStream hasn't scanned the file's audio yet",
        "SlipStream checks a subtitle's timing against the file's audio and hasn't scanned it yet. Try again after the scan finishes.",
      ),
  });
  const dialog = await openUpload();
  const drop = new DataTransfer();
  drop.items.add(new File([cue], "Orchard.en.srt"));
  dialog
    .getByRole("group", { name: "Subtitle file" })
    .element()
    .dispatchEvent(new DragEvent("drop", { dataTransfer: drop, bubbles: true }));
  await expect
    .element(
      dialog.getByText(
        "SlipStream checks a subtitle's timing against the file's audio and hasn't scanned it yet. Try again after the scan finishes.",
      ),
    )
    .toBeVisible();
  expect(world.uploads).toEqual([{ name: "Orchard.en.srt", bytes: btoa(cue) }]);
});

test("Mark bad on an uploaded subtitle says the Admin's own file is deleted, and shows a refusal in the dialog", async () => {
  openOrchard({
    work: {
      reports: [],
      files: [uhdSubtitles([met("en", { source: "upload", provider: null, final: true })])],
    },
    markBad: () =>
      problem(
        404,
        "subtitle_not_found",
        "The file has no subtitle in that language",
        "This file has no subtitle in that language to mark bad.",
      ),
  });
  await userEvent.click(
    subtitleRow("English").getByRole("button", { name: "More for English subtitles" }),
  );
  await userEvent.click(page.getByRole("menuitem", { name: "Mark bad…" }));
  const dialog = page.getByRole("dialog", {
    name: "Mark The Quiet Orchard (2021) - 2160p.en.srt bad?",
  });
  await expect
    .element(
      dialog.getByText(
        "SlipStream didn't download it, so this deletes your file and can't be undone. SlipStream then searches for another English subtitle.",
      ),
    )
    .toBeVisible();
  await userEvent.click(dialog.getByRole("button", { name: "Mark bad" }));
  await expect
    .element(dialog.getByText("This file has no subtitle in that language to mark bad."))
    .toBeVisible();
});
