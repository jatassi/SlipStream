import { useState } from "react";

import { useListNodesSuspense } from "../api/gen/query/nodes/nodes";
import { Button } from "../ui/button";
import { Dialog } from "../ui/dialog";
import { RadioGroup } from "../ui/radio";
import { useShell } from "../ui/shell-context";
import { HandoverDialog } from "./dialog";
import { pickerWords } from "./words";

/** The Controller's entry: pick a connected Worker, then that Worker's dialog. */
export function HandoverTargetPicker({ onClose }: { onClose: () => void }) {
  const workers = useListNodesSuspense().data.nodes.filter(
    ({ self, standing }) => !self && standing === "in-step",
  );
  const [picked, setPicked] = useState(workers[0]?.id ?? "");
  const [chosen, setChosen] = useState<string>();
  const stacked = useShell() === "phone";
  if (chosen !== undefined) {
    return <HandoverDialog nodeId={chosen} onClose={onClose} />;
  }
  return (
    <Dialog
      title={pickerWords.title}
      open
      onOpenChange={(open) => {
        if (!open) {
          onClose();
        }
      }}
    >
      <RadioGroup
        label={pickerWords.label}
        options={workers.map(({ id, name }) => ({ value: id, label: name }))}
        value={picked}
        onValueChange={setPicked}
      />
      <div className={`mt-6 flex gap-2 ${stacked ? "flex-col-reverse" : "justify-end"}`}>
        <Button onClick={onClose}>Cancel</Button>
        <Button
          look="primary"
          disabled={picked === ""}
          onClick={() => {
            setChosen(picked);
          }}
        >
          {pickerWords.confirm}
        </Button>
      </div>
    </Dialog>
  );
}

/** A Worker's own dialog, or the picker on the Controller. */
export function HandoverEntry({
  controller,
  nodeId,
  onClose,
}: {
  controller: boolean;
  nodeId: string;
  onClose: () => void;
}) {
  return controller ? (
    <HandoverTargetPicker onClose={onClose} />
  ) : (
    <HandoverDialog nodeId={nodeId} onClose={onClose} />
  );
}
