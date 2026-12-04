import { useSuspenseQuery } from "@tanstack/react-query";
import { createFileRoute } from "@tanstack/react-router";

import { getGetMemberWorkSuspenseQueryOptions } from "../../api/gen/query/requests/requests";
import { ensureQuery } from "../../api/query-client";
import { loadMyAccess } from "../../media-servers/access/portal";
import { WorkProblem } from "../../portal/work/problem";
import { WorkPage } from "../../portal/work/work-page";
import { PagePending } from "../../shell/page";
import { portalPendingMs } from "../../shell/portal/pending";
import { loaderTitle } from "../../shell/titles";

export const Route = createFileRoute("/portal/works/$contentType/$key")({
  staticData: { title: loaderTitle },
  // Reading a Work outside the library spends one of the Member's searches,
  // so pointing at a link doesn't read it.
  preload: false,
  loader: async ({ context, params: { contentType, key } }) => {
    const [work] = await Promise.all([
      ensureQuery(context.queryClient, getGetMemberWorkSuspenseQueryOptions(contentType, key)),
      loadMyAccess(context.queryClient),
    ]);
    return { title: work.label };
  },
  pendingMs: portalPendingMs,
  pendingComponent: () => <PagePending label="Loading the page" shape="hero" />,
  errorComponent: WorkProblem,
  component: Work,
});

function Work() {
  const { contentType, key } = Route.useParams();
  const work = useSuspenseQuery(getGetMemberWorkSuspenseQueryOptions(contentType, key)).data;
  return <WorkPage work={work} />;
}
