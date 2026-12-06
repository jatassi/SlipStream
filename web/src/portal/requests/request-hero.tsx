import { Link } from "@tanstack/react-router";

import type { RequestsMemberRequest, WorksContentType } from "../../api/gen/model";
import { OwnTitle } from "../../shell/page";
import { posterArt, useArtworkField } from "../../ui/artwork";
import { Button } from "../../ui/button";
import { WorkHero } from "../../ui/work";
import { typeOf, useMemberContext } from "../context";
import type { Place } from "../standing";
import { ReportButton, useMemberSubtitles } from "../subtitles/report-button";
import { requestFactsWords } from "../words";
// oxlint-disable-next-line import/max-dependencies -- the hero draws the Request's actions and Report subtitles beside them
import { Actions, type Reread } from "./request-actions";

/** The Work's page, from its Request. */
function WorkLink({ request, noun }: { request: RequestsMemberRequest; noun: string }) {
  return (
    <Button
      nativeButton={false}
      render={
        <Link
          to="/portal/works/$contentType/$key"
          params={{ contentType: request.contentType, key: request.key }}
        />
      }
    >
      See the {noun}
    </Button>
  );
}

/** Report subtitles on a movie Request that is ready to watch; a series Request lists no episodes. */
function RequestReport({
  request,
  place,
  type,
}: {
  request: RequestsMemberRequest;
  place: Place;
  type: WorksContentType;
}) {
  const ready = type.items === "one" && place.kind === "ready";
  const read = useMemberSubtitles(request.contentType, request.key, ready);
  const [only] = read.data?.items ?? [];
  return (
    ready && <ReportButton read={read} itemKey={only?.key} noun={type.item.one.toLowerCase()} />
  );
}

/**
 * A Request's hero, as its Work's page draws one: the poster, the title and
 * what it requested, one status line, Follow, Stop following, Cancel or
 * Request again, Report subtitles, and the way to the Work.
 */
export function RequestHero({
  request,
  place,
  line,
  reread,
}: {
  request: RequestsMemberRequest;
  place: Place;
  line: string | null;
  reread: Reread;
}) {
  const ctx = useMemberContext();
  const type = typeOf(ctx, request.contentType);
  const art = posterArt(request.poster ?? undefined);
  useArtworkField(art, false);
  return (
    <OwnTitle>
      <WorkHero
        view={{
          title: request.label,
          facts: requestFactsWords(request, type),
          overview: "",
          art,
          failed: false,
          chips: [],
        }}
        titleLevel={1}
        actions={
          <div className="flex flex-col items-start gap-3">
            {line !== null && <p className="text-body text-text">{line}</p>}
            {place.kind === "denied" && place.reason !== "" && (
              <p className="text-body text-muted">{place.reason}</p>
            )}
            <div className="flex flex-wrap gap-2">
              <Actions request={request} place={place} ctx={ctx} reread={reread} />
              <RequestReport request={request} place={place} type={type} />
              {place.kind !== "gone" && (
                <WorkLink request={request} noun={type.work.one.toLowerCase()} />
              )}
            </div>
          </div>
        }
      />
    </OwnTitle>
  );
}
