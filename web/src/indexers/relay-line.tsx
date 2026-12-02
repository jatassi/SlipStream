import { useQuery } from "@tanstack/react-query";

import type { IndexersIndexer, NodesTopology } from "../api/gen/model";
import { getGetTopologyQueryKey, getTopology } from "../api/gen/query/nodes/nodes";
import { SignalLine } from "../ui/signal-line";

const nameOf = (topology: NodesTopology, id: string): string => {
  const node = topology.nodes.find((each) => each.id === id);
  if (node === undefined) {
    throw new Error(`topology has no Node ${id}`);
  }
  return node.name;
};

/**
 * An Indexer that signs in can't fail over, so while its Node reaches the
 * Controller only through the Relay Node, a relay outage stops its searches.
 */
export function RelayLine({ indexer }: { indexer: IndexersIndexer }) {
  const topology = useQuery({
    queryKey: getGetTopologyQueryKey(),
    queryFn: ({ signal }) => getTopology({ signal }),
    enabled: indexer.signsIn,
  }).data;
  const via = topology?.links.find(({ b }) => b === indexer.homeNodeId)?.via;
  if (!indexer.signsIn || topology === undefined || via === undefined) {
    return null;
  }
  const node = nameOf(topology, indexer.homeNodeId);
  const relay = nameOf(topology, via);
  return (
    <SignalLine tone="warn">
      {`${node} connects to the Controller only through ${relay}. While ${relay} is offline, SlipStream can't search ${indexer.name}.`}
    </SignalLine>
  );
}
