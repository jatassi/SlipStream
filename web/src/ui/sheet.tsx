import { Sheet as KitSheet, SheetClose, SheetContent, SheetTrigger } from "@jatassi/kit";
import type { ReactElement, ReactNode } from "react";

import { Icon, type IconName } from "./icon";
import { IconButton } from "./icon-button";
import { SwitchControl } from "./switch";

type Naming = { title: string; label?: never } | { label: string; title?: never };

export type SheetProps = Naming & {
  /**
   * Opens at its full height, for content that fills it, such as a list with
   * a bar under it or a dialog's task on a phone.
   */
  fill?: boolean;
  /** The sheet's own buttons, in its header at the top on both devices. */
  actions?: ReactNode;
  /** The sheet's action at its foot, under the content and outside its scroll. */
  foot?: ReactNode;
  description?: string;
  trigger?: ReactElement;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  children: ReactNode;
};

/** The words that name the drag handle on a phone sheet. */
export const handleLabel = "Resize";

const row =
  "flex min-h-11 w-full items-center gap-3 px-4 text-left text-body font-strong outline-none hover:bg-hover focus-visible:bg-hover";

export const tones = { default: "text-text", danger: "text-bad-text" } as const;

export type Tone = keyof typeof tones;

/** The kit's sheet: from the right edge on desktop, from the bottom on a phone. */
export function Sheet({
  fill = false,
  trigger,
  title,
  label,
  actions,
  foot,
  description,
  children,
  ...root
}: SheetProps) {
  return (
    <KitSheet {...root} {...(fill && { defaultSnapPoint: 1 })}>
      {trigger && <SheetTrigger render={trigger} />}
      <SheetContent
        title={title ?? <span className="sr-only">{label}</span>}
        handleLabel={handleLabel}
        description={description}
        actions={actions}
        foot={foot}
      >
        <div className={`flex flex-col gap-2 ${fill ? "min-h-full flex-1" : ""}`}>{children}</div>
      </SheetContent>
    </KitSheet>
  );
}

function RowIcon({ icon }: { icon: IconName | undefined }) {
  return icon ? (
    <Icon icon={icon} className="row-icon shrink-0" />
  ) : (
    <span aria-hidden="true" className="hidden size-4 shrink-0 group-has-[.row-icon]/rows:block" />
  );
}

export function SheetGroup({ children }: { children: ReactNode }) {
  return (
    <div className="group/rows flex flex-col divide-y divide-line overflow-hidden rounded-card bg-lift-content">
      {children}
    </div>
  );
}

export function SheetItem({
  icon,
  tone = "default",
  disabled = false,
  trailing,
  onClick,
  children,
}: {
  icon?: IconName | undefined;
  tone?: Tone | undefined;
  disabled?: boolean | undefined;
  trailing?: ReactNode;
  onClick: () => void;
  children: ReactNode;
}) {
  return (
    <SheetClose
      disabled={disabled}
      onClick={onClick}
      className={`${row} ${tones[tone]} disabled:opacity-40`}
    >
      <RowIcon icon={icon} />
      <span className="flex-1">{children}</span>
      {trailing}
    </SheetClose>
  );
}

export function SheetToggle({
  icon,
  checked,
  onCheckedChange,
  children,
}: {
  icon?: IconName | undefined;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  children: ReactNode;
}) {
  return (
    <label className={`${row} ${tones.default} has-focus-visible:bg-hover`}>
      <RowIcon icon={icon} />
      <span className="flex-1">{children}</span>
      <SwitchControl checked={checked} onCheckedChange={onCheckedChange} />
    </label>
  );
}

export function SheetCancel() {
  return (
    <SheetClose className="flex min-h-11 w-full shrink-0 items-center justify-center rounded-card bg-btn2 text-body font-strong text-text hover:bg-btn2h">
      Cancel
    </SheetClose>
  );
}

/** A header's close button, for a sheet with no other way out on desktop. */
export function SheetCloseButton({ label }: { label: string }) {
  return <SheetClose render={<IconButton icon="close" label={label} />} />;
}
