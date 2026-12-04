import type { TrashStatus } from "../api/gen/model";
import { Button } from "../ui/button";
import { useClock } from "../ui/clock";
import { whenWords } from "../ui/time-words";
import { useCheckNow } from "./check-settings";
import { type Lead, leadOf } from "./words";

/** The section's lead for status, with its dates in words. */
export function useLead(status: TrashStatus, typeName: (id: string) => string): Lead {
  const clock = useClock();
  return leadOf(status, typeName, (at, form) => whenWords(at, form, clock));
}

/** The section's one sentence and the one action it leads to. */
export function TrashLead({
  lead,
  onReview,
  onAdd,
}: {
  lead: Lead;
  onReview: () => void;
  onAdd: (type?: string) => void;
}) {
  const check = useCheckNow();
  return (
    <div className="flex flex-col items-start gap-3">
      <p className="text-text">{lead.sentence}</p>
      {lead.action === "review" && (
        <Button look="primary" onClick={onReview}>
          Review the changes
        </Button>
      )}
      {lead.action === "add" && (
        <Button
          look="primary"
          onClick={() => {
            onAdd(lead.type);
          }}
        >
          Add a Target from TRaSH Guides
        </Button>
      )}
      {lead.action === "check" && (
        <>
          {check.failure}
          <Button busy={check.busy} onClick={check.run}>
            Check now
          </Button>
        </>
      )}
    </div>
  );
}
