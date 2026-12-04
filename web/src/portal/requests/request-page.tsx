import type { RequestsMemberRequest } from "../../api/gen/model";
import { bytes } from "../../format";
import { StepTrail, type TrailStep } from "../../ui/step-trail";
import { typeOf, useMemberContext } from "../context";
import { type Place, placeOfRequest } from "../standing";
import { viewOf } from "../views";
import type { Reread } from "./request-actions";
import { Levels, RequestFacts } from "./request-facts";
import { RequestHero } from "./request-hero";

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
 * A Request as a Member sees it, laid out as its Work's page: its hero, then
 * the steps it has walked, each level's stage and its facts at the reading
 * width.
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
  return (
    <div className="flex flex-col gap-6">
      <RequestHero request={request} place={place} line={line} reread={reread} />
      <div className="flex max-w-narrow flex-col gap-6">
        {trail !== null && trail.steps.length > 0 && (
          <StepTrail steps={trailOf(trail.steps, place, request)} />
        )}
        <Levels request={request} type={type} />
        <RequestFacts request={request} type={type} />
      </div>
    </div>
  );
}
