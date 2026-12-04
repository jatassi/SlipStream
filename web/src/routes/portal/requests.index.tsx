import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

import { ListMyRequestsQueryParams } from "../../api/gen/zod/requests/requests.zod";
import { loadRequests } from "../../portal/requests/lists";
import { RequestsPage } from "../../portal/requests/requests-page";
import { PagePending } from "../../shell/page";
import { portalPendingMs } from "../../shell/portal/pending";

const { scope, view, sort } = ListMyRequestsQueryParams.shape;

export const Route = createFileRoute("/portal/requests/")({
  staticData: { title: "Requests" },
  validateSearch: z.object({
    scope: scope.unwrap().optional().catch(undefined),
    view: view.unwrap().optional().catch(undefined),
    sort: sort.unwrap().optional().catch(undefined),
  }),
  loaderDeps: ({ search }) => search,
  loader: ({ context: { queryClient }, deps }) => loadRequests(queryClient, deps),
  pendingMs: portalPendingMs,
  pendingComponent: () => <PagePending label="Loading your Requests" shape="rows" lines={2} />,
  component: Requests,
});

function Requests() {
  const asked = Route.useSearch();
  const params = Route.useLoaderData();
  const navigate = Route.useNavigate();
  return (
    <RequestsPage
      params={params}
      asked={asked}
      onParams={(next) => {
        void navigate({ search: { ...asked, ...next } });
      }}
    />
  );
}
