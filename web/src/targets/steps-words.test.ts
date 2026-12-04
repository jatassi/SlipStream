import { expect, test } from "vitest";

import type { TargetsStepsView } from "../api/gen/model";
import { type Rule, type TargetDraft, newDraft } from "./draft";
import { stepsDraftOf } from "./steps-draft";
import { type LeadFacts, installPrompted, leadFacts, leadWords } from "./steps-words";
import { noStepsView, qualityList } from "../test/targets";

const blank = newDraft(qualityList, []);

const drafted = (steps: Partial<TargetDraft["steps"]>, language: Rule) => ({
  ...blank,
  filters: { ...blank.filters, language },
  steps: { ...stepsDraftOf(null), ...steps },
});

const advising = (advice: Partial<TargetsStepsView["advice"]>): TargetsStepsView => ({
  ...noStepsView,
  advice: { ...noStepsView.advice, ...advice },
});

const rows: readonly {
  name: string;
  view: TargetsStepsView | undefined;
  draft: TargetDraft;
  facts: LeadFacts;
  names: readonly string[];
}[] = [
  { name: "a new Target", view: undefined, draft: blank, facts: { kind: "nothing" }, names: [] },
  {
    name: "nothing to say",
    view: noStepsView,
    draft: blank,
    facts: { kind: "nothing" },
    names: [],
  },
  {
    name: "lossless surround with plays",
    view: advising({ works: 412, surroundOnlyLossless: 212, transcodedPlays: 31, suggest: "ac3" }),
    draft: blank,
    facts: { kind: "advice", surroundOnlyLossless: 212, works: 412, plays: 31, suggest: "ac3" },
    names: ["212", "412", "31", "Dolby Digital"],
  },
  {
    name: "lossless surround, no Media Server",
    view: advising({ works: 9, surroundOnlyLossless: 4, transcodedPlays: null, suggest: "ac3" }),
    draft: blank,
    facts: { kind: "advice", surroundOnlyLossless: 4, works: 9, plays: null, suggest: "ac3" },
    names: ["4", "9", "Dolby Digital"],
  },
  {
    name: "transcoded plays alone",
    view: advising({ works: 9, transcodedPlays: 6, suggest: "stereo" }),
    draft: blank,
    facts: { kind: "advice", surroundOnlyLossless: 0, works: 9, plays: 6, suggest: "stereo" },
    names: ["6", "stereo"],
  },
  {
    name: "choices on, keeping listed languages",
    view: advising({ works: 412, surroundOnlyLossless: 212, suggest: "ac3" }),
    draft: drafted(
      { container: "mp4", dropLanguages: true, addStereo: true },
      { mode: "only", values: ["en", "ja", "original"] },
    ),
    facts: {
      kind: "on",
      container: "mp4",
      languages: { keeps: ["English", "Japanese"] },
      commentary: false,
      adds: ["stereo"],
      dolbyVision: false,
    },
    names: ["MP4", "English", "Japanese", "original", "stereo"],
  },
  {
    name: "choices on, dropping listed languages",
    view: noStepsView,
    draft: drafted(
      { dropLanguages: true, dropCommentary: true, addAc3: true, dolbyVision7To81: true },
      { mode: "not", values: ["fr", "de"] },
    ),
    facts: {
      kind: "on",
      container: null,
      languages: { drops: ["French", "German"] },
      commentary: true,
      adds: ["ac3"],
      dolbyVision: true,
    },
    names: ["French", "German", "commentary", "Dolby Digital", "Profile 8.1"],
  },
  {
    name: "dropping languages with no filter",
    view: noStepsView,
    draft: drafted({ dropLanguages: true, container: "mkv" }, { mode: "any" }),
    facts: {
      kind: "on",
      container: "mkv",
      languages: null,
      commentary: false,
      adds: [],
      dolbyVision: false,
    },
    names: ["MKV"],
  },
];

test.each(rows)("the lead for $name names its facts", ({ view, draft, facts, names }) => {
  expect(leadFacts(view, draft)).toEqual(facts);
  const words = leadWords(facts);
  for (const name of names) {
    expect(words).toContain(name);
  }
});

const missing = [{ nodeId: "n1", name: "Den", os: "linux" }];

test.each([
  { on: true, proved: false, missing, prompts: true },
  { on: false, proved: false, missing, prompts: false },
  { on: true, proved: true, missing, prompts: false },
  { on: true, proved: false, missing: [], prompts: false },
])(
  "the install prompt shows with the switch $on, proved $proved and $missing.length missing: $prompts",
  ({ on, proved, missing: lacking, prompts }) => {
    const view = { ...noStepsView, dolbyVision7Proved: proved, mkvmergeMissing: lacking };
    expect(installPrompted({ ...stepsDraftOf(null), dolbyVision7To81: on }, view)).toBe(prompts);
  },
);
