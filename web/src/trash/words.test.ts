import { describe, expect, test } from "vitest";

import type { TrashOffered, TrashStatus } from "../api/gen/model";
import {
  type FieldContext,
  conflictSetWords,
  fieldWords,
  leadOf,
  nameProblems,
  offeredSentence,
  resetWords,
  targetName,
  valueWords,
} from "./words";

const offered = (name: string, tiers: string[][], cutoff: string): TrashOffered => ({
  trashId: name,
  name,
  targetName: name,
  recommended: false,
  scoreSet: "default",
  tiers,
  cutoff,
  upgradeUntil: 0,
  formats: 0,
  leftOut: [],
  unrefused: [],
  groups: [],
  tracked: null,
});

const resolutions: Record<string, string> = {
  "bluray-1080p": "1080p",
  "webdl-1080p": "1080p",
  "webdl-720p": "720p",
  "bluray-2160p": "2160p",
};
const resolutionOf = (key: string) => resolutions[key] ?? null;

const hdBluray = offered(
  "HD Bluray + WEB",
  [["bluray-1080p", "webdl-1080p"], ["webdl-720p"]],
  "bluray-1080p",
);
const web1080p = offered("WEB-1080p", [["webdl-1080p"], ["webdl-720p"]], "webdl-1080p");

describe("a Target from TRaSH Guides is named", () => {
  test("after its cutoff tier's highest resolution while that name is free", () => {
    expect(targetName(hdBluray, [], resolutionOf)).toBe("1080p");
  });

  test("after its quality profile once another Target has the resolution", () => {
    expect(targetName(web1080p, ["1080P"], resolutionOf)).toBe("WEB-1080p");
  });

  test("with the first free number when the quality profile's name is taken too", () => {
    expect(targetName(web1080p, ["1080p", "WEB-1080p", "web-1080p 2"], resolutionOf)).toBe(
      "WEB-1080p 3",
    );
  });
});

test("an offered quality profile's sentence names the score it upgrades until", () => {
  expect(
    offeredSentence(
      { ...web1080p, upgradeUntil: 10000 },
      ["webdl-1080p", "webdl-720p"],
      (key) => key,
    ),
  ).toBe(
    "This Target grabs webdl-720p or better. It upgrades until webdl-1080p and a score of 10000, then stops.",
  );
});

test("first-run names clash with each other and with Targets that stay", () => {
  expect(nameProblems(["1080p", "1080P", "Ultra", " "], ["ultra"])).toEqual([
    "Another row uses this name. Pick another name.",
    "Another row uses this name. Pick another name.",
    "A Target named Ultra stays. Pick another name.",
    "Enter a name.",
  ]);
});

const status = (over: Partial<TrashStatus>): TrashStatus => ({
  commit: "1b0f1de5",
  date: "2026-11-27T10:00:00Z",
  checkedAt: null,
  tracked: { formats: 40, targets: 2, fileNames: 0 },
  reviews: 0,
  changedHere: 0,
  missing: [],
  failure: null,
  behind: false,
  apps: [],
  newChoices: 0,
  settings: [],
  ...over,
});

const typeName = (id: string) => ({ films: "Movies", shows: "TV" })[id] ?? id;
const when = (_at: string, form: "asOf" | "since") =>
  form === "asOf" ? "as of Nov 27" : "since Nov 25 at 2:05 PM";

test.each([
  [{}, "Your Custom Formats and Targets follow TRaSH Guides as of Nov 27.", undefined],
  [
    { changedHere: 4 },
    "Your Custom Formats and Targets follow TRaSH Guides as of Nov 27, apart from 4 changes you made.",
    undefined,
  ],
  [{ reviews: 3, missing: ["shows"] }, "3 changes from TRaSH Guides need your review.", "review"],
  [{ reviews: 1 }, "1 change from TRaSH Guides needs your review.", "review"],
  [{ missing: ["shows"] }, "TV has no Target from TRaSH Guides.", "add"],
  [
    { checkedAt: "2026-11-25T14:05:00Z", failure: "GitHub isn't responding.", missing: ["shows"] },
    "SlipStream hasn't been able to check TRaSH Guides since Nov 25 at 2:05 PM. GitHub isn't responding.",
    "check",
  ],
  [
    { failure: "The files from GitHub didn't match their checksums." },
    "SlipStream hasn't been able to check TRaSH Guides yet. The files from GitHub didn't match their checksums.",
    "check",
  ],
  [
    { behind: true },
    "SlipStream needs to reach GitHub once to read TRaSH Guides as of Nov 27.",
    "check",
  ],
  [
    { tracked: { formats: 0, targets: 0, fileNames: 0 }, date: null },
    "Nothing here comes from TRaSH Guides yet.",
    "add",
  ],
] satisfies [Partial<TrashStatus>, string, string | undefined][])(
  "the section leads with one sentence and its action",
  (over, sentence, action) => {
    expect(leadOf(status(over), typeName, when)).toMatchObject({ sentence, action });
  },
);

const context: FieldContext = {
  quality: (key) => ({ "webdl-1080p": "WEBDL-1080p", "bluray-1080p": "Bluray-1080p" })[key] ?? key,
  format: (trashId) => ({ abc: "HDR" })[trashId] ?? trashId,
};

test.each([
  ["condition:HDR10", "Condition HDR10"],
  ["condition:HDR10#2", "Condition HDR10 (2)"],
  ["score:abc", "Score for HDR"],
  ["size:webdl-1080p.min", "WEBDL-1080p minimum size"],
  ["size:webdl-1080p.max", "WEBDL-1080p maximum size"],
  ["upgradeUntil", "Upgrade until"],
])("the field %s reads %s, never its key", (field, words) => {
  expect(fieldWords(field, context)).toBe(words);
});

test.each([
  ["score:abc", undefined, "0"],
  ["score:abc", 500, "500"],
  ["size:webdl-1080p.max", undefined, "No maximum"],
  ["size:webdl-1080p.min", 12.5, "12.5 MiB per minute"],
  ["cutoff", "bluray-1080p", "Bluray-1080p"],
  [
    "qualities",
    [["bluray-1080p", "webdl-1080p"], ["webdl-1080p"]],
    "Bluray-1080p, WEBDL-1080p · WEBDL-1080p",
  ],
  [
    "condition:HDR10",
    { negate: true, required: true, fields: { value: "\\bHDR10\\b" } },
    "Not · \\bHDR10\\b · Required",
  ],
  ["condition:HDR10", undefined, "No such condition"],
])("the value of %s reads in words", (field, value, words) => {
  expect(valueWords(field, value, context)).toBe(words);
});

test("Reset counts the changes it replaces", () => {
  expect(resetWords("HDR", 3)).toBe(
    "This replaces your 3 changes to HDR with TRaSH Guides' values.",
  );
  expect(resetWords("HDR", 1)).toBe("This replaces your change to HDR with TRaSH Guides' values.");
});

test("a conflict set names the formats to choose between", () => {
  expect(conflictSetWords(["SDR", "SDR (no WEBDL)"])).toBe(
    "TRaSH Guides says to score only one of SDR and SDR (no WEBDL). A release can match both and get both scores. Remove one of the scores.",
  );
});
