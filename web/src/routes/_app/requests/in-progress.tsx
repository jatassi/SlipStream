import { createFileRoute } from "@tanstack/react-router";

import { loadQueue } from "../../../requests/queue";
import { QueueView } from "../../../requests/queue-view";
import { Skeleton } from "../../../ui/skeleton";

export const Route = createFileRoute("/_app/requests/in-progress")({
  staticData: { title: "In progress", view: true },
  loader: ({ context: { queryClient } }) => loadQueue(queryClient, "in-progress"),
  pendingComponent: () => <Skeleton label="Loading Requests" shape="rows" lines={2} />,
  component: InProgressRequests,
});

function InProgressRequests() {
  return <QueueView view="in-progress" />;
}
