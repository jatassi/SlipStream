import { Collapsible, CollapsiblePanel, CollapsibleTrigger } from "@jatassi/kit";
import type { ReactNode } from "react";
import { PlainTime } from "./relative-time";
import { useShell } from "./shell-context";
import { SignalChip } from "./signal-chip";

export const signalLook = {
  fail: { row: "text-text", dim: "text-muted" },
  warn: {
    row: "text-text ring-1 ring-line ring-inset",
    dim: "text-muted",
  },
} as const;

export function SignalRow({
  signal,
  chip,
  subject,
  verdict,
  at,
  timeLead,
  children,
}: {
  signal: keyof typeof signalLook;
  chip: string;
  subject: string;
  verdict: string;
  /** The instant the row's time names, read as a clock time. */
  at?: string;
  /** A word before the time, such as "since". */
  timeLead?: string;
  children: ReactNode;
}) {
  const look = signalLook[signal];
  const phone = useShell() === "phone";
  return (
    <Collapsible className={`rounded-card ${look.row}`}>
      <CollapsibleTrigger className="rounded-card py-3 text-body font-body">
        <span
          className={`grid w-full items-center gap-x-3 gap-y-1 ${
            phone
              ? "grid-cols-[auto_minmax(0,1fr)] [grid-template-areas:'chip_time'_'subject_subject'_'verdict_verdict']"
              : "grid-cols-[auto_minmax(0,1fr)_minmax(0,2fr)_auto] [grid-template-areas:'chip_subject_verdict_time']"
          }`}
        >
          <span className="flex justify-self-start [grid-area:chip]">
            <SignalChip kind={signal}>{chip}</SignalChip>
          </span>
          <span className="truncate font-title [grid-area:subject]">{subject}</span>
          <span className={`line-clamp-2 [grid-area:verdict] ${look.dim}`}>{verdict}</span>
          <span className={`justify-self-end whitespace-nowrap [grid-area:time] ${look.dim}`}>
            {at !== undefined && timeLead !== undefined && `${timeLead} `}
            {at !== undefined && <PlainTime at={at} form="clock" data />}
          </span>
        </span>
      </CollapsibleTrigger>
      <CollapsiblePanel className="px-4 pb-4">{children}</CollapsiblePanel>
    </Collapsible>
  );
}
