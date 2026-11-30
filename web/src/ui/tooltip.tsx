import { Tooltip as KitTooltip } from "@jatassi/kit";
import { type ReactElement, cloneElement } from "react";

import { type AlertTone, dotOf, dotWord } from "./count";
import { Kbd, type Shortcut } from "./kbd";

export type TooltipProps = {
  label: string;
  count?: number;
  alert?: AlertTone;
  side?: "top" | "right" | "bottom" | "left";
  /** The trigger's accessible name when it differs from the tooltip's words. */
  name?: string;
  /** The key that does the same, shown after the words. */
  shortcut?: Shortcut;
  children: ReactElement<{ "aria-label"?: string }>;
};

// The kit's tooltip is visual only, so the trigger carries the same words as its name.
export function Tooltip({
  label,
  count,
  alert,
  side = "top",
  name: given,
  shortcut,
  children,
}: TooltipProps) {
  const name =
    given ??
    [label, count, alert === undefined ? undefined : dotWord(alert)]
      .filter((part) => part !== undefined)
      .join(", ");
  return (
    <KitTooltip
      side={side}
      content={
        <span className="flex items-center gap-2">
          <span>{label}</span>
          {count !== undefined && <span className="text-muted tabular-nums">{count}</span>}
          {alert !== undefined && dotOf(alert)}
          {shortcut !== undefined && <Kbd shortcut={shortcut} />}
        </span>
      }
    >
      {cloneElement(children, { "aria-label": name })}
    </KitTooltip>
  );
}
