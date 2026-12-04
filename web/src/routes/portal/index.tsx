import { createFileRoute } from "@tanstack/react-router";

import { Home, loadHome } from "../../portal/home/home";
import { PagePending } from "../../shell/page";
import { portalPendingMs } from "../../shell/portal/pending";

export const Route = createFileRoute("/portal/")({
  staticData: { title: "Home" },
  loader: ({ context }) => loadHome(context.queryClient),
  pendingMs: portalPendingMs,
  pendingComponent: () => <PagePending label="Loading Home" shape="rows" lines={2} />,
  component: Home,
});
