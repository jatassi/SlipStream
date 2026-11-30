import { Alert02Icon, CancelCircleIcon, CheckmarkCircle02Icon } from "@hugeicons/core-free-icons";
import type { IconSvgElement } from "@hugeicons/react";
import type { ReactNode } from "react";

import { Icon } from "./icon";

export type Signal = "fail" | "warn" | "ok";

export const signals: { readonly [S in Signal]: { icon: IconSvgElement; className: string } } = {
  fail: { icon: CancelCircleIcon, className: "bg-bad-solid text-on-bad" },
  warn: { icon: Alert02Icon, className: "bg-run text-on-ink" },
  ok: { icon: CheckmarkCircle02Icon, className: "bg-ok text-on-ink" },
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
