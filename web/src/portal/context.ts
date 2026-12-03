import { type QueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { useMemo } from "react";

import type { WorksContentType } from "../api/gen/model";
import { getGetMyRequestsStatusSuspenseQueryOptions } from "../api/gen/query/requests/requests";
import { getListContentTypesSuspenseQueryOptions } from "../api/gen/query/works/works";
import { ensureQuery } from "../api/query-client";
import { type IsoDay, todayIn } from "../format/days";
import { useAccount } from "../session/session";
import { useClockValue } from "../ui/clock";

/** Whether the viewer may request now: off with Requests off, none with no requestable type on. An Admin is always open. */
export type RequestGate = "open" | "off" | "none";

/** Why a Member can't request, in place of the request actions. */
export const closedWords: { readonly [G in Exclude<RequestGate, "open">]: string } = {
  off: "An Admin has turned Requests off. You can't request anything right now.",
  none: "You can't request anything right now.",
};

export type MemberContext = {
  /** The Controller's day, in its time zone. */
  readonly today: IsoDay;
  readonly gate: RequestGate;
  readonly admin: boolean;
  readonly types: readonly WorksContentType[];
};

export const memberStatus = getGetMyRequestsStatusSuspenseQueryOptions;

export const loadMemberContext = (queryClient: QueryClient): Promise<unknown> =>
  Promise.all([
    ensureQuery(queryClient, memberStatus()),
    ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
  ]);

function gateOf(admin: boolean, open: boolean, anyType: boolean): RequestGate {
  if (admin) {
    return "open";
  }
  if (open) {
    return anyType ? "open" : "none";
  }
  return "off";
}

/** The one place that decides whether the viewer may request, and the facts every Member's words read. */
export function useMemberContext(): MemberContext {
  const status = useSuspenseQuery(memberStatus()).data;
  const { contentTypes } = useSuspenseQuery(getListContentTypesSuspenseQueryOptions()).data;
  const { admin } = useAccount();
  const today = useClockValue("minute", (now) => todayIn(status.zone, now));
  const gate = gateOf(admin, status.open, status.types.length > 0);
  return useMemo(
    () => ({ today, gate, admin, types: contentTypes }),
    [today, gate, admin, contentTypes],
  );
}

/** The Content Type with this id. Every id the server names is listed. */
export function typeOf(ctx: Pick<MemberContext, "types">, contentType: string): WorksContentType {
  const type = ctx.types.find(({ id }) => id === contentType);
  if (type === undefined) {
    throw new Error(`${contentType} isn't a listed Content Type`);
  }
  return type;
}
