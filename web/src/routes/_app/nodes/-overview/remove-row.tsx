import type { NodesNode } from "../../../../api/gen/model";
import { useGetRoleBoardSuspense } from "../../../../api/gen/query/nodes/nodes";
import { Button } from "../../../../ui/button";
import { Section } from "../../../../ui/section";
import type { Acting } from "../-manage/dialogs";
import { chooseWords, controllerStays } from "../-manage/remove";

/** The danger row: Remove for a Worker, and why the Controller stays. */
export function RemoveRow({ node, act }: { node: NodesNode; act: (acting: Acting) => void }) {
  const seat = useGetRoleBoardSuspense().data.nodes.find(({ id }) => id === node.id);
  if (node.self) {
    return (
      <Section title="Remove">
        <div className="flex flex-col items-start gap-3">
          <p className="max-w-[640px] text-muted">
            {controllerStays(node.name, seat?.hasLiveWorker ?? false)}
          </p>
          {seat?.hasLiveWorker === true && (
            <Button
              onClick={() => {
                act({ kind: "handover", nodeId: node.id });
              }}
            >
              {chooseWords}
            </Button>
          )}
        </div>
      </Section>
    );
  }
  return (
    <Section title="Remove">
      <div className="flex flex-col items-start gap-3">
        <p className="max-w-[640px] text-muted">
          {node.name} comes off the Nodes list and stops working with this Controller. Its files
          stay on it.
        </p>
        <Button
          look="fail"
          onClick={() => {
            act({ kind: "remove", nodeId: node.id });
          }}
        >
          Remove {node.name}
        </Button>
      </div>
    </Section>
  );
}
