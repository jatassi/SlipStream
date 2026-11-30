import { Field, Select as KitSelect } from "@jatassi/kit";
import type { ReactNode } from "react";

/** An option's leading mark is hidden from assistive tech, so its label says what the mark shows. */
export type SelectOption<V extends string> = { value: V; label: string; leading?: ReactNode };

/** The kit's select: a popover on desktop and a bottom sheet on a small touch screen. */
export function Select<V extends string>({
  label,
  options,
  value,
  disabled = false,
  onValueChange,
}: {
  label: string;
  options: readonly SelectOption<V>[];
  value: V;
  disabled?: boolean;
  onValueChange: (value: V) => void;
}) {
  return (
    <Field label={label} disabled={disabled}>
      <KitSelect<V> options={options} value={value} onValueChange={onValueChange} />
    </Field>
  );
}
