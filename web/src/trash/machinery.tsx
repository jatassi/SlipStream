import type { TrashMark, TrashStatus } from "../api/gen/model";
import { Data } from "../ui/data";
import { Details } from "../ui/details";
import { Fact, Facts } from "../ui/facts";
import { PlainTime, RelativeTime } from "../ui/relative-time";
import { Term } from "../ui/term";

/** A tracked thing's trash_id, and a Target's score set. */
function MarkFact({ mark, name }: { mark: TrashMark; name: string }) {
  return (
    <Fact label={name}>
      <Data>{mark.trashId}</Data>
      {mark.scoreSet !== undefined && (
        <>
          {" · "}
          <Term id="score set" /> <Data>{mark.scoreSet}</Data>
        </>
      )}
    </Fact>
  );
}

/** The commit SlipStream follows, its last check, and each tracked thing's trash_id and score set. */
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
          <MarkFact key={mark.id} mark={mark} name={nameOf(mark)} />
        ))}
      </Facts>
    </Details>
  );
}
