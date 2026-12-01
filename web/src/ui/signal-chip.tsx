import type { ReactNode } from "react";

import { Icon, type IconName } from "./icon";

export type Signal = "fail" | "warn" | "ok";

export const signals: { readonly [S in Signal]: { icon: IconName; className: string } } = {
  fail: { icon: "blocked", className: "bg-bad-solid text-on-bad" },
  warn: { icon: "alert", className: "bg-run text-on-ink" },
  ok: { icon: "check", className: "bg-ok text-on-ink" },
};

export function SignalChip({ kind, children }: { kind: Signal; children: ReactNode }) {
  const { icon, className } = signals[kind];
  return (
    <span
      className={`inline-flex h-6 shrink-0 items-center gap-1 rounded-pill px-2 text-chip font-title whitespace-nowrap ${className}`}
    >
      <Icon icon={icon} className="size-3.5 shrink-0" />
      {children}
    </span>
  );
}
