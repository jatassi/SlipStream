import { Meter as KitMeter } from "@jatassi/kit";

import type { AlertTone } from "./count";

/** The kit's meter. Its label names it for assistive tech only, and an alert tone turns the fill amber. */
export function Meter({
  label,
  value,
  max = 100,
  tone,
}: {
  label: string;
  value: number;
  max?: number;
  tone?: AlertTone | undefined;
}) {
  return (
    <span className="block w-full">
      <KitMeter
        value={value}
        max={max}
        label={<span className="sr-only">{label}</span>}
        warnAt={tone === undefined ? Infinity : 0}
      />
    </span>
  );
}
