import { createFileRoute } from "@tanstack/react-router";

import { loadQueue } from "../../../requests/queue";
import { QueueView } from "../../../requests/queue-view";
import { Skeleton } from "../../../ui/skeleton";

export const Route = createFileRoute("/_app/requests/denied")({
  staticData: { title: "Denied", view: true },
  loader: ({ context: { queryClient } }) => loadQueue(queryClient, "denied"),
  pendingComponent: () => <Skeleton label="Loading Requests" shape="rows" lines={2} />,
  component: DeniedRequests,
});

function DeniedRequests() {
  return <QueueView view="denied" />;
}
