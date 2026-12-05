import type {
  RequestsBrief,
  RequestsMemberRequest,
  RequestsReady,
  RequestsStanding as Standing,
} from "../api/gen/model";
import { type IsoDay, isoDay } from "../format/days";
import { type MemberContext, typeOf } from "./context";
import { type MineIndex, type WorkKey, keyOf, noMine } from "./mine";

export type Relation = "mine" | "following" | "other";

/** Not out yet; day null when it has no release date. */
export type Out = { readonly day: IsoDay | null };

type Active = { who: Relation; id: string };

/** Where a Work or a Request stands for the caller. Only placeOf makes one. */
export type Place =
  | { kind: "absent"; out: Out | null }
  | ({ kind: "pending"; out: Out | null } & Active)
  | ({ kind: "searching" } & Active)
  | ({ kind: "unreleased"; out: Out } & Active)
  | ({ kind: "downloading"; progress: number | null } & Active)
  | ({ kind: "processing" } & Active)
  | ({ kind: "delayed"; at: "searching" | "downloading" | "processing" } & Active)
  | { kind: "partly"; ready: RequestsReady; type: string }
  | { kind: "ready" }
  | { kind: "denied"; reason: string; by: string | null }
  | { kind: "gone"; who: Relation; type: string };

type Stage = RequestsBrief["stage"];
type ActiveStage = Exclude<Stage, "available" | "denied">;
type ActiveBrief = RequestsBrief & { stage: ActiveStage };

/** Pending, or approved and not Available while its Work is held. */
const isActive = (brief: RequestsBrief): brief is ActiveBrief =>
  brief.stage !== "available" && brief.stage !== "denied" && !brief.gone;

const relationOf = ({ mine, following }: RequestsBrief): Relation => {
  if (mine) {
    return "mine";
  }
  return following ? "following" : "other";
};

const outOf = (day: string | null): Out => ({ day: day === null ? null : isoDay(day) });

const delayedAt = {
  pending: "searching",
  approved: "searching",
  searching: "searching",
  downloading: "downloading",
  processing: "processing",
} as const satisfies { readonly [S in ActiveStage]: Extract<Place, { kind: "delayed" }>["at"] };

function activePlace(brief: ActiveBrief, standing: Standing): Place {
  const who = relationOf(brief);
  const { id } = brief;
  if (brief.stage === "pending") {
    const out = brief.unreleased ? brief.releaseDay : standing.releaseDay;
    return {
      kind: "pending",
      who,
      id,
      out: brief.unreleased || standing.unreleased ? outOf(out) : null,
    };
  }
  if (brief.delayed) {
    return { kind: "delayed", who, id, at: delayedAt[brief.stage] };
  }
  if (brief.unreleased) {
    return { kind: "unreleased", who, id, out: outOf(brief.releaseDay) };
  }
  if (brief.stage === "downloading") {
    const { progress } = brief;
    return {
      kind: "downloading",
      who,
      id,
      progress: progress === null || progress.total === 0 ? null : progress.done / progress.total,
    };
  }
  return { kind: brief.stage === "processing" ? "processing" : "searching", who, id };
}

const briefOf = (r: RequestsMemberRequest): RequestsBrief => ({
  id: r.id,
  stage: r.stage,
  delayed: r.delayed,
  unreleased: r.unreleased,
  releaseDay: r.releaseDay,
  progress: r.progress,
  gone: r.gone,
  mine: r.mine,
  following: r.following,
  requester: r.requester,
});

const typeOfKey = (ref: WorkKey) => ref.slice(0, ref.indexOf("/"));

/**
 * The one decision of where a Work stands for the caller, first match wins:
 * playable, then an active Request (the caller's own or followed one from
 * the live lists before the served brief), then partly ready, then the
 * caller's own ended Request, then nothing.
 */
export function placeOf(standing: Standing, ref: WorkKey, mine: MineIndex): Place {
  if (standing.availability === "playable") {
    return { kind: "ready" };
  }
  const own = mine.get(ref);
  const mineBrief = own === undefined ? undefined : briefOf(own);
  const brief =
    mineBrief !== undefined && isActive(mineBrief) ? mineBrief : (standing.request ?? undefined);
  if (brief !== undefined && isActive(brief)) {
    return activePlace(brief, standing);
  }
  if (standing.availability === "partly") {
    return { kind: "partly", ready: standing.ready, type: typeOfKey(ref) };
  }
  if (brief?.stage === "denied") {
    return { kind: "denied", reason: "", by: null };
  }
  if (brief?.gone === true) {
    return { kind: "gone", who: relationOf(brief), type: typeOfKey(ref) };
  }
  return { kind: "absent", out: standing.unreleased ? outOf(standing.releaseDay) : null };
}

/** A Request as a Work's standing, with itself as the brief. */
export function standingOfRequest(r: RequestsMemberRequest): Standing {
  const brief = briefOf(r);
  const availability =
    r.stage === "available" ? "playable" : isActive(brief) ? "requested" : "none";
  return {
    workId: r.workId,
    availability,
    ready: { levels: [], items: 0, playable: 0, released: 0 },
    unreleased: r.unreleased,
    releaseDay: r.releaseDay,
    request: brief,
  };
}

/** Where one Request stands, read from itself alone, with its denial's reason. */
export function placeOfRequest(r: RequestsMemberRequest): Place {
  const place = placeOf(standingOfRequest(r), keyOf(r.contentType, r.key), noMine);
  return place.kind === "denied"
    ? { kind: "denied", reason: r.reason ?? "", by: r.deniedBy ?? null }
    : place;
}

export type Action =
  | { kind: "none" }
  | { kind: "follow"; id: string }
  | { kind: "following"; id: string }
  | { kind: "request"; whenOut: boolean; oneTap: boolean }
  | { kind: "request-more" };

/** A Work as search, the library and the Work read answer it. */
export type Placed = {
  readonly contentType: string;
  readonly standing: Standing;
  /** Some Item is left to request. Only the Work read, which carries the Items, knows. */
  readonly more?: boolean;
};

/** Whether requesting is one tap: a type whose Works hold one Item, held or requested before. */
export const oneTap = (place: Place, work: Placed, ctx: Pick<MemberContext, "types">): boolean =>
  typeOf(ctx, work.contentType).items === "one" &&
  (work.standing.workId !== null || place.kind === "denied");

const none = { kind: "none" } as const;

/** The Request an Item's place offers to follow: someone else's active one, while the gate is open. */
export const followOf = (place: Place, ctx: MemberContext): string | null =>
  "id" in place && place.who === "other" && ctx.gate === "open" ? place.id : null;

/**
 * The one action a result offers, first match wins. Someone else's active
 * Request on a Work of many Items offers Request more, since it may name
 * only some of them, and the sheet offers Follow on those. The caller's own
 * offers it while some Item is left to request. Only an open gate offers
 * Request and Follow.
 */
export function actionOf(place: Place, work: Placed, ctx: MemberContext): Action {
  const open = ctx.gate === "open";
  if ("id" in place) {
    if (place.who === "mine") {
      return open && work.more === true ? { kind: "request-more" } : none;
    }
    if (place.who === "following") {
      return { kind: "following", id: place.id };
    }
    if (!open) {
      return none;
    }
    return typeOf(ctx, work.contentType).items === "one"
      ? { kind: "follow", id: place.id }
      : { kind: "request-more" };
  }
  if (!open || place.kind === "ready") {
    return none;
  }
  if (place.kind === "partly") {
    return { kind: "request-more" };
  }
  return { kind: "request", whenOut: work.standing.unreleased, oneTap: oneTap(place, work, ctx) };
}
