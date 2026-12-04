import type {
  RequestsLevelStageStage,
  RequestsMemberRequest,
  RequestsReady,
  WorksContentType,
} from "../api/gen/model";
import { bytes, countWords } from "../format";

type Nouns = Pick<WorksContentType, "item" | "levels" | "items" | "work">;

const list = new Intl.ListFormat("en", { type: "conjunction" });

const lower = (noun: { one: string; many: string }) => ({
  one: noun.one.toLowerCase(),
  many: noun.many.toLowerCase(),
});

const seconds = { one: "second", many: "seconds" } as const;

/** S40 (Requests and approval)'s sentence at the search limit, with the seconds left while any are. */
export const searchLimitWords = (left: number): string =>
  `That's more searches than a minute allows.${left > 0 ? ` Try again in ${countWords(left, seconds)}.` : ""}`;

const capital = (words: string) => `${words.charAt(0).toUpperCase()}${words.slice(1)}`;

/** The number in a level's label that names it, as 3 in "Season 3", or undefined for "Specials". */
function numberOf(label: string, { levels: [top] }: Nouns): number | undefined {
  if (top === undefined || !label.startsWith(`${top.one} `)) {
    return undefined;
  }
  const number = Number(label.slice(top.one.length + 1));
  return Number.isInteger(number) ? number : undefined;
}

/** Numbers as runs: "1 to 3 and 5". A run of three or more reads as a range. */
function runsWords(numbers: readonly number[]): string {
  const sorted = [...new Set(numbers)].toSorted((a, b) => a - b);
  const runs: number[][] = [];
  for (const number of sorted) {
    const run = runs.at(-1);
    if (run?.at(-1) === number - 1) {
      run.push(number);
    } else {
      runs.push([number]);
    }
  }
  return list.format(
    runs.flatMap((run) => (run.length >= 3 ? [`${run[0]} to ${run.at(-1)}`] : run.map(String))),
  );
}

/** Levels by their labels: "Seasons 1 to 3", "Season 4", "Specials". */
function levelsParts(labels: readonly string[], nouns: Nouns): string[] {
  const [top] = nouns.levels;
  const numbers = labels.flatMap((label) => numberOf(label, nouns) ?? []);
  const named = labels.filter((label) => numberOf(label, nouns) === undefined);
  const numbered =
    top === undefined || numbers.length === 0
      ? []
      : [`${numbers.length === 1 ? top.one : top.many} ${runsWords(numbers)}`];
  return [...numbered, ...named];
}

/** A level's label inside a sentence: "season 3", or "Specials" as it is. */
/** A level's label inside a sentence: "season 3", and "Specials" as it is. */
export const inSentence = (label: string, nouns: Nouns) =>
  numberOf(label, nouns) === undefined
    ? label
    : `${label.charAt(0).toLowerCase()}${label.slice(1)}`;

/** What is ready to watch of a Work that is partly there: "Seasons 1 to 3 ready to watch", "8 episodes ready to watch". */
export function readyWords(ready: RequestsReady, type: Nouns): string {
  const parts = [
    ...levelsParts(
      ready.levels.map(({ label }) => label),
      type,
    ),
    ...(ready.items === 0 ? [] : [countWords(ready.items, lower(type.item))]),
  ];
  return `${list.format(parts)} ready to watch`;
}

/** What a Member's Request picked: "Seasons 1 to 3 and new episodes", "3 episodes of season 4", or the Work's noun for the whole Work. */
export function memberPicksWords(
  r: Pick<RequestsMemberRequest, "picks" | "future">,
  type: Nouns,
): string {
  const item = lower(type.item);
  const groups = new Map<string | undefined, number>();
  for (const each of r.picks.items) {
    groups.set(each.in?.label, (groups.get(each.in?.label) ?? 0) + 1);
  }
  const parts = [
    ...levelsParts(
      r.picks.levels.map(({ label }) => label),
      type,
    ),
    ...[...groups].map(([level, count]) =>
      level === undefined
        ? countWords(count, item)
        : `${countWords(count, item)} of ${inSentence(level, type)}`,
    ),
    ...(r.future ? [`new ${item.many}`] : []),
  ];
  return parts.length === 0 ? type.work.one : capital(list.format(parts));
}

const levelStageWords: { readonly [S in RequestsLevelStageStage]: string } = {
  pending: "pending",
  approved: "searching",
  searching: "searching",
  downloading: "downloading",
  processing: "processing",
  available: "ready to watch",
  denied: "denied",
};

/** Each level's stage, levels at one stage together: "Seasons 1 and 2 ready to watch, season 3 downloading". */
function levelStagesWords(groups: ReadonlyMap<string, readonly string[]>, type: Nouns): string {
  const parts = [...groups].map(
    ([word, labels]) => `${list.format(levelsParts(labels, type))} ${word}`,
  );
  return parts
    .map((part, index) => (index === 0 ? part : `${part.charAt(0).toLowerCase()}${part.slice(1)}`))
    .join(", ");
}

/**
 * A Request row's facts: what it picked, then each level's stage while its
 * levels stand at different stages. At one stage the row's stage walk
 * already says it.
 */
export function requestFactsWords(
  r: Pick<RequestsMemberRequest, "picks" | "future" | "levels">,
  type: Nouns,
): string {
  const groups = new Map<string, string[]>();
  for (const { label, stage } of r.levels) {
    const word = levelStageWords[stage];
    groups.set(word, [...(groups.get(word) ?? []), label]);
  }
  const picks = memberPicksWords(r, type);
  return groups.size > 1 ? `${picks} · ${levelStagesWords(groups, type)}` : picks;
}

/** What the request sheet has picked: the labels of whole levels, a count of Items on their own, and future Items. */
export type Picked = {
  readonly levels: readonly string[];
  readonly items: number;
  readonly future: boolean;
};

/**
 * The request sheet's submit: "Request season 3", "Request 2 seasons and 3
 * episodes", "Request season 3 and new episodes", each "for when it's out"
 * when nothing picked is out yet. New episodes ride on a pick, since a
 * Request names Items, so with nothing picked it reads "Request".
 */
export function submitWords(picked: Picked, type: Nouns, notOut: boolean): string {
  const [top] = type.levels;
  const item = lower(type.item);
  const out = notOut ? " for when it's out" : "";
  if (type.items === "one") {
    return `Request${out}`;
  }
  const [only] = picked.levels;
  const parts = [
    ...(picked.levels.length === 1 && only !== undefined ? [inSentence(only, type)] : []),
    ...(picked.levels.length > 1 && top !== undefined
      ? [countWords(picked.levels.length, lower(top))]
      : []),
    ...(picked.items === 0 ? [] : [countWords(picked.items, item)]),
  ];
  if (parts.length === 0) {
    return `Request${out}`;
  }
  return `Request ${list.format(picked.future ? [...parts, `new ${item.many}`] : parts)}${out}`;
}

/** What to do before anything can be requested: "Pick a season or episode". */
export function pickWords(type: Nouns): string {
  const [top] = type.levels;
  const item = lower(type.item);
  return top === undefined ? `Pick the ${item.many}` : `Pick a ${lower(top).one} or ${item.one}`;
}

/** A running download's line with the size downloaded so far, as the server last recorded it. */
export const downloadedWords = (
  line: string,
  { stage, delayed, progress }: RequestsMemberRequest,
): string =>
  stage === "downloading" && !delayed && progress !== null
    ? `${line} · ${bytes(progress.done)} of ${bytes(progress.total)}`
    : line;
