import type {
  RequestsAdminRequest,
  RequestsAdminRequestBlocked,
  RequestsAdminRequestDelayedWhyItem,
  RequestsOutcome,
  RequestsOutcomeOutcome,
  RequestsPicks,
  WorksContentType,
} from "../api/gen/model";
import { countWords, durationWords } from "../format";

const request = { one: "Request", many: "Requests" } as const;

const list = new Intl.ListFormat("en", { type: "conjunction" });

type Nouns = Pick<WorksContentType, "item" | "levels">;

/** The number in a level's label that names it, as "1" in "Season 1", or undefined for "Specials". */
function numberOf(label: string, { levels }: Nouns): string | undefined {
  const noun = levels.find(({ one }) => label.startsWith(`${one} `));
  return noun === undefined ? undefined : label.slice(noun.one.length + 1);
}

const inWords = (label: string, nouns: Nouns) =>
  numberOf(label, nouns) === undefined ? label : label.charAt(0).toLowerCase() + label.slice(1);

/**
 * What a Request picked, in its Content Type's nouns: "Seasons 1 and 2",
 * "3 episodes of season 4". A Request for the whole Work picks nothing and
 * has no words.
 */
export function picksWords(picks: RequestsPicks, nouns: Nouns): string | undefined {
  const [top] = nouns.levels;
  const numbered = picks.levels.flatMap(({ label }) => numberOf(label, nouns) ?? []);
  const named = picks.levels.filter(({ label }) => numberOf(label, nouns) === undefined);
  const levelPart =
    top === undefined || numbered.length === 0
      ? []
      : [`${numbered.length === 1 ? top.one : top.many} ${list.format(numbered)}`];
  const groups = new Map<string | undefined, number>();
  for (const each of picks.items) {
    groups.set(each.in?.label, (groups.get(each.in?.label) ?? 0) + 1);
  }
  const item = { one: nouns.item.one.toLowerCase(), many: nouns.item.many.toLowerCase() };
  const itemParts = [...groups].map(([level, count]) =>
    level === undefined
      ? countWords(count, item)
      : `${countWords(count, item)} of ${inWords(level, nouns)}`,
  );
  const parts = [...levelPart, ...named.map(({ label }) => label), ...itemParts];
  return parts.length === 0 ? undefined : parts.join(", ");
}

const delayed: { readonly [W in RequestsAdminRequestDelayedWhyItem]: (after: number) => string } = {
  no_file: (after) => `No file after ${durationWords(after)}`,
  failed: () => "A download failed and searching stopped",
  unmonitored: () => "Not monitored any more",
};

/** Why an In progress Request is Delayed, one line per reason, with the Delayed time in seconds. */
export const delayedWords = (
  why: readonly RequestsAdminRequestDelayedWhyItem[],
  after: number,
): readonly string[] => why.map((each) => delayed[each](after));

/** Why an auto-approval couldn't add a Pending Request, in its Content Type's noun. */
function blockedWords(
  blocked: NonNullable<RequestsAdminRequestBlocked>,
  type: Pick<WorksContentType, "work">,
): string {
  const works = type.work.many.toLowerCase();
  const because =
    blocked === "type_off" ? `${works} are turned off` : `no root is set for ${works}`;
  return `Couldn't add this automatically because ${because}.`;
}

export type BatchAction = "approve" | "deny" | "delete";

const done = { approve: "approved", deny: "denied", delete: "deleted" } as const;

const doneWords = { approve: "Approved", deny: "Denied", delete: "Deleted" } as const;

type Missed = Exclude<RequestsOutcomeOutcome, "approved" | "denied" | "deleted">;

const missed: { readonly [O in Missed]: (one: boolean) => string } = {
  not_pending: (one) => `${one ? "was" : "were"} already approved or denied.`,
  not_found: (one) => `${one ? "was" : "were"} already deleted.`,
  type_off: (one) =>
    `couldn't be added because ${one ? "its" : "their"} kind of media is turned off.`,
  no_root: (one) =>
    `couldn't be added because no root is set for ${one ? "its" : "their"} kind of media.`,
  catalog_unreachable: (one) =>
    `couldn't be added because the metadata source isn't responding. Approve ${one ? "it" : "them"} again later.`,
};

const missedOrder: readonly Missed[] = [
  "not_pending",
  "not_found",
  "type_off",
  "no_root",
  "catalog_unreachable",
];

/**
 * One toast for a batch: how many went through, then how many didn't and
 * why. "Denied 12 Requests. 2 were already approved or denied."
 */
export function batchWords(action: BatchAction, results: readonly RequestsOutcome[]): string {
  const went = results.filter(({ outcome }) => outcome === done[action]).length;
  const counts = missedOrder.flatMap((outcome) => {
    const count = results.filter((result) => result.outcome === outcome).length;
    return count === 0 ? [] : [{ outcome, count }];
  });
  const lead = went === 0 ? [] : [`${doneWords[action]} ${countWords(went, request)}.`];
  const rest = counts.map(({ outcome, count }, index) => {
    const subject = went === 0 && index === 0 ? countWords(count, request) : String(count);
    return `${subject} ${missed[outcome](count === 1)}`;
  });
  return [...lead, ...rest].join(" ");
}

/** Whether none of a batch went through, so its toast takes the fail look. */
export const batchFailed = (action: BatchAction, results: readonly RequestsOutcome[]): boolean =>
  !results.some(({ outcome }) => outcome === done[action]);

export const stageWords: { readonly [S in RequestsAdminRequest["stage"]]: string } = {
  pending: "Pending",
  approved: "Approved",
  searching: "Searching",
  downloading: "Downloading",
  processing: "Processing",
  available: "Available",
  denied: "Denied",
};

/** How far a Downloading Request has got, as "40%", or nothing at any other stage. */
export function progressWords({ stage, progress }: RequestsAdminRequest): string | undefined {
  if (stage !== "downloading" || progress === null || progress.total === 0) {
    return undefined;
  }
  return `${Math.floor((progress.done / progress.total) * 100)}%`;
}

const following = { one: "following", many: "following" } as const;

/** A row's second line before its age: the noun, the picks, the requester and how many follow. */
export function askerWords(
  row: Pick<RequestsAdminRequest, "picks" | "requester" | "watchers">,
  type: WorksContentType | undefined,
): string {
  const asker = row.requester?.name ?? "Former Member";
  return [
    type?.work.one,
    type === undefined ? undefined : picksWords(row.picks, type),
    row.watchers > 0 ? `${asker}, ${countWords(row.watchers, following)}` : asker,
  ]
    .filter((part) => part !== undefined)
    .join(" · ");
}

/** What on a row needs a look: a disabled Member, a blocked auto-approval, a Work gone, each Delayed reason. */
export function warningWords(
  row: RequestsAdminRequest,
  type: WorksContentType | undefined,
  delayedAfter: number,
): readonly string[] {
  return [
    ...(row.stage === "pending" && row.requester?.disabled === true ? ["Member disabled"] : []),
    ...(row.blocked !== null && type !== undefined ? [blockedWords(row.blocked, type)] : []),
    ...(row.gone ? ["No longer in the library"] : []),
    ...delayedWords(row.delayedWhy, delayedAfter),
  ];
}
