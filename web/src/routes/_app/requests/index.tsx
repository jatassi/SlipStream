import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/_app/requests/")({
  staticData: { title: "Requests" },
  beforeLoad: () => {
    // oxlint-disable-next-line typescript/only-throw-error -- the router follows a thrown redirect()
    throw redirect({ to: "/requests/pending", replace: true });
  },
});
