import type { TrashMark, TrashStatus } from "../api/gen/model";
import { Button } from "../ui/button";
import { useClock } from "../ui/clock";
import { Data } from "../ui/data";
import { Details } from "../ui/details";
import { Fact, Facts } from "../ui/facts";
import { PlainTime, RelativeTime } from "../ui/relative-time";
import { whenWords } from "../ui/time-words";
import { leadOf } from "./words";

/** The section's one sentence and the one action it leads to. */
export function TrashLead({
  status,
  typeName,
  onReview,
  onAdd,
}: {
  status: TrashStatus;
  typeName: (id: string) => string;
  onReview: () => void;
  onAdd: (type?: string) => void;
}) {
  const clock = useClock();
  const lead = leadOf(status, typeName, (at) => whenWords(at, "asOf", clock));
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
    </div>
  );
}

/** The commit SlipStream follows, its last check, and each tracked thing's trash_id. */
export function TrashMachinery({
  status,
  marks,
  nameOf,
}: {
  status: TrashStatus;
  marks: readonly TrashMark[];
  nameOf: (mark: TrashMark) => string;
}) {
  return (
    <Details>
      <Facts look="inline">
        <Fact label="Commit">
          {status.commit === "" ? "None yet" : <Data>{status.commit}</Data>}
        </Fact>
        {status.date !== null && (
          <Fact label="Commit date">
            <PlainTime at={status.date} form="clock" />
          </Fact>
        )}
        <Fact label="Last check">
          {status.checkedAt === null ? (
            "Not yet"
          ) : (
            <RelativeTime at={status.checkedAt} form="age" />
          )}
        </Fact>
        {marks.map((mark) => (
          <Fact key={mark.id} label={nameOf(mark)}>
            <Data>{mark.trashId}</Data>
          </Fact>
        ))}
      </Facts>
    </Details>
  );
}
