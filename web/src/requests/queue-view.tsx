import { useSuspenseInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";

import type { ListRequestsView, RequestsViewCounts } from "../api/gen/model";
import { useContentTypes } from "../shell/nav";
import { Empty } from "../ui/empty";
import { Tray } from "../ui/tray";
import { ApprovalSheet } from "./approval-sheet";
import { queueQuery, useQueueSettings } from "./queue";
import { QueueBar, QueueMore } from "./queue-bar";
import { QueueRows } from "./queue-rows";
// oxlint-disable-next-line import/max-dependencies -- a view lays out its tray, rows, batch bar, next page and approval sheet
import { useQueuePicks } from "./use-queue-picks";

const titles: { readonly [V in ListRequestsView]: string } = {
  pending: "Pending",
  "in-progress": "In progress",
  available: "Available",
  denied: "Denied",
};

const counted = {
  pending: "pending",
  "in-progress": "inProgress",
  available: "available",
  denied: "denied",
} as const satisfies { readonly [V in ListRequestsView]: keyof RequestsViewCounts };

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
  const count = data.pages[0]?.counts[counted[view]] ?? rows.length;
  if (rows.length === 0) {
    return (
      <Tray title={titles[view]} count={0}>
        <Empty look="sheet">{empties[view]}</Empty>
      </Tray>
    );
  }
  return (
    <>
      <Tray title={titles[view]} count={count}>
        <QueueRows
          rows={rows}
          types={types}
          picks={picks}
          delayedAfter={delayedAfter}
          onOpen={setOpen}
        />
      </Tray>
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
