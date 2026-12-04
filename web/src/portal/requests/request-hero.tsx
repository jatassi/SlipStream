import { Link } from "@tanstack/react-router";

import type { RequestsMemberRequest } from "../../api/gen/model";
import { OwnTitle } from "../../shell/page";
import { posterArt, useArtworkField } from "../../ui/artwork";
import { Button } from "../../ui/button";
import { WorkHero } from "../../ui/work";
import { typeOf, useMemberContext } from "../context";
import type { Place } from "../standing";
import { requestFactsWords } from "../words";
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

/**
 * A Request's hero, as its Work's page draws one: the poster, the title and
 * what it requested, one status line, Follow, Stop following, Cancel or
 * Request again, and the way to the Work.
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
