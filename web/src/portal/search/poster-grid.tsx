import { Link } from "@tanstack/react-router";

import { Button } from "../../ui/button";
import { useMemberContext } from "../context";
import { keyOf, usePortalMine } from "../mine";
import { PosterTile } from "../poster-tile";
import { RequestSheet } from "../sheet/request-sheet";
import { type Action, actionOf, placeOf } from "../standing";
import { FollowButton } from "../work/follow-button";
import { type GridWork, useGridRequest } from "./grid-request";

function RequestAction({
  work,
  action,
}: {
  work: GridWork;
  action: Extract<Action, { kind: "request" | "request-more" }>;
}) {
  const asking = useGridRequest(work);
  const one = action.kind === "request" && action.oneTap;
  let words = "Request more";
  if (action.kind === "request") {
    words = action.whenOut ? "Request for when it's out" : "Request";
  }
  return (
    <>
      <Button
        size="small"
        busy={asking.busy}
        onClick={() => {
          void asking.request(one);
        }}
      >
        {words}
      </Button>
      {asking.sheet !== null && (
        <RequestSheet
          work={asking.sheet}
          open
          onOpenChange={(open) => {
            if (!open) {
              asking.closeSheet();
            }
          }}
        />
      )}
    </>
  );
}

function TileAction({ work, action }: { work: GridWork; action: Action }) {
  if (action.kind === "follow") {
    return <FollowButton id={action.id} size="small" />;
  }
  if (action.kind === "following") {
    return (
      <Button size="small" disabled>
        Following
      </Button>
    );
  }
  if (action.kind === "none") {
    return null;
  }
  return <RequestAction work={work} action={action} />;
}

const gridLook =
  "grid grid-cols-[repeat(auto-fill,minmax(120px,1fr))] gap-x-5 gap-y-7 phone:grid-cols-3 phone:gap-x-3 phone:gap-y-5";

/** Posters with their captions and each one's single action; `amongReady` when every Work is ready to watch. */
export function PosterGrid({
  works,
  amongReady = false,
}: {
  works: readonly GridWork[];
  amongReady?: boolean;
}) {
  const ctx = useMemberContext();
  const { index } = usePortalMine();
  return (
    <ul className={gridLook}>
      {works.map((work) => {
        const place = placeOf(work.standing, keyOf(work.contentType, work.key), index);
        return (
          <PosterTile
            key={keyOf(work.contentType, work.key)}
            work={work}
            place={place}
            ctx={ctx}
            link={
              <Link
                to="/portal/works/$contentType/$key"
                params={{ contentType: work.contentType, key: work.key }}
              />
            }
            action={<TileAction work={work} action={actionOf(place, work, ctx)} />}
            amongReady={amongReady}
          />
        );
      })}
    </ul>
  );
}
