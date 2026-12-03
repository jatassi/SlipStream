import type {
  RequestsMemberWork,
  RequestsStanding,
  RequestsWorkItem,
  RequestsWorkLevel,
} from "../../api/gen/model";
import { countWords } from "../../format";
import { type IsoDay, isoDay, outDayWords } from "../../format/days";
import { type MemberContext, typeOf } from "../context";
import { type MineCounts, keyOf, noMine } from "../mine";
import { type Place, actionOf, placeOf } from "../standing";
import { viewOf } from "../views";
import { submitWords } from "../words";
import type { PickShape, Picks } from "./picks";

export type ItemFacts = {
  readonly key: string;
  readonly label: string;
  readonly pickable: boolean;
  readonly checked: boolean;
  readonly line: string;
  /** Another Member's active Request naming it, to follow. */
  readonly follow: string | null;
};

export type LevelFacts = {
  readonly key: string;
  readonly label: string;
  readonly aside: boolean;
  readonly check: boolean | "mixed";
  readonly pickable: boolean;
  readonly line: string;
  readonly items: readonly ItemFacts[];
};

export type SheetFacts = {
  readonly levels: readonly LevelFacts[];
  readonly submit: string;
  readonly empty: boolean;
  /** The Not out yet callout's sentence, or null while something picked is out. */
  readonly notOut: string | null;
  /** The day the pick comes out, for the answer. */
  readonly outDay: IsoDay | null;
  /** How a Request works shows while the caller has no Requests. */
  readonly teaches: boolean;
};

const itemStanding = (item: RequestsWorkItem, workId: string | null): RequestsStanding => ({
  workId,
  availability: item.playable ? "playable" : item.request === null ? "none" : "requested",
  ready: { levels: [], items: 0, playable: 0, released: 0 },
  unreleased: !item.released,
  releaseDay: item.releaseDay,
  request: item.request,
});

/** An Item's own standing, through the same rules as a Work's. */
function placeOfItem(work: RequestsMemberWork, item: RequestsWorkItem): Place {
  return placeOf(
    itemStanding(item, work.standing.workId),
    keyOf(work.contentType, work.key),
    noMine,
  );
}

const pickableKinds: ReadonlySet<Place["kind"]> = new Set(["absent", "denied", "gone"]);

function lineOf(place: Place, item: RequestsWorkItem, ctx: MemberContext): string {
  const view = viewOf(place, ctx);
  if (place.kind === "absent") {
    return place.out === null ? "" : view.tag;
  }
  if (!("who" in place) || place.who === "mine") {
    return view.caption ?? "";
  }
  if (place.who === "following") {
    return "You're following this Request";
  }
  return `Requested by ${item.request?.requester ?? "a Former Member"}`;
}

function itemFacts(
  work: RequestsMemberWork,
  item: RequestsWorkItem,
  checked: boolean,
  ctx: MemberContext,
): ItemFacts {
  const place = placeOfItem(work, item);
  const action = actionOf(place, { contentType: work.contentType, standing: work.standing }, ctx);
  return {
    key: item.key,
    label: item.label,
    pickable: pickableKinds.has(place.kind),
    checked,
    line: lineOf(place, item, ctx),
    follow: action.kind === "follow" ? action.id : null,
  };
}

const ordered = (levels: readonly RequestsWorkLevel[]) =>
  levels.toSorted((a, b) => Number(a.aside) - Number(b.aside));

const pickableIn = (work: RequestsMemberWork, level: RequestsWorkLevel) =>
  level.items.filter((item) => pickableKinds.has(placeOfItem(work, item).kind));

/** Which Items of each level can be picked, and the levels All picks: every one but the asides. */
export function pickShape(work: RequestsMemberWork): PickShape {
  const levels = new Map(
    work.levels.map((level) => [level.key, pickableIn(work, level).map(({ key }) => key)]),
  );
  return {
    levels,
    main: work.levels
      .filter((level) => !level.aside && (levels.get(level.key)?.length ?? 0) > 0)
      .map(({ key }) => key),
  };
}

function checkOf(items: readonly ItemFacts[]): boolean | "mixed" {
  const pickable = items.filter((item) => item.pickable);
  const checked = pickable.filter((item) => item.checked).length;
  if (checked === 0) {
    return false;
  }
  return checked === pickable.length ? true : "mixed";
}

function levelFacts(
  work: RequestsMemberWork,
  level: RequestsWorkLevel,
  picks: Picks,
  ctx: MemberContext,
): LevelFacts {
  const whole = picks.levels.has(level.key);
  const items = level.items.map((item) =>
    itemFacts(work, item, whole || picks.items.has(item.key), ctx),
  );
  const noun = typeOf(ctx, work.contentType).item;
  const count = countWords(items.length, {
    one: noun.one.toLowerCase(),
    many: noun.many.toLowerCase(),
  });
  const lines = new Set(items.map(({ line }) => line));
  const [shared] = lines;
  return {
    key: level.key,
    label: level.label,
    aside: level.aside,
    check: checkOf(items),
    pickable: items.some((item) => item.pickable),
    line:
      lines.size === 1 && shared !== undefined && shared !== "" ? `${count} · ${shared}` : count,
    items,
  };
}

/** The Items a submit would request: the whole Work for a one-Item type, else every pick. */
function pickedItems(work: RequestsMemberWork, picks: Picks, one: boolean) {
  if (one) {
    return work.items;
  }
  return work.levels.flatMap((level) =>
    pickableIn(work, level).filter(
      (item) => picks.levels.has(level.key) || picks.items.has(item.key),
    ),
  );
}

/** Whether nothing picked is out yet, and the first day something is; undefined while something is out. */
function outOf(
  work: RequestsMemberWork,
  picked: readonly RequestsWorkItem[],
): { day: IsoDay | null } | undefined {
  if (picked.length === 0) {
    const { unreleased, releaseDay } = work.standing;
    return unreleased ? { day: releaseDay === null ? null : isoDay(releaseDay) } : undefined;
  }
  if (picked.some((item) => item.released)) {
    return undefined;
  }
  const [first] = picked.flatMap((item) => item.releaseDay ?? []).toSorted();
  return { day: first === undefined ? null : isoDay(first) };
}

/** The Not out yet callout's sentence, on a Work's page and in the sheet. */
export const notOutWords = (day: IsoDay | null, today: IsoDay) =>
  day === null
    ? "It doesn't have a release date yet. Request it now, and SlipStream downloads it as soon as it's out."
    : `It comes out on ${outDayWords(day, today, "sentence")}. Request it now, and SlipStream downloads it as soon as it's out.`;

/** Everything the request sheet draws from the Work's page and the picks, with no read of its own. */
export function sheetFacts(
  work: RequestsMemberWork,
  picks: Picks,
  ctx: MemberContext,
  counts: MineCounts,
): SheetFacts {
  const type = typeOf(ctx, work.contentType);
  const one = type.items === "one";
  const out = outOf(work, pickedItems(work, picks, one));
  const labels = work.levels.filter(({ key }) => picks.levels.has(key)).map(({ label }) => label);
  return {
    levels: ordered(work.levels).map((level) => levelFacts(work, level, picks, ctx)),
    submit: submitWords(
      { levels: labels, items: picks.items.size, future: picks.future },
      type,
      out !== undefined,
    ),
    empty: !one && picks.levels.size === 0 && picks.items.size === 0 && !picks.future,
    notOut: out === undefined ? null : notOutWords(out.day, ctx.today),
    outDay: out?.day ?? null,
    teaches: counts.total === 0,
  };
}
