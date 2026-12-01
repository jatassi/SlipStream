import { Button as KitButton, type ButtonProps as KitButtonProps } from "@jatassi/kit";

import { Icon, type IconName } from "./icon";
import { Spinner } from "./spinner";

export function IconButton({
  icon,
  label,
  busy = false,
  disabled = false,
  className = "",
  ...props
}: Omit<
  KitButtonProps,
  | "variant"
  | "size"
  | "icon"
  | "lead"
  | "pendingLabel"
  | "morphKey"
  | "children"
  | "aria-label"
  | "focusableWhenDisabled"
> & {
  icon: IconName;
  label: string;
  /** A spinner takes the icon's place, and the button keeps its focus but can't be pressed. */
  busy?: boolean;
}) {
  return (
    <KitButton
      {...props}
      variant="ghost"
      lead={busy ? <Spinner /> : <Icon icon={icon} />}
      disabled={disabled || busy}
      focusableWhenDisabled={busy}
      aria-busy={busy || undefined}
      aria-label={label}
      className={`aspect-square justify-center px-0 ${className}`}
    />
  );
}
