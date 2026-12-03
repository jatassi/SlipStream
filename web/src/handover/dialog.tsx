import { Suspense, useState } from "react";

import { useGetHandoverPreviewSuspense } from "../api/gen/query/handover/handover";
import { useListNodesSuspense } from "../api/gen/query/nodes/nodes";
import { Button } from "../ui/button";
import { ownZone } from "../ui/clock";
import { Dialog } from "../ui/dialog";
import { useShell } from "../ui/shell-context";
import { Asks, Checked, Failure, Tells } from "./parts";
import { useStart } from "./start";
import { confirmWords, leadOf } from "./words";

function useWithout() {
  const [without, setWithout] = useState<ReadonlySet<string>>(new Set());
  const onWithout = (id: string, checked: boolean) => {
    setWithout((was) => {
      const next = new Set(was);
      if (checked) {
        next.add(id);
      } else {
        next.delete(id);
      }
      return next;
    });
  };
  return { without, onWithout };
}

function Body({ nodeId, onClose }: { nodeId: string; onClose: () => void }) {
  const { data: preview, refetch } = useGetHandoverPreviewSuspense(nodeId, {
    query: { staleTime: 0 },
  });
  const { without, onWithout } = useWithout();
  const [zone, setZone] = useState(ownZone);
  const { busy, failure, start } = useStart(nodeId, preview, refetch, onClose);
  const stacked = useShell() === "phone";
  const lead = leadOf(preview);
  const refused = lead.kind === "refused";
  const asked = preview.asks.map(({ nodeId: id }) => id);
  return (
    <>
      <div className="flex flex-col gap-4 text-muted">
        <p className="text-text">{lead.text}</p>
        <Asks preview={preview} without={without} onWithout={onWithout} />
        <Tells preview={preview} zone={zone} onZone={setZone} />
        <Checked preview={preview} />
        <Failure failure={failure} />
      </div>
      <div className={`mt-6 flex gap-2 ${stacked ? "flex-col-reverse" : "justify-end"}`}>
        <Button disabled={busy} onClick={onClose}>
          {refused ? "Close" : "Cancel"}
        </Button>
        {!refused && (
          <Button
            look="primary"
            busy={busy}
            disabled={!asked.every((id) => without.has(id))}
            onClick={() => void start(asked, preview.tells.timeZone ? zone : undefined)}
          >
            {confirmWords(preview.target)}
          </Button>
        )}
      </div>
    </>
  );
}

/**
 * Make a Worker the Controller. The preview leads with what happens, names
 * each Node the Admin continues without and what the change costs, and the
 * confirm starts the change, which re-confirms the Admin first.
 */
export function HandoverDialog({ nodeId, onClose }: { nodeId: string; onClose: () => void }) {
  const name = useListNodesSuspense().data.nodes.find(({ id }) => id === nodeId)?.name ?? "";
  return (
    <Dialog
      title={`${confirmWords(name)}?`}
      size={680}
      open
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
    >
      <Suspense fallback={<p className="text-muted">{`Checking ${name}…`}</p>}>
        <Body nodeId={nodeId} onClose={onClose} />
      </Suspense>
    </Dialog>
  );
}
