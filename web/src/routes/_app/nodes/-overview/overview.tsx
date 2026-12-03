import { useState } from "react";

import { HandoverRow } from "../../../../handover/row";
import { useListNodesSuspense } from "../../../../api/gen/query/nodes/nodes";
import { type Acting, NodeDialogs } from "../-manage/dialogs";
import { nodeOf } from "../-node";
import { NodeFacts } from "./facts";
import { RemoveRow } from "./remove-row";
import { StopRow } from "./stop-row";
import { System } from "./system";
import { UpdateRow } from "./update-row";

/** A Node's Overview: what it is and does, how it is reached, its version, its own report, changing the Controller, and Remove. */
export function Overview({ nodeId }: { nodeId: string }) {
  const { nodes } = useListNodesSuspense().data;
  const node = nodeOf(nodes, nodeId);
  const [acting, setActing] = useState<Acting>();
  return (
    <>
      <NodeFacts node={node} nodes={nodes} act={setActing} />
      <UpdateRow node={node} />
      <System node={node} />
      <StopRow node={node} />
      <HandoverRow
        node={node}
        onStart={() => {
          setActing({ kind: "handover", nodeId: node.id });
        }}
      />
      <RemoveRow node={node} act={setActing} />
      <NodeDialogs
        acting={acting}
        onClose={() => {
          setActing(undefined);
        }}
      />
    </>
  );
}
