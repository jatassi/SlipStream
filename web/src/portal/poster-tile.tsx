import type { ReactElement, ReactNode } from "react";

import type { RequestsFound } from "../api/gen/model";
import { posterArt } from "../ui/artwork";
import { Poster } from "../ui/work";
import type { MemberContext } from "./context";
import { keyOf } from "./mine";
import type { Place } from "./standing";
import { viewOf } from "./views";

export type TileWork = Pick<RequestsFound, "contentType" | "key" | "label" | "year" | "poster">;

/**
 * One Work in a portal grid or row: the kit's poster with its mark, the
 * caption under it on every device, and at most one action. The poster's
 * accessible name carries the caption, so the caption is hidden from
 * assistive technology. Among Works that are all ready to watch, a caption
 * saying so is left out.
 */
export function PosterTile({
  work,
  place,
  ctx,
  link,
  action,
  amongReady = false,
}: {
  work: TileWork;
  place: Place;
  ctx: MemberContext;
  amongReady?: boolean;
  /** The router's link to the Work's page. */
  link: ReactElement;
  action?: ReactNode;
}) {
  const view = viewOf(place, ctx);
  return (
    <li className="flex min-w-0 flex-col gap-1">
      <Poster
        view={{
          id: keyOf(work.contentType, work.key),
          title: work.label,
          year: work.year,
          art: posterArt(work.poster ?? undefined),
          ...view.poster,
          line: view.caption,
          label: view.label(work.label),
        }}
        render={link}
      />
      {view.caption !== null && !(amongReady && place.kind === "ready") && (
        <span aria-hidden className="truncate text-small text-muted">
          {view.caption}
        </span>
      )}
      {action}
    </li>
  );
}
