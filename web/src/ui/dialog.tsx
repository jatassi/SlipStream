import {
  Dialog as KitDialog,
  DialogClose as KitDialogClose,
  DialogContent,
  DialogTitle,
  DialogTrigger,
  SheetClose,
} from "@jatassi/kit";
import type { ReactElement, ReactNode, RefObject } from "react";

import { Sheet } from "./sheet";
import { useShell } from "./shell-context";

const widths = {
  460: { size: "md" },
  680: { size: "wide", className: "w-[min(680px,100vw-32px)]" },
  940: { size: "wide", className: "w-[min(940px,100vw-32px)]" },
} as const;

export type DialogProps = {
  title: string;
  size?: keyof typeof widths;
  trigger?: ReactElement;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  /** The element focused on open in the desktop shell; a sheet focuses nothing. */
  initialFocus?: RefObject<HTMLElement | null>;
  children: ReactNode;
};

export function Dialog({ size, initialFocus, ...props }: DialogProps) {
  return useShell() === "phone" ? (
    <Sheet fill {...props} />
  ) : (
    <CentredDialog size={size ?? 460} {...(initialFocus && { initialFocus })} {...props} />
  );
}

export function DialogClose({ children }: { children: ReactElement }) {
  return useShell() === "phone" ? (
    <SheetClose render={children} />
  ) : (
    <KitDialogClose render={children} />
  );
}

function CentredDialog({
  title,
  size,
  trigger,
  initialFocus,
  children,
  ...root
}: Omit<DialogProps, "size"> & { size: keyof typeof widths }) {
  return (
    <KitDialog {...root}>
      {trigger && <DialogTrigger render={trigger} />}
      <DialogContent
        {...widths[size]}
        {...(initialFocus && { initialFocus: () => initialFocus.current })}
      >
        <DialogTitle className="mb-4">{title}</DialogTitle>
        {children}
      </DialogContent>
    </KitDialog>
  );
}
