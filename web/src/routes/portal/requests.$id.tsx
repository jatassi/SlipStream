import { createFileRoute } from "@tanstack/react-router";

import { getGetMyRequestSuspenseQueryOptions } from "../../api/gen/query/requests/requests";
import { ensureQuery } from "../../api/query-client";
import { Page, PagePending } from "../../shell/page";
import { loaderTitle } from "../../shell/titles";
import { Skeleton } from "../../ui/skeleton";

export const Route = createFileRoute("/portal/requests/$id")({
  staticData: { title: loaderTitle },
  loader: async ({ context, params: { id } }) => {
    const request = await ensureQuery(context.queryClient, getGetMyRequestSuspenseQueryOptions(id));
    return { title: request.label };
  },
  pendingComponent: () => <PagePending label="Loading the Request" shape="facts" />,
  component: () => (
    <Page>
      <Skeleton label="Loading the Request" shape="facts" />
    </Page>
  ),
});
