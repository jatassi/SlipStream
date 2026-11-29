import { createFileRoute } from "@tanstack/react-router";

import { loadQueue } from "../../../requests/queue";
import { QueueView } from "../../../requests/queue-view";
import { Skeleton } from "../../../ui/skeleton";

export const Route = createFileRoute("/_app/requests/pending")({
  staticData: { title: "Pending", view: true },
  loader: ({ context: { queryClient } }) => loadQueue(queryClient, "pending"),
  pendingComponent: () => <Skeleton label="Loading Requests" shape="rows" lines={2} />,
  component: PendingRequests,
});

function PendingRequests() {
  return <QueueView view="pending" />;
}
