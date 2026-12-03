import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

import { ListMyRequestsQueryParams } from "../../api/gen/zod/requests/requests.zod";
import { Page } from "../../shell/page";
import { Skeleton } from "../../ui/skeleton";

const { scope, view, sort } = ListMyRequestsQueryParams.shape;

export const Route = createFileRoute("/portal/requests/")({
  staticData: { title: "Requests" },
  validateSearch: z.object({
    scope: scope.unwrap().optional().catch(undefined),
    view: view.unwrap().optional().catch(undefined),
    sort: sort.unwrap().optional().catch(undefined),
  }),
  component: () => (
    <Page>
      <Skeleton label="Loading your Requests" shape="rows" lines={2} />
    </Page>
  ),
});
