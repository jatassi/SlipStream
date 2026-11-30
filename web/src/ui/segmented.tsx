import { Radio } from "@base-ui/react/radio";
import { RadioGroup } from "@base-ui/react/radio-group";

import { scrollFadeLook, useScrollFade } from "./scroll-fade";
import { useShell } from "./shell-context";

export type SegmentedOption<V extends string> = { value: V; label: string; count?: number };

export const segmentedTracks = {
  desktop: "inline-flex gap-0.5 rounded-pill bg-btn2 p-0.5 ring-1 ring-line ring-inset",
  phone:
    "grid w-full auto-cols-[minmax(max-content,1fr)] grid-flow-col gap-0.5 overflow-x-auto rounded-pill bg-btn2 p-0.5 ring-1 ring-line ring-inset",
} as const;

export const segmentedOption =
  "inline-flex h-7 cursor-default items-center justify-center gap-1.5 rounded-pill px-3 text-body font-strong whitespace-nowrap text-muted transition-[background-color,color] duration-(--t-state) ease-kit select-none in-data-[density=touch]:h-11 in-data-[density=touch]:text-body in-data-[density=touch]:font-strong motion-reduce:transition-none";

export function SegmentCount({ count }: { count: number }) {
  return <span className="text-muted tabular-nums">{count}</span>;
}

export function Segmented<V extends string>({
  label,
  options,
  value,
  disabled = false,
  onValueChange,
}: {
  label: string;
  options: readonly SegmentedOption<V>[];
  value: V;
  disabled?: boolean;
  onValueChange: (value: V) => void;
}) {
  const { ref, fade } = useScrollFade();
  return (
    <RadioGroup
      ref={ref}
      data-fade={fade}
      aria-label={label}
      value={value}
      disabled={disabled}
      onValueChange={(next) => {
        onValueChange(next);
      }}
      className={`${segmentedTracks[useShell()]} ${scrollFadeLook} data-disabled:opacity-40`}
    >
      {options.map((option) => (
        <Radio.Root
          key={option.value}
          value={option.value}
          className={`${segmentedOption} data-checked:bg-btn2h data-checked:text-text data-checked:shadow-[0_1px_3px_rgba(0,0,0,.28)]`}
        >
          {option.label}
          {option.count === undefined ? null : <SegmentCount count={option.count} />}
        </Radio.Root>
      ))}
    </RadioGroup>
  );
}
