import { createFileRoute } from "@tanstack/react-router";

import { loadQueue } from "../../../requests/queue";
import { QueueView } from "../../../requests/queue-view";
import { Skeleton } from "../../../ui/skeleton";

export const Route = createFileRoute("/_app/requests/available")({
  staticData: { title: "Available", view: true },
  loader: ({ context: { queryClient } }) => loadQueue(queryClient, "available"),
  pendingComponent: () => <Skeleton label="Loading Requests" shape="rows" lines={2} />,
  component: AvailableRequests,
});

function AvailableRequests() {
  return <QueueView view="available" />;
}
