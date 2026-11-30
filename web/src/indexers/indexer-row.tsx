import { Link } from "@tanstack/react-router";
import { useId } from "react";

import type { IndexersIndexer, NodesNode } from "../api/gen/model";
import { StatusLine } from "./status-line";
import { IndexerSwitch } from "./switches";
import { kindOf, nodeName } from "./words";

/** An Indexer in its Tracker's list: what it is, where it searches from, its status and its switches. */
export function IndexerRow({
  indexer,
  nodes,
}: {
  indexer: IndexersIndexer;
  nodes: readonly NodesNode[];
}) {
  const nameId = useId();
  const others = indexer.trackerIds.length - 1;
  return (
    <li
      aria-labelledby={nameId}
      className="@container relative first:rounded-t-card last:rounded-b-card not-first:before:absolute not-first:before:inset-x-0 not-first:before:top-0 not-first:before:h-px not-first:before:bg-line in-data-[density=touch]:not-first:before:left-4"
    >
      <div className="flex flex-col gap-2 px-4 py-3 @[680px]:flex-row @[680px]:items-center @[680px]:gap-6">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5">
          <Link
            id={nameId}
            to="/settings/indexers/$indexerId"
            params={{ indexerId: indexer.id }}
            className="self-start rounded-field font-title text-text underline-offset-4 hover:underline in-data-[density=touch]:text-dialog-title in-data-[density=touch]:font-title"
          >
            {indexer.name}
          </Link>
          <p className="text-small text-muted">
            {kindOf(indexer)} on {nodeName(nodes, indexer.homeNodeId)}
          </p>
          <StatusLine indexer={indexer} />
        </div>
        <div className="flex flex-col gap-1">
          <div className="flex flex-wrap gap-x-5">
            <IndexerSwitch indexer={indexer} name="on" />
            <IndexerSwitch indexer={indexer} name="automaticSearch" />
            <IndexerSwitch indexer={indexer} name="rss" />
          </div>
          {others > 0 && (
            <p className="text-small text-muted">
              Turning it off also stops searching on {others}{" "}
              {others === 1 ? "other Tracker" : "other Trackers"}.
            </p>
          )}
        </div>
      </div>
    </li>
  );
}
