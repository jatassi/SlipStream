import { useSuspenseInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { ListRequestsView } from "../api/gen/model";
import { useContentTypes } from "../shell/nav";
import { Empty } from "../ui/empty";
import { ApprovalSheet } from "./approval-sheet";
import { queueQuery, useQueueSettings } from "./queue";
import { QueueBar, QueueMore } from "./queue-bar";
import { QueueRows } from "./queue-rows";
import { useQueuePicks } from "./use-queue-picks";

const empties: { readonly [V in ListRequestsView]: string } = {
  pending: "No Requests are waiting for you.",
  "in-progress": "No approved Request is waiting for a file.",
  available: "No Request is ready to watch yet.",
  denied: "No Request has been denied.",
};

/** One view of the queue with its batch bar and the approval sheet a Pending row opens. */
export function QueueView({ view }: { view: ListRequestsView }) {
  const { delayedAfter } = useQueueSettings();
  const types = useContentTypes();
  const [open, setOpen] = useState<string>();
  const { data, hasNextPage, isFetchingNextPage, fetchNextPage } = useSuspenseInfiniteQuery(
    queueQuery(view),
  );
  const rows = data.pages.flatMap((page) => page.rows);
  const picks = useQueuePicks(rows, view === "pending");
  if (rows.length === 0) {
    return <Empty look="sheet">{empties[view]}</Empty>;
  }
  return (
    <>
      <QueueRows
        rows={rows}
        types={types}
        picks={picks}
        delayedAfter={delayedAfter}
        onOpen={setOpen}
      />
      {hasNextPage && (
        <QueueMore
          busy={isFetchingNextPage}
          onNext={() => {
            if (!isFetchingNextPage) {
              void fetchNextPage();
            }
          }}
        />
      )}
      {picks.picked.length > 0 && <QueueBar picks={picks} />}
      <ApprovalSheet
        id={open}
        onClose={() => {
          setOpen(undefined);
        }}
      />
    </>
  );
}
