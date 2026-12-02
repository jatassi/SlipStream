import { Checkbox as KitCheckbox } from "@jatassi/kit";

/** How the change was made: shift held means a range, as a list reads it. */
export type CheckedBy = { readonly shiftKey: boolean };

/** Its own label, or the id of the text beside it that names it, as a row's facts name its tick. */
type Naming =
  | {
      label: string;
      /** The label names it for assistive tech only, as in a list's pick column. */
      hideLabel?: boolean;
      labelledBy?: never;
    }
  | { labelledBy: string; label?: never; hideLabel?: never };

export function Checkbox({
  label,
  hideLabel = false,
  labelledBy,
  checked,
  indeterminate = false,
  onCheckedChange,
  disabled = false,
  size = "md",
}: Naming & {
  checked: boolean;
  indeterminate?: boolean;
  onCheckedChange: (checked: boolean, by: CheckedBy) => void;
  disabled?: boolean;
  /** `lg` is a whole pointer target on its own, for a tick with no label beside it laid over a card. */
  size?: "md" | "lg";
}) {
  const naming: { "aria-label"?: string; "aria-labelledby"?: string } =
    labelledBy === undefined
      ? hideLabel
        ? { "aria-label": label }
        : {}
      : { "aria-labelledby": labelledBy };
  return (
    <KitCheckbox
      {...naming}
      checked={indeterminate ? "indeterminate" : checked}
      onCheckedChange={(next: unknown, { event }: { event?: Event | undefined }) => {
        onCheckedChange(next === true, { shiftKey: event instanceof MouseEvent && event.shiftKey });
      }}
      disabled={disabled}
      size={size}
    >
      {hideLabel ? undefined : label}
    </KitCheckbox>
  );
}
