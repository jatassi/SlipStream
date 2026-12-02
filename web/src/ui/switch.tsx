import { Switch as KitSwitch } from "@jatassi/kit";

export function Switch({
  label,
  checked,
  onCheckedChange,
  disabled = false,
}: {
  label: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
}) {
  return (
    <KitSwitch
      checked={checked}
      onCheckedChange={(next: boolean) => {
        onCheckedChange(next);
      }}
      disabled={disabled}
    >
      {label}
    </KitSwitch>
  );
}

/**
 * The track and knob alone, for a row whose own label makes the whole row the
 * target, or that names itself with label.
 */
export function SwitchControl({
  label,
  checked,
  onCheckedChange,
  disabled = false,
}: {
  label?: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
}) {
  return (
    <KitSwitch
      aria-label={label}
      checked={checked}
      onCheckedChange={(next: boolean) => {
        onCheckedChange(next);
      }}
      disabled={disabled}
    />
  );
}
