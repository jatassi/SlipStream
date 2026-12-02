import { Link } from "@tanstack/react-router";
import { memo } from "react";

import { Checkbox } from "../ui/checkbox";
import { Poster } from "../ui/work";
import { type CellHandlers, focusTarget } from "./picking";
import { posterView } from "./poster-view";
import type { LibraryWork } from "./rows";
import { WorkMenu } from "./row-menu";
import { leadFact } from "./values";
import { WorkStatus } from "./work-status";

export type PosterCardProps = {
  readonly work: LibraryWork;
  readonly picked: boolean;
  readonly selecting: boolean;
  readonly tabbable: boolean;
  readonly handlers: CellHandlers;
  readonly onPick: (id: string, range: boolean) => void;
};

function PickBox({
  work,
  picked,
  shown,
  onPick,
}: Pick<PosterCardProps, "work" | "picked" | "onPick"> & { shown: boolean }) {
  return (
    <span
      className={`absolute top-2 left-2 rounded-field bg-overlay px-1.5 ${shown ? "" : "opacity-0 group-hover/card:opacity-100 group-focus-within/card:opacity-100"}`}
    >
      <Checkbox
        label={`Select ${work.label}`}
        hideLabel
        size="lg"
        checked={picked}
        onCheckedChange={(_, by) => {
          onPick(work.id, by.shiftKey);
        }}
      />
    </span>
  );
}

/**
 * One Work in the grid: the kit's poster, quiet when nothing of it is
 * monitored, then its first fact and its status. It draws again only when
 * its row or its pick changes. Its menu, shown on hover or focus and always
 * on a touch screen, holds Search and Manual search.
 */
export const PosterCard = memo(function PosterCard({
  work,
  picked,
  selecting,
  tabbable,
  handlers,
  onPick,
}: PosterCardProps) {
  const fact = leadFact(work);
  return (
    <li data-work-id={work.id} className="group/card relative flex min-w-0 flex-col gap-1">
      <span className={work.monitored === "none" ? "opacity-55" : ""}>
        <Poster
          view={posterView(work)}
          markEdge="bottom"
          render={
            <Link
              to="/works/$workId"
              params={{ workId: work.id }}
              {...{ [focusTarget]: "" }}
              tabIndex={tabbable ? 0 : -1}
              onClick={(event) => {
                handlers.onClick(event, work.id);
              }}
              onKeyDown={(event) => {
                handlers.onKeyDown(event, work.id);
              }}
              onFocus={() => {
                handlers.onFocus(work.id);
              }}
            />
          }
        />
      </span>
      {picked && (
        <span className="pointer-events-none absolute inset-x-0 top-0 aspect-2/3 rounded-card ring-2 ring-text" />
      )}
      {fact !== undefined && <span className="truncate text-small text-muted">{fact}</span>}
      <WorkStatus work={work} />
      <PickBox work={work} picked={picked} shown={selecting || picked} onPick={onPick} />
      <span className="absolute top-2 right-2 rounded-pill bg-overlay opacity-0 group-hover/card:opacity-100 group-focus-within/card:opacity-100 has-aria-expanded:opacity-100 pointer-coarse:opacity-100">
        <WorkMenu work={work} />
      </span>
    </li>
  );
});
