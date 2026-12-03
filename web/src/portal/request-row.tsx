import type { RequestsMemberRequest } from "../api/gen/model";
import { posterArt } from "../ui/artwork";
import { type Clock, useClock } from "../ui/clock";
import { RequestRow, type RequestState, type RequestView } from "../ui/request-row";
import { whenWords } from "../ui/time-words";
import { type MemberContext, typeOf, useMemberContext } from "./context";
import { placeOfRequest } from "./standing";
import { viewOf } from "./views";
import { levelStagesWords, memberPicksWords } from "./words";

function requestView(
  request: RequestsMemberRequest,
  ctx: MemberContext,
  clock: Clock,
): RequestView {
  const { row } = viewOf(placeOfRequest(request), ctx);
  if (row === null) {
    throw new Error("a Request always stands somewhere a row shows");
  }
  const type = typeOf(ctx, request.contentType);
  const art = posterArt(request.poster ?? undefined);
  const facts = [
    memberPicksWords(request, type),
    ...(request.levels.length > 1 ? [levelStagesWords(request.levels, type)] : []),
  ].join(" · ");
  const requester = request.requester ?? "Former Member";
  const ago = whenWords(request.madeAt, "ago", clock);
  const state: RequestState =
    row.state.kind === "approved"
      ? {
          kind: "approved",
          journey: {
            key: request.id,
            title: request.label,
            art,
            facts,
            node: null,
            failure: null,
            ...row.state.journey,
          },
        }
      : row.state;
  return {
    key: request.id,
    title: request.label,
    art,
    facts,
    requester,
    asked: request.mine ? `Requested ${ago}` : `Requested by ${requester} · ${ago}`,
    limit: row.limit,
    state,
  };
}

/**
 * A Member's Request in a row: what it requested, who and when, and its
 * stage walk from placeViews. A Member never approves or denies, so no
 * decision copy is passed.
 */
export function MemberRequestRow({
  request,
  href,
  onOpen,
}: {
  request: RequestsMemberRequest;
  href?: string;
  onOpen?: () => void;
}) {
  const view = requestView(request, useMemberContext(), useClock());
  return <RequestRow view={view} copy={{ denied: "Denied" }} href={href} onOpen={onOpen} />;
}
