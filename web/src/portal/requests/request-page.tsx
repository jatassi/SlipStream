import { Link } from "@tanstack/react-router";

import type { RequestsMemberRequest } from "../../api/gen/model";
import { bytes } from "../../format";
import { PosterArtwork, posterArt, useArtworkField } from "../../ui/artwork";
import { StepTrail, type TrailStep } from "../../ui/step-trail";
import { typeOf, useMemberContext } from "../context";
import { type Place, placeOfRequest } from "../standing";
import { viewOf } from "../views";
import { Actions, type Reread } from "./request-actions";
import { Levels, RequestFacts } from "./request-facts";

/** The trail from placeViews, with the size downloaded under a running download. */
function trailOf(
  steps: readonly TrailStep[],
  place: Place,
  request: RequestsMemberRequest,
): readonly TrailStep[] {
  const { progress } = request;
  if (place.kind !== "downloading" || progress === null) {
    return steps;
  }
  return steps.map((step) =>
    step.state === "running"
      ? { ...step, detail: `${bytes(progress.done)} of ${bytes(progress.total)}` }
      : step,
  );
}

/** The one status line, if any; a denial names the Admin when the Request says, its reason drawn under it. */
const statusLine = (
  line: string | null,
  place: Place,
  request: RequestsMemberRequest,
): string | null =>
  place.kind === "denied" ? `${request.deniedBy ?? "An Admin"} denied this Request.` : line;

/**
 * A Request as a Member sees it: the Work's poster linking to its page, one
 * status line, the steps it has walked, each level's stage, its facts, and
 * Follow, Stop following, Cancel or Request again.
 */
export function RequestPage({
  request,
  reread,
}: {
  request: RequestsMemberRequest;
  reread: Reread;
}) {
  const ctx = useMemberContext();
  const type = typeOf(ctx, request.contentType);
  const place = placeOfRequest(request);
  const { trail } = viewOf(place, ctx);
  const line = trail === null ? null : statusLine(trail.line, place, request);
  const art = posterArt(request.poster ?? undefined);
  useArtworkField(art, false);
  return (
    <div className="flex flex-col gap-6">
      <div className="flex gap-4">
        <Link
          to="/portal/works/$contentType/$key"
          params={{ contentType: request.contentType, key: request.key }}
          className="shrink-0"
        >
          <PosterArtwork art={art} label={request.label} />
        </Link>
        <div className="flex min-w-0 flex-col items-start gap-3">
          {line !== null && <p className="text-body text-text">{line}</p>}
          {place.kind === "denied" && place.reason !== "" && (
            <p className="text-body text-muted">{place.reason}</p>
          )}
          <Actions request={request} place={place} ctx={ctx} reread={reread} />
        </div>
      </div>
      {trail !== null && trail.steps.length > 0 && (
        <StepTrail steps={trailOf(trail.steps, place, request)} />
      )}
      <Levels request={request} type={type} />
      <RequestFacts request={request} type={type} />
    </div>
  );
}
