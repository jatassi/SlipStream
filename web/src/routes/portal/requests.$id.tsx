import { useSuspenseQuery } from "@tanstack/react-query";
import { type ErrorComponentProps, createFileRoute } from "@tanstack/react-router";

import { isProblem } from "../../api/errors";
import { getGetMyRequestSuspenseQueryOptions } from "../../api/gen/query/requests/requests";
import { getListContentTypesSuspenseQueryOptions } from "../../api/gen/query/works/works";
import { ensureQuery } from "../../api/query-client";
import { memberStatus } from "../../portal/context";
import { RequestPage } from "../../portal/requests/request-page";
import { NotFound, RouteError } from "../../shell/errors";
import { portalNav } from "../../shell/nav";
// oxlint-disable-next-line import/max-dependencies -- the route loads the Request and what its words read, and says when it's gone
import { PagePending } from "../../shell/page";
import { portalPendingMs } from "../../shell/portal/pending";
import { loaderTitle } from "../../shell/titles";

const requests = portalNav.find(({ id }) => id === "requests") ?? portalNav[0];

/** A Request an Admin deleted reads as the portal's not-found page, back to Requests. */
function RequestProblem(props: ErrorComponentProps) {
  return isProblem(props.error, "not_found") ? (
    <NotFound home={requests} />
  ) : (
    <RouteError {...props} />
  );
}

export const Route = createFileRoute("/portal/requests/$id")({
  staticData: { title: loaderTitle },
  loader: async ({ context: { queryClient }, params: { id } }) => {
    const [request] = await Promise.all([
      ensureQuery(queryClient, getGetMyRequestSuspenseQueryOptions(id)),
      ensureQuery(queryClient, memberStatus()),
      ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
    ]);
    return { title: request.label };
  },
  pendingMs: portalPendingMs,
  pendingComponent: () => <PagePending label="Loading the Request" shape="hero" />,
  errorComponent: RequestProblem,
  component: Request,
});

function Request() {
  const { id } = Route.useParams();
  const { data, refetch } = useSuspenseQuery(getGetMyRequestSuspenseQueryOptions(id));
  return <RequestPage request={data} reread={refetch} />;
}
