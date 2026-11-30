import { Segmented as KitSegmented } from "@jatassi/kit";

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
  const phone = useShell() === "phone";
  return (
    <div
      ref={ref}
      data-fade={fade}
      className={phone ? `w-full overflow-x-auto ${scrollFadeLook}` : "inline-flex"}
    >
      <KitSegmented<V>
        aria-label={label}
        value={value}
        disabled={disabled}
        onValueChange={onValueChange}
        options={options.map((option) => ({
          value: option.value,
          label:
            option.count === undefined ? (
              option.label
            ) : (
              <span className="inline-flex items-center gap-1.5">
                {option.label}
                <SegmentCount count={option.count} />
              </span>
            ),
        }))}
      />
    </div>
  );
}
