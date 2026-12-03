import type { NodesNode } from "../api/gen/model";
import { useGetRoleBoardSuspense, useListNodesSuspense } from "../api/gen/query/nodes/nodes";
import { Button } from "../ui/button";
import { Section } from "../ui/section";
import { rowWords } from "./words";

/**
 * The Overview's way to change the Controller: on a Worker, make it the
 * Controller; on the Controller, pick a Worker while one is connected.
 */
export function HandoverRow({ node, onStart }: { node: NodesNode; onStart: () => void }) {
  const { nodes } = useListNodesSuspense().data;
  const seat = useGetRoleBoardSuspense().data.nodes.find(({ id }) => id === node.id);
  if (node.self && seat?.hasLiveWorker !== true) {
    return null;
  }
  const controller = nodes.find(({ self }) => self)?.name ?? "";
  return (
    <Section title="Controller">
      <div className="flex flex-col items-start gap-3">
        <p className="max-w-[640px] text-muted">
          {node.self
            ? rowWords.controller.text(node.name)
            : rowWords.worker.text(node.name, controller)}
        </p>
        <Button onClick={onStart}>
          {node.self ? rowWords.controller.action : rowWords.worker.action}
        </Button>
      </div>
    </Section>
  );
}
