import { createFileRoute } from "@tanstack/react-router";

import { Home, loadHome } from "../../portal/home/home";
import { Skeleton } from "../../ui/skeleton";

export const Route = createFileRoute("/portal/")({
  staticData: { title: "Home" },
  loader: ({ context }) => loadHome(context.queryClient),
  pendingComponent: () => <Skeleton label="Loading Home" shape="rows" lines={2} />,
  component: Home,
});
