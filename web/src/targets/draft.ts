import type {
  TargetsFilterMode,
  TargetsNewTarget,
  TargetsQuality,
  TargetsQualityList,
  TargetsTarget,
  TargetsTargetPropers,
} from "../api/gen/model";
import {
  type Layout,
  type Order,
  type QualityKey,
  type PresetTiers,
  accept,
  cam,
  drop,
  layoutOf,
  orderOf,
  presetOrder,
  rankedOf,
} from "./order";
import {
  type FormatName,
  type ScoresDraft,
  scoresDraftOf,
  scoresProblem,
  scoresBody,
  totalsOf,
} from "./scores";
import {
  type ConversionDraft,
  conversionBody,
  conversionDraftOf,
  kbpsProblem,
} from "./conversion-draft";
import { type StepsDraft, stepsBody, stepsDraftOf, stepsProblem } from "./steps-draft";
import type { Rules } from "./upgrade-sentence";

import { type Attribute, attributes } from "./vocab";

export type Rule =
  | { readonly mode: "any" }
  | { readonly mode: TargetsFilterMode; readonly values: readonly string[] };

/** A size as typed, in MiB per minute; an empty maximum is no limit. */
export type SizeDraft = { readonly min: string; readonly max: string };

/**
 * A Target being edited. The order ranks the accepted qualities but CAM,
 * and `cinema` says whether CAM is accepted; sizes are kept for every
 * quality and only the accepted ones are sent.
 */
export type TargetDraft = {
  readonly name: string;
  readonly order: Order;
  readonly cinema: boolean;
  readonly filters: Readonly<Record<Attribute, Rule>>;
  readonly sizes: Readonly<Partial<Record<QualityKey, SizeDraft>>>;
  readonly scores: ScoresDraft;
  readonly propers: TargetsTargetPropers;
  readonly hold: HoldDraft;
  /** Its Conversion settings, null while it has none. */
  readonly conversion: ConversionDraft | null;
  /** The bitrate the Conversion settings start at, undefined until the Target is saved. */
  readonly defaultKbps: number | undefined;
  /** Its After download choices, every one off until chosen. */
  readonly steps: StepsDraft;
  /** The saved Target's id, undefined until it's saved. */
  readonly id: string | undefined;
};

export type HoldUnit = "minutes" | "hours" | "days";

/** A Hold as typed: an amount of a unit, 0 for none. */
export type HoldDraft = { readonly amount: string; readonly unit: HoldUnit };

const unitSeconds: Readonly<Record<HoldUnit, number>> = {
  minutes: 60,
  hours: 3600,
  days: 86_400,
};

const longestHold = 7 * unitSeconds.days;

export function holdDraftOf(seconds: number): HoldDraft {
  const whole = (unit: HoldUnit) => seconds > 0 && seconds % unitSeconds[unit] === 0;
  const unit: HoldUnit = whole("days") ? "days" : whole("hours") ? "hours" : "minutes";
  return { amount: String(seconds / unitSeconds[unit]), unit };
}

const holdSecondsOf = ({ amount, unit }: HoldDraft): number => Number(amount) * unitSeconds[unit];

export function holdProblem(hold: HoldDraft): string | undefined {
  const seconds = holdSecondsOf(hold);
  if (hold.amount.trim() === "" || !(seconds >= 0 && seconds <= longestHold)) {
    return "Between 0 and 7 days.";
  }
  return Number.isInteger(seconds / unitSeconds.minutes) ? undefined : "In whole minutes.";
}

const anyRules = (): Record<Attribute, Rule> => ({
  hdr: { mode: "any" },
  video_codec: { mode: "any" },
  audio_codec: { mode: "any" },
  channels: { mode: "any" },
  language: { mode: "any" },
});

const floors = (qualities: readonly TargetsQuality[]): Partial<Record<QualityKey, SizeDraft>> =>
  Object.fromEntries(
    qualities.map((quality) => [quality.key, { min: String(quality.floor), max: "" }]),
  );

export function sizeOf(draft: TargetDraft, key: QualityKey): SizeDraft {
  const size = draft.sizes[key];
  if (size === undefined) {
    throw new Error(`no size for ${key}`);
  }
  return size;
}

/** A new Target: every quality but CAM accepted under the default preset, at their floors, scoring nothing. */
export function newDraft(
  { qualities, presets }: TargetsQualityList,
  formats: readonly FormatName[],
): TargetDraft {
  return {
    name: "",
    order: presetOrder(
      presets[0]?.tiers ?? [],
      qualities.map((quality) => quality.key),
    ),
    cinema: false,
    filters: anyRules(),
    sizes: floors(qualities),
    scores: scoresDraftOf({ formats: [], minimum: 0, upgradeUntil: 0, increment: 1 }, formats),
    propers: "prefer_and_upgrade",
    hold: holdDraftOf(0),
    conversion: null,
    defaultKbps: undefined,
    steps: stepsDraftOf(null),
    id: undefined,
  };
}

export function draftOf(
  target: TargetsTarget,
  { qualities }: TargetsQualityList,
  formats: readonly FormatName[],
): TargetDraft {
  const keys = qualities.map((quality) => quality.key);
  const known = (key: string) => keys.find((candidate) => candidate === key);
  const tiers = target.tiers.map((tier) => (tier ?? []).flatMap((key) => known(key) ?? []));
  const cutoff = tiers.findIndex((tier) => tier.some((key) => key === target.cutoff));
  const filters = anyRules();
  for (const filter of target.filters) {
    filters[filter.attribute] = { mode: filter.mode, values: filter.values };
  }
  const sizes = floors(qualities);
  for (const size of target.sizes) {
    sizes[size.quality] = { min: String(size.min), max: size.max === null ? "" : String(size.max) };
  }
  return {
    name: target.name,
    order: orderOf({ tiers, cutoff }),
    cinema: tiers.some((tier) => tier.includes(cam)),
    filters,
    sizes,
    scores: scoresDraftOf(target.scores, formats),
    propers: target.propers,
    hold: holdDraftOf(target.holdSeconds),
    conversion: target.conversion === null ? null : conversionDraftOf(target.conversion),
    defaultKbps: target.defaultKbps,
    steps: stepsDraftOf(target.steps),
    id: target.id,
  };
}

export const accepting = (
  draft: TargetDraft,
  key: QualityKey,
  on: boolean,
  preset: PresetTiers,
): TargetDraft => ({
  ...draft,
  order: on ? accept(draft.order, key, preset) : drop(draft.order, key),
});

/** The qualities the draft doesn't accept, CAM left out, best first. */
export const unacceptedOf = (draft: TargetDraft, keys: readonly QualityKey[]): QualityKey[] => {
  const ranked = new Set(rankedOf(draft.order));
  return keys.filter((key) => key !== cam && !ranked.has(key)).toReversed();
};

export const layoutOfDraft = (draft: TargetDraft): Layout => layoutOf(draft.order, draft.cinema);

export const rulesOfDraft = (draft: TargetDraft): Rules => ({
  ...layoutOfDraft(draft),
  scores: totalsOf(draft.scores),
  propers: draft.propers,
});

export const acceptedInOrder = (draft: TargetDraft): QualityKey[] =>
  layoutOfDraft(draft).tiers.flat();

const number = /^\d+(\.\d+)?$/u;

type SizeProblem = { readonly min?: string; readonly max?: string };

export function sizeProblem({ min, max }: SizeDraft): SizeProblem | undefined {
  const minOk = number.test(min.trim());
  const maxOk = max.trim() === "" || number.test(max.trim());
  if (!minOk || !maxOk) {
    return {
      ...(!minOk && { min: "Enter a number of MiB per minute." }),
      ...(!maxOk && { max: "Enter a number, or leave it empty for no limit." }),
    };
  }
  if (max.trim() !== "" && Number(max) < Number(min)) {
    return { max: "The maximum is below the minimum." };
  }
  return undefined;
}

export const ruleProblem = (rule: Rule): string | undefined =>
  rule.mode !== "any" && rule.values.length === 0 ? "Pick at least one, or choose Any." : undefined;

export function problemsOf(draft: TargetDraft): string[] {
  const problems: string[] = [];
  if (draft.name.trim() === "") {
    problems.push("Name the Target.");
  }
  if (layoutOfDraft(draft).tiers.length === 0) {
    problems.push("Accept at least one quality.");
  }
  if (attributes.some(({ key }) => ruleProblem(draft.filters[key]) !== undefined)) {
    problems.push("Pick a value for every filter that isn't Any.");
  }
  if (acceptedInOrder(draft).some((key) => sizeProblem(sizeOf(draft, key)) !== undefined)) {
    problems.push("Fix the sizes marked below.");
  }
  if (scoresProblem(draft.scores)) {
    problems.push("Fix the scores marked below.");
  }
  if (holdProblem(draft.hold) !== undefined) {
    problems.push("Fix the Hold marked below.");
  }
  if (draft.conversion !== null && kbpsProblem(draft.conversion.kbps) !== undefined) {
    problems.push("Fix the Conversion settings marked below.");
  }
  if (stepsProblem(draft.steps)) {
    problems.push("Fix the After download choices marked below.");
  }
  return problems;
}

/** The create body, once problemsOf finds nothing. */
export function bodyOf(draft: TargetDraft): TargetsNewTarget {
  const { tiers, cutoff } = layoutOfDraft(draft);
  const top = tiers[cutoff]?.[0];
  if (top === undefined) {
    throw new Error("a Target with no accepted quality has no body");
  }
  return {
    name: draft.name.trim(),
    tiers: tiers.map((tier) => [...tier]),
    cutoff: top,
    filters: attributes.flatMap(({ key }) => {
      const rule = draft.filters[key];
      return rule.mode === "any"
        ? []
        : [{ attribute: key, mode: rule.mode, values: [...rule.values] }];
    }),
    sizes: tiers.flat().map((quality) => {
      const { min, max } = sizeOf(draft, quality);
      return { quality, min: Number(min), max: max.trim() === "" ? null : Number(max) };
    }),
    scores: scoresBody(draft.scores),
    propers: draft.propers,
    holdSeconds: holdSecondsOf(draft.hold),
    ...(draft.conversion !== null && {
      conversion: conversionBody(draft.conversion),
    }),
    ...stepsBody(draft.steps),
  };
}
