import { type Status, StatusMark } from "@jatassi/kit";
import type { ReactNode } from "react";

import type { Signal } from "./signal-chip";

export type SignalLineProps = {
  readonly tone: Signal;
  /**
   * The line reports what the person just did, so a screen reader reads it as
   * it appears: an alert for a failure, a status for a warning or a pass.
   */
  readonly announce?: true;
  /** One or two sentences. A link inside, such as the Movies Library, is fine. */
  readonly children: ReactNode;
};

type Look = { readonly status: Status; readonly role: "alert" | "status" };

const looks: { readonly [S in Signal]: Look } = {
  fail: { status: "bad", role: "alert" },
  warn: { status: "warn", role: "status" },
  ok: { status: "ok", role: "status" },
};

/** One sentence led by its signal's mark: the outcome of what was just done, beside the control. */
export function SignalLine({ tone, announce, children }: SignalLineProps) {
  const look = looks[tone];
  return (
    <p role={announce && look.role} className="flex items-start gap-1.5 text-pretty text-text">
      <span className="mt-[0.15em] flex shrink-0">
        <StatusMark status={look.status} size={16} />
      </span>
      <span className="min-w-0">{children}</span>
    </p>
  );
}
