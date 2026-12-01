import type { IconSvgElement } from "@hugeicons/react";
import { Button as KitButton, type ButtonProps as KitButtonProps, StatusMark } from "@jatassi/kit";
import type { ReactNode } from "react";

import { Icon } from "./icon";
import { Spinner } from "./spinner";

export type ButtonLook = "default" | "primary" | "ghost" | "fail" | "on-fail" | "warn";
export type ButtonSize = "default" | "small";

const variants = {
  default: "secondary",
  primary: "ink",
  ghost: "ghost",
  fail: "danger",
  "on-fail": "danger-solid",
  warn: "secondary",
} as const satisfies Record<ButtonLook, KitButtonProps["variant"]>;

function leadOf(look: ButtonLook, busy: boolean, icon: IconSvgElement | undefined): ReactNode {
  if (busy) {
    return <Spinner />;
  }
  if (icon !== undefined) {
    return <Icon icon={icon} className="size-4" />;
  }
  return look === "warn" ? <StatusMark status="warn" size={14} /> : undefined;
}

/** A button rendered as a link keeps the button role, which UI SDK's Button leaves off. */
const buttonRole = (nativeButton: boolean) => (nativeButton ? {} : ({ role: "button" } as const));

export function Button({
  look = "default",
  size = "default",
  icon,
  busy = false,
  disabled = false,
  nativeButton = true,
  children,
  ...props
}: Omit<
  KitButtonProps,
  "variant" | "size" | "icon" | "lead" | "pendingLabel" | "morphKey" | "focusableWhenDisabled"
> & {
  look?: ButtonLook;
  size?: ButtonSize;
  icon?: IconSvgElement | undefined;
  busy?: boolean;
  /** False when render gives an element other than a button, such as a link. */
  nativeButton?: boolean;
  children: ReactNode;
}) {
  const lead = leadOf(look, busy, icon);
  return (
    <KitButton
      {...props}
      {...buttonRole(nativeButton)}
      variant={variants[look]}
      size={size === "small" ? "sm" : "md"}
      {...(lead !== undefined && { lead })}
      disabled={disabled || busy}
      focusableWhenDisabled={busy}
      aria-busy={busy || undefined}
    >
      {children}
    </KitButton>
  );
}
