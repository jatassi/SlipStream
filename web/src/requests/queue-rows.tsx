import { Link } from "@tanstack/react-router";

import type { RequestsAdminRequest, WorksContentType } from "../api/gen/model";
import { Artwork } from "../ui/artwork";
import { Checkbox } from "../ui/checkbox";
import { List, ListRow } from "../ui/list";
import { PlainTime } from "../ui/relative-time";
import { SignalLine } from "../ui/signal-line";
import { type Status, StatusMark } from "../ui/status-mark";
import { askerWords, progressWords, stageWords, warningWords } from "./words";

/** The picks a row's checkbox reads and toggles. */
export type RowPicks = {
  readonly has: (id: string) => boolean;
  readonly toggle: (id: string, range: boolean) => void;
};

const stageMarks: { readonly [S in RequestsAdminRequest["stage"]]: Status } = {
  pending: "wait",
  approved: "wait",
  searching: "run",
  downloading: "run",
  processing: "run",
  available: "ok",
  denied: "wait",
};

/** The stage on its mark, led by Delayed. A failed download stops searching, so a Delayed row with one doesn't read Searching. */
function Stage({ row }: { row: RequestsAdminRequest }) {
  const stopped = row.stage === "searching" && row.delayedWhy.includes("failed");
  const stage = stopped
    ? []
    : [[stageWords[row.stage], progressWords(row)].filter(Boolean).join(" ")];
  return (
    <span className="flex items-center gap-2 tabular-nums">
      <StatusMark status={row.delayed ? "warn" : stageMarks[row.stage]} shape="dot" />
      {[...(row.delayed ? ["Delayed"] : []), ...stage].join(" · ")}
    </span>
  );
}

function Title({ row, onOpen }: { row: RequestsAdminRequest; onOpen: (id: string) => void }) {
  if (row.stage === "pending") {
    return (
      <button
        type="button"
        className="rounded-field text-left hover:underline"
        onClick={() => {
          onOpen(row.id);
        }}
      >
        {row.label}
      </button>
    );
  }
  return row.workId === null ? (
    row.label
  ) : (
    <Link
      to="/works/$workId"
      params={{ workId: row.workId }}
      className="rounded-field hover:underline"
    >
      {row.label}
    </Link>
  );
}

function Notes({ row, warnings }: { row: RequestsAdminRequest; warnings: readonly string[] }) {
  if (row.note === undefined && warnings.length === 0) {
    return null;
  }
  return (
    <span className="flex flex-col gap-1 pt-1 text-small">
      {row.note !== undefined && <span className="text-muted">{`"${row.note}"`}</span>}
      {warnings.map((warning) => (
        <SignalLine key={warning} tone="warn">
          {warning}
        </SignalLine>
      ))}
    </span>
  );
}

/**
 * The queue's rows: a pick, the poster, the title (which opens the
 * approval sheet on Pending and the Work page elsewhere), what was asked
 * for and by whom, the note, the age, the stage and what needs a look.
 */
export function QueueRows({
  rows,
  types,
  picks,
  delayedAfter,
  onOpen,
}: {
  rows: readonly RequestsAdminRequest[];
  types: readonly WorksContentType[];
  picks: RowPicks;
  /** "Mark a Request Delayed after", in seconds. */
  delayedAfter: number;
  onOpen: (id: string) => void;
}) {
  return (
    <List label="Requests">
      {rows.map((row) => {
        const type = types.find(({ id }) => id === row.contentType);
        return (
          <ListRow
            key={row.id}
            leading={
              <>
                <Checkbox
                  label={`Select ${row.label}`}
                  hideLabel
                  checked={picks.has(row.id)}
                  onCheckedChange={(_, by) => {
                    picks.toggle(row.id, by.shiftKey);
                  }}
                />
                <Artwork use="poster" size="row" url={row.poster ?? undefined} />
              </>
            }
            title={<Title row={row} onOpen={onOpen} />}
            meta={
              <>
                {askerWords(row, type)} · <PlainTime at={row.madeAt} form="age" />
              </>
            }
            detail={<Notes row={row} warnings={warningWords(row, type, delayedAfter)} />}
            trailing={<Stage row={row} />}
          />
        );
      })}
    </List>
  );
}
