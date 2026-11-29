import { useQuery } from "@tanstack/react-query";

import { isProblem } from "../../../../api/errors";
import type { NodesNode } from "../../../../api/gen/model";
import { getGetNodeSystemQueryKey, getNodeSystem } from "../../../../api/gen/query/system/system";
import { Empty } from "../../../../ui/empty";
import { Section } from "../../../../ui/section";
import { Skeleton } from "../../../../ui/skeleton";
import { SystemFacts } from "../-facts";

/** The Node's own report, which a Worker gives only while it is online. */
export function System({ node }: { node: NodesNode }) {
  const system = useQuery({
    queryKey: getGetNodeSystemQueryKey(node.id),
    queryFn: ({ signal }) => getNodeSystem(node.id, { signal }),
  });
  if (system.isPending) {
    return <Skeleton label="Loading the Node's system" shape="facts" />;
  }
  if (system.isError) {
    const failure: unknown = system.error;
    if (isProblem(failure, "node_offline")) {
      return (
        <Section title="System">
          <Empty look="sheet">
            {node.name} is offline. Its version and listeners show again when it reconnects.
          </Empty>
        </Section>
      );
    }
    if (isProblem(failure, "node_mismatched")) {
      return (
        <Section title="System">
          <Empty look="sheet">
            {node.name} runs another version of SlipStream. Its listeners show again once it runs
            the Controller&apos;s version.
          </Empty>
        </Section>
      );
    }
    throw failure;
  }
  return <SystemFacts nodeId={node.id} data={system.data} />;
}
