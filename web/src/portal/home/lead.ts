import type { MediaserversMyAccessRow, RequestsMemberRequest } from "../../api/gen/model";
import type { PortalMine } from "../mine";
import { type Place, placeOfRequest } from "../standing";

/** What Home's first sentence is about, first match wins; none while nothing needs saying. */
export type Lead =
  | { kind: "sharing"; admin: string; server: string }
  | { kind: "ready"; request: RequestsMemberRequest; more: number }
  | { kind: "downloading" | "delayed" | "searching" | "pending"; n: number; of: number };

export type LeadFacts = {
  readonly access: readonly MediaserversMyAccessRow[];
  readonly mine: Pick<PortalMine, "inProgress" | "available" | "counts">;
  /** The previous Home visit, an ISO instant; a first visit passes its own start, so nothing is new. */
  readonly lastVisit: string;
};

type OnTheirWay = "downloading" | "delayed" | "searching";

/** The lead an In progress Request counts toward; a Request that waits to come out counts toward none. */
const wayOf: Partial<Record<Place["kind"], OnTheirWay>> = {
  downloading: "downloading",
  processing: "downloading",
  delayed: "delayed",
  searching: "searching",
};

const onTheirWay = ["downloading", "delayed", "searching"] as const satisfies readonly OnTheirWay[];

export function homeLead({ access, mine, lastVisit }: LeadFacts): Lead | null {
  const waiting = access.find((row) => row.state === "waiting");
  if (waiting !== undefined) {
    return {
      kind: "sharing",
      admin: waiting.adminName,
      server: waiting.server.name,
    };
  }
  const since = Date.parse(lastVisit);
  const fresh = mine.available.filter(
    ({ availableAt }) => availableAt !== null && Date.parse(availableAt) > since,
  );
  const [newest] = fresh;
  if (newest !== undefined) {
    return { kind: "ready", request: newest, more: fresh.length - 1 };
  }
  const of = mine.counts.inProgress + mine.counts.pending;
  const ways = mine.inProgress.map((request) => wayOf[placeOfRequest(request).kind]);
  for (const kind of onTheirWay) {
    const n = ways.filter((way) => way === kind).length;
    if (n > 0) {
      return { kind, n, of };
    }
  }
  if (mine.counts.pending > 0) {
    return { kind: "pending", n: mine.counts.pending, of };
  }
  return null;
}
