import { createFileRoute, notFound } from "@tanstack/react-router";

import { getListNodesSuspenseQueryOptions } from "../../../../api/gen/query/nodes/nodes";
import { getGetNodeRelaySuspenseQueryOptions } from "../../../../api/gen/query/relaying/relaying";
import { ensureQuery, freshQuery } from "../../../../api/query-client";
import { RelaySection } from "../../../../relay/relay-section";
import { sectionOf } from "../../../../shell/node-sections";
import { Skeleton } from "../../../../ui/skeleton";
import { nodeOf, useNode } from "../-node";
import { NodeProblem } from "../-node-problem";

const section = sectionOf("relay");

export const Route = createFileRoute("/_app/nodes/$nodeId/relay")({
  staticData: { title: section.label },
  loader: async ({ context: { queryClient }, params: { nodeId } }) => {
    const { nodes } = await ensureQuery(queryClient, getListNodesSuspenseQueryOptions());
    if (section.shows?.(nodeOf(nodes, nodeId), nodes) === false) {
      // oxlint-disable-next-line typescript/only-throw-error -- the router renders its own notFound() as the not-found page
      throw notFound();
    }
    await freshQuery(queryClient, getGetNodeRelaySuspenseQueryOptions(nodeId));
  },
  pendingComponent: () => <Skeleton label="Loading the relay" shape="table" lines={2} />,
  errorComponent: NodeProblem,
  component: function Relay() {
    return <RelaySection node={useNode(Route.useParams().nodeId)} />;
  },
});
