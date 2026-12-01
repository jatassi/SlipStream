/** On, off, or mixed when some of what the switch covers is on. */
export type SwitchChecked = boolean | "mixed";

/** The track and knob, drawn to match the kit's switch. */
const switchTrack =
  "flex h-5 w-8.5 shrink-0 items-center rounded-pill bg-switch-off p-0.5 transition-[background-color] duration-(--t-state) ease-kit data-checked:bg-ink data-mixed:bg-ink/55 motion-reduce:transition-none";

const switchKnob =
  "size-4 rounded-pill bg-panel shadow-[0_1px_2px_var(--line-float)] data-checked:bg-on-ink transition-[translate] duration-280 ease-kit data-checked:translate-x-3.5 data-mixed:translate-x-1.75 motion-reduce:transition-none";

// aria-checked is allowed on the switch alone, so the knob takes only the look.
const mixedKnob = (checked: SwitchChecked) =>
  checked === "mixed" ? ({ "data-mixed": "" } as const) : {};

/**
 * The switch for rows a page draws by the hundred. It looks like
 * SwitchControl and is a native button, because a kit control in every
 * row is what made long lists slow to scroll.
 */
export function RowSwitch({
  label,
  checked,
  onCheckedChange,
  disabled = false,
}: {
  label: string;
  checked: SwitchChecked;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
}) {
  const on = checked === true ? { "data-checked": "" } : {};
  const mixed =
    checked === "mixed" ? ({ "aria-checked": "mixed", ...mixedKnob(checked) } as const) : {};
  return (
    <button
      type="button"
      role="switch"
      aria-label={label}
      aria-checked={checked === true}
      disabled={disabled}
      onClick={() => {
        onCheckedChange(checked !== true);
      }}
      {...on}
      {...mixed}
      className={`${switchTrack} disabled:opacity-40`}
    >
      <span {...on} {...mixedKnob(checked)} className={switchKnob} />
    </button>
  );
}
