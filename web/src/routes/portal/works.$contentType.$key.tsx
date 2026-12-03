import { createFileRoute } from "@tanstack/react-router";

import { getGetMemberWorkSuspenseQueryOptions } from "../../api/gen/query/requests/requests";
import { ensureQuery } from "../../api/query-client";
import { Page, PagePending } from "../../shell/page";
import { loaderTitle } from "../../shell/titles";
import { Skeleton } from "../../ui/skeleton";

export const Route = createFileRoute("/portal/works/$contentType/$key")({
  staticData: { title: loaderTitle },
  // Reading a Work outside the library spends one of the Member's searches,
  // so pointing at a link doesn't read it.
  preload: false,
  loader: async ({ context, params: { contentType, key } }) => {
    const work = await ensureQuery(
      context.queryClient,
      getGetMemberWorkSuspenseQueryOptions(contentType, key),
    );
    return { title: work.label };
  },
  pendingComponent: () => <PagePending label="Loading the page" shape="hero" />,
  component: () => (
    <Page>
      <Skeleton label="Loading the page" shape="hero" />
    </Page>
  ),
});
