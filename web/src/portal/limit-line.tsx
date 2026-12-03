import { useSuspenseQuery } from "@tanstack/react-query";

import type { RequestsMemberStatus } from "../api/gen/model";
import { nounOf } from "../format";
import { type Clock, useClock } from "../ui/clock";
import { whenWords } from "../ui/time-words";
import { memberStatus, useMemberContext } from "./context";

const requests = { one: "Request", many: "Requests" } as const;

/** The limits and the clock they renew on. */
export type LimitFacts = { readonly status: RequestsMemberStatus; readonly clock: Clock };

/**
 * S40 (Requests and approval)'s over-limit sentence for a type whose weekly
 * limit is used up, about "This one" just made or "The next one"; undefined
 * while auto-approval has room.
 */
export function overLimitWords(
  contentType: string,
  which: "This one" | "The next one",
  { status, clock }: LimitFacts,
): string | undefined {
  const use = status.types.find((each) => each.contentType === contentType);
  const limit = use?.limit ?? null;
  if (
    !status.autoApprove ||
    use === undefined ||
    limit === null ||
    limit === 0 ||
    use.used < limit
  ) {
    return undefined;
  }
  return `You've used this week's ${limit} ${use.noun.one.toLowerCase()} ${nounOf(limit, requests)}. ${which} waits for an Admin to approve it. Your Request limit renews ${whenWords(use.renewsAt, "at", clock)}.`;
}

/**
 * The Request limit in S40 (Requests and approval)'s words: who approves,
 * how much of each weekly limit is used, and when it renews. With a
 * contentType, only that type's limit speaks.
 */
export function limitWords(facts: LimitFacts, contentType?: string): string {
  const { status, clock } = facts;
  if (!status.autoApprove) {
    return "An Admin approves each of your Requests.";
  }
  const types =
    contentType === undefined
      ? status.types
      : status.types.filter((each) => each.contentType === contentType);
  const over = types.flatMap(
    (each) => overLimitWords(each.contentType, "The next one", facts) ?? [],
  );
  if (over.length > 0) {
    return over.join(" ");
  }
  const limited = types.flatMap(({ limit, ...rest }) =>
    limit === null ? [] : [{ ...rest, limit, noun: rest.noun.one.toLowerCase() }],
  );
  const lines = limited.map(({ limit, used, noun }) =>
    limit === 0
      ? `An Admin approves each of your ${noun} Requests.`
      : `You've used ${used} of your ${limit} ${noun} ${nounOf(limit, requests)} this week.`,
  );
  const renews = limited.find(({ limit }) => limit > 0)?.renewsAt;
  return [
    ...lines,
    ...(renews === undefined
      ? []
      : [`Your Request limit renews ${whenWords(renews, "at", clock)}.`]),
  ].join(" ");
}

/**
 * The Request limit line under a search field, or under a request sheet's
 * title for its Work's contentType. An Admin has none, Requests off shows its
 * own sentence, and a type with no limit says nothing.
 */
export function LimitLine({ contentType }: { contentType?: string }) {
  const { admin, gate } = useMemberContext();
  const status = useSuspenseQuery(memberStatus()).data;
  const clock = useClock(status.zone);
  const words = limitWords({ status, clock }, contentType);
  if (admin || gate !== "open" || words === "") {
    return null;
  }
  return <p className="text-small text-muted">{words}</p>;
}
