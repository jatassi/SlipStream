import { expect, test } from "vitest";

import type {
  SubtitlesMemberSubtitleItem,
  SubtitlesMemberSubtitleLanguage,
} from "../../api/gen/model";
import { type Refusal, type ReportForm, reportForm } from "./report-form";

const english = { language: "en", forced: false, reported: false };
const forced = { language: "en", forced: true, reported: false };
const french = { language: "fr", forced: false, reported: false };
const reported = (language: SubtitlesMemberSubtitleLanguage) => ({ ...language, reported: true });

const item = (...languages: SubtitlesMemberSubtitleLanguage[]): SubtitlesMemberSubtitleItem => ({
  key: "s01e03",
  languages,
});

const limit: Refusal = { limit: 5, resets: "2026-12-06T00:00:00Z" };

test.each<[string, SubtitlesMemberSubtitleItem, Refusal | null, ReportForm]>([
  ["one language", item(english), null, { kind: "one", language: english }],
  [
    "one language left after another was reported",
    item(reported(english), french),
    null,
    { kind: "one", language: french },
  ],
  [
    "forced as its own language",
    item(english, forced),
    null,
    { kind: "several", languages: [english, forced] },
  ],
  [
    "several left, the reported one not offered",
    item(english, reported(forced), french),
    null,
    { kind: "several", languages: [english, french] },
  ],
  ["the limit answer", item(english, french), limit, { kind: "limit", ...limit }],
])("%s", (_, given, refused, want) => {
  expect(reportForm(given, refused)).toEqual(want);
});
