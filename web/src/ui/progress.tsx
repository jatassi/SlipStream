import { Progress } from "@jatassi/kit";
import type { ReactNode } from "react";

import { Data } from "./data";

/** Live while the work moves, settled while it's paused or its numbers are an old sample. */
export type Motion = "live" | "settled";

/** A whole percent of done over total, floored so it reads 100 only when done. `empty` is the percent with nothing to do. */
export const percentOf = (done: number, total: number, empty: 0 | 100): number =>
  total === 0 ? empty : Math.floor((done / total) * 100);

/**
 * Work that is moving, as a 6px bar whichever its motion, so a pause never
 * shifts the row. A live bar is the kit's, which shimmers while it runs; a
 * settled one holds still.
 */
export function ProgressBar({
  label,
  value,
  motion,
  reading,
}: {
  label: string;
  /** null while the amount isn't known yet, which only a live bar shows. */
  value: number | null;
  motion: Motion;
  /** Words on the right above the bar, such as the percent and the time left. */
  reading?: string;
}) {
  if (motion === "live" || value === null) {
    return (
      <span className="block w-full">
        <Progress value={value} aria-label={label} {...(reading !== undefined && { reading })} />
      </span>
    );
  }
  const bar = (
    <div
      // oxlint-disable-next-line jsx-a11y/prefer-tag-over-role -- the settled bar matches the kit's live one, which a native progress can't
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={value}
      className="h-1.5 w-full overflow-hidden rounded-pill bg-btn2"
    >
      <div className="h-full rounded-pill bg-muted" style={{ width: `${value}%` }} />
    </div>
  );
  if (reading === undefined) {
    return bar;
  }
  return (
    <div className="flex w-full flex-col gap-1.5">
      <span className="self-end text-small text-muted">{reading}</span>
      {bar}
    </div>
  );
}

const spans = { cell: "max-w-60", line: "max-w-90", fill: "" } as const;

/**
 * A bar under its amount and a note: the amount on the left in the text tone, the
 * percent unless the caller names it, and the note on the right muted,
 * such as the pace, the time left or when it started. It is at most 240px
 * wide in a table cell and 360px in a line.
 */
export function ProgressCell({
  label,
  value,
  motion,
  amount,
  note,
  span = "cell",
}: {
  label: string;
  value: number;
  motion: Motion;
  amount?: ReactNode;
  note?: ReactNode;
  span?: keyof typeof spans;
}) {
  return (
    <span className={`flex w-full min-w-0 flex-col gap-1.5 ${spans[span]}`}>
      <span className="flex items-baseline justify-between gap-3 text-small text-muted">
        <span className="shrink-0 whitespace-nowrap text-text">
          {amount ?? <Data>{value}%</Data>}
        </span>
        {note !== undefined && <span className="min-w-0 truncate text-right">{note}</span>}
      </span>
      <ProgressBar label={label} value={value} motion={motion} />
    </span>
  );
}
