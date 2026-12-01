import { Fragment } from "react";

import { Mark } from "../ui/state-mark";
import { statusMarks } from "../ui/state-marks";
import type { LibraryWork } from "./rows";
import { marksOf } from "./status";

/** For a Work of many Items, how far along it is, such as "12 of 40 episodes met". */
const tallyOf = (work: LibraryWork) =>
  work.type.items === "many"
    ? `${work.itemStatus.met ?? 0} of ${work.items} ${work.type.item.many.toLowerCase()} met`
    : undefined;

/**
 * A Work's status in its words and icons. Failed carries its count of failed
 * cells, such as "Failed 3". A tally follows its status as words that wrap,
 * so a narrow poster column keeps "Missing · 0 of 46 episodes met" inside it.
 */
export function WorkStatus({ work }: { work: LibraryWork }) {
  const status = work.status === undefined ? undefined : statusMarks[work.status];
  const tally = tallyOf(work);
  return (
    <span className="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-1">
      {marksOf(work).map((mark) => {
        const shown = (
          <Mark mark={mark} count={mark === statusMarks.failed ? work.cells.failed : undefined} />
        );
        return mark === status && tally !== undefined ? (
          <span key={mark.word} className="min-w-0 text-small text-muted *:align-top">
            {shown}
            {` · ${tally}`}
          </span>
        ) : (
          <Fragment key={mark.word}>{shown}</Fragment>
        );
      })}
    </span>
  );
}
