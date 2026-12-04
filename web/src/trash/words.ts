import { z } from "zod";

import type { TargetsQualityKey, TrashMark, TrashOffered, TrashStatus } from "../api/gen/model";
import { upgradeSentence } from "../targets/upgrade-sentence";
import { listed } from "../targets/words";

/** The TRaSH Guides app a Content Type reads, as its Def in internal/contenttypes declares it. */
export type TrashApp = "radarr" | "sonarr";

export const trashApps: Readonly<Record<string, TrashApp>> = { movie: "radarr", series: "sonarr" };

type Name = (key: string) => string;

const plural = (count: number, one: string, many: string) =>
  `${String(count)} ${count === 1 ? one : many}`;

/**
 * A quality profile's Target in the targets step's words, such as "This
 * Target grabs WEBDL-720p or better. It upgrades until Bluray-1080p, then
 * stops." Its score settings come with the Target, so the sentence reads
 * its tiers alone.
 */
export function offeredSentence(
  offered: TrashOffered,
  table: readonly TargetsQualityKey[],
  name: Name,
) {
  const known = (key: string): key is TargetsQualityKey => table.some((one) => one === key);
  const tiers = offered.tiers.map((tier) => (tier ?? []).filter((key) => known(key)));
  const cutoff = tiers.findIndex((tier) => tier.some((key) => key === offered.cutoff));
  return upgradeSentence(
    {
      tiers,
      cutoff: Math.max(cutoff, 0),
      scores: { minimum: 0, upgradeUntil: 0, increment: 1 },
      propers: "dont_prefer",
    },
    table,
    name,
  ).sentence;
}

/** "Left out: Unknown. SlipStream doesn't have this quality." */
export const leftOutWords = (leftOut: readonly string[]): string =>
  `Left out: ${listed(leftOut)}. SlipStream doesn't have ${leftOut.length === 1 ? "this quality" : "these qualities"}.`;

/** "BR-DISK releases count as Bluray-1080p here. The BR-DISK Custom Format refuses them." */
export const unrefusedWords = (
  { name, quality }: { name: string; quality: string },
  qualityName: Name,
) =>
  `${name} releases count as ${qualityName(quality)} here. The ${name} Custom Format refuses them.`;

const fold = (name: string) => name.trim().toLocaleLowerCase();

/** The resolution a Target from TRaSH Guides is named after: the highest in its cutoff tier. */
export function cutoffResolution(
  offered: TrashOffered,
  resolutionOf: (key: string) => string | null,
) {
  const tier = offered.tiers.find((one) => one?.includes(offered.cutoff) === true) ?? [];
  const best = Math.max(0, ...tier.map((key) => Number((resolutionOf(key) ?? "0p").slice(0, -1))));
  return best === 0 ? undefined : `${String(best)}p`;
}

/**
 * A new Target's name as internal/trash names it: its cutoff resolution
 * while no other Target has it, else the quality profile's name, else the
 * first free "<name> 2", "<name> 3".
 */
export function targetName(
  offered: TrashOffered,
  taken: readonly string[],
  resolutionOf: (key: string) => string | null,
): string {
  const used = new Set(taken.map((name) => fold(name)));
  const resolution = cutoffResolution(offered, resolutionOf);
  if (resolution !== undefined && !used.has(fold(resolution))) {
    return resolution;
  }
  let name = offered.name;
  for (let n = 2; used.has(fold(name)); n += 1) {
    name = `${offered.name} ${String(n)}`;
  }
  return name;
}

/**
 * Why a row's name can't be saved: another row has it, or a Target that
 * stays does. A row with no name adds no Target.
 */
export function nameProblems(
  names: readonly (string | undefined)[],
  kept: readonly string[],
): (string | undefined)[] {
  const keptFolded = new Set(kept.map((name) => fold(name)));
  const problemOf = (name: string, at: number): string | undefined => {
    if (name.trim() === "") {
      return "Enter a name.";
    }
    if (keptFolded.has(fold(name))) {
      return `A Target named ${name.trim()} stays. Pick another name.`;
    }
    return names.some((other, i) => i !== at && other !== undefined && fold(other) === fold(name))
      ? "Another row uses this name. Pick another name."
      : undefined;
  };
  return names.map((name, at) => (name === undefined ? name : problemOf(name, at)));
}

/** The section's lead: one sentence and the one action it offers. */
export type Lead = {
  readonly sentence: string;
  readonly action: "review" | "add" | undefined;
  /** The Content Type the add action starts on. */
  readonly type?: string;
};

export function leadOf(
  status: TrashStatus,
  typeName: (id: string) => string,
  asOf: (at: string) => string,
): Lead {
  const { tracked, reviews, missing, changedHere, date } = status;
  if (reviews > 0) {
    return {
      sentence: `${plural(reviews, "change", "changes")} from TRaSH Guides ${reviews === 1 ? "needs" : "need"} your review.`,
      action: "review",
    };
  }
  if (tracked.formats + tracked.targets + tracked.fileNames === 0 || date === null) {
    return { sentence: "Nothing here comes from TRaSH Guides yet.", action: "add" };
  }
  const [first] = missing;
  if (first !== undefined) {
    return {
      sentence: `${listed(missing.map((id) => typeName(id)))} ${missing.length === 1 ? "has" : "have"} no Target from TRaSH Guides.`,
      action: "add",
      type: first,
    };
  }
  const follows = `Your Custom Formats and Targets follow TRaSH Guides ${asOf(date)}`;
  return {
    sentence:
      changedHere === 0
        ? `${follows}.`
        : `${follows}, apart from ${plural(changedHere, "change", "changes")} you made.`,
    action: undefined,
  };
}

/** What a format's, Target's or template's field is, in words, such as "Score for HDR". */
export type FieldContext = {
  readonly quality: Name;
  /** A Custom Format's name by its trash_id, in the thing's app. */
  readonly format: (trashId: string) => string;
};

const fixedFields: Readonly<Record<string, string>> = {
  name: "Name",
  includeWhenRenaming: "In file names",
  qualities: "Qualities",
  cutoff: "Cutoff",
  minimum: "Minimum score",
  upgradeUntil: "Upgrade until",
  increment: "Minimum score increment",
  language: "Audio language",
  template: "Template",
};

export function fieldWords(field: string, context: FieldContext): string {
  const fixed = fixedFields[field];
  if (fixed !== undefined) {
    return fixed;
  }
  const [kind = "", rest = ""] = field.split(/:(.*)/su);
  switch (kind) {
    case "condition": {
      const [condition = "", second] = rest.split("#");
      return `Condition ${condition}${second === undefined ? "" : ` (${second})`}`;
    }
    case "score":
      return `Score for ${context.format(rest)}`;
    case "format":
      return `Custom Format ${context.format(rest)}`;
    case "size": {
      const [quality = "", bound] = rest.split(".");
      return `${context.quality(quality)} ${bound === "max" ? "maximum" : "minimum"} size`;
    }
    default:
      return field;
  }
}

const condition = z.object({
  negate: z.boolean(),
  required: z.boolean(),
  fields: z.object({ value: z.unknown() }).loose(),
});

const conditionWords = ({ negate, required, fields }: z.infer<typeof condition>): string =>
  [
    negate ? "Not" : undefined,
    typeof fields.value === "string" ? fields.value : JSON.stringify(fields),
    required ? "Required" : undefined,
  ]
    .filter((part) => part !== undefined)
    .join(" · ");

const absent = (field: string): string => {
  if (field.startsWith("score:")) {
    return "0";
  }
  if (field.startsWith("size:")) {
    return field.endsWith(".max") ? "No maximum" : "None";
  }
  if (field.startsWith("condition:")) {
    return "No such condition";
  }
  if (field.startsWith("format:")) {
    return "Not here";
  }
  return field === "language" ? "Any language" : "None";
};

const tiers = z.array(z.array(z.string()));
const language = z.object({ mode: z.string(), values: z.array(z.string()).nullable() });

/** A field's value in words, or the words for a field with no value. */
export function valueWords(field: string, value: unknown, context: FieldContext): string {
  if (value === undefined || value === null) {
    return absent(field);
  }
  if (field === "qualities") {
    return tiers
      .parse(value)
      .map((tier) => tier.map((key) => context.quality(key)).join(", "))
      .join(" · ");
  }
  if (field === "cutoff") {
    return context.quality(z.string().parse(value));
  }
  if (field === "includeWhenRenaming") {
    return value === true ? "Included" : "Left out";
  }
  if (field === "language") {
    const { mode, values } = language.parse(value);
    return `${mode === "not" ? "Not" : "Only"} ${listed(values ?? [], mode === "not" ? "or" : "and")}`;
  }
  switch (field.split(":")[0] ?? "") {
    case "size":
      return `${String(z.number().parse(value))} MiB per minute`;
    case "format":
      return "Here";
    case "condition":
      return conditionWords(condition.parse(value));
    default:
      return typeof value === "string" ? value : JSON.stringify(value);
  }
}

/** "This replaces your 3 changes to HDR with TRaSH Guides' values." */
export const resetWords = (name: string, changed: number): string =>
  `This replaces your ${changed === 1 ? "change" : `${String(changed)} changes`} to ${name} with TRaSH Guides' values.`;

/** A removed thing's sentence in the review sheet. */
export const removedWords = (mark: Pick<TrashMark, "kind">): string =>
  mark.kind === "target"
    ? "TRaSH Guides no longer has this quality profile. Its Target still downloads until you delete it."
    : mark.kind === "naming"
      ? "TRaSH Guides no longer has this template. Your files keep their names until you delete it."
      : "TRaSH Guides no longer has this Custom Format. It still scores releases until you delete it.";

/** "TRaSH Guides says to score only one of SDR and SDR (no WEBDL). ..." */
export const conflictSetWords = (names: readonly string[]): string =>
  `TRaSH Guides says to score only one of ${listed(names)}. A release can match ${names.length === 2 ? "both" : "several"} and get ${names.length === 2 ? "both scores" : "every score"}. Remove ${names.length === 2 ? "one of the scores" : "all but one of the scores"}.`;

/** "Changed here: Score for HDR and Minimum score". */
export const changedWords = (fields: readonly string[], context: FieldContext): string =>
  `Changed here: ${listed(fields.map((field) => fieldWords(field, context)))}`;

/** The app beside a Custom Format whose name a format of the other app also has. */
export function sharedNames(formats: readonly { name: string; dialect: string }[]): Set<string> {
  const apps = new Map<string, Set<string>>();
  for (const { name, dialect } of formats) {
    apps.set(fold(name), (apps.get(fold(name)) ?? new Set()).add(dialect));
  }
  return new Set([...apps].filter(([, of]) => of.size > 1).map(([name]) => name));
}

export const isShared = (shared: ReadonlySet<string>, name: string): boolean =>
  shared.has(fold(name));

export const formatsCount = (count: number) => plural(count, "Custom Format", "Custom Formats");
