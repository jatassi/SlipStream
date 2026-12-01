import { Meter as BaseMeter } from "@base-ui/react/meter";

import type { AlertTone } from "./count";

const indicators: { readonly [T in AlertTone | "plain"]: string } = {
  plain: "bg-muted",
  warn: "bg-run",
  fail: "bg-bad",
};

// Base UI appends a hidden "x" to the meter's children, as it does to a
// progress bar's (see progress.tsx).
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
  const track = (
    <BaseMeter.Track className="h-1 overflow-hidden rounded-pill bg-btn2">
      <BaseMeter.Indicator className={`rounded-pill ${indicators[tone ?? "plain"]}`} />
    </BaseMeter.Track>
  );
  return (
    <BaseMeter.Root
      value={value}
      max={max}
      aria-label={label}
      className="w-full"
      render={(props) => <div {...props}>{track}</div>}
    />
  );
}
