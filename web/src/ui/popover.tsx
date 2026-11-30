import { Popover as KitPopover, PopoverContent, PopoverTrigger } from "@jatassi/kit";
import type { ReactElement, ReactNode } from "react";

import { useNamed } from "./named";

export const hoverOpening = { openOnHover: true, closeDelay: 160 } as const;

const opening = { press: {}, hover: hoverOpening } as const;

export type PopoverProps = {
  trigger: ReactElement;
  label: string;
  opensOn?: keyof typeof opening;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  /** 340px for a detail, 400px for a list of rows such as the bell's. */
  width?: keyof typeof widths;
  children: ReactNode;
};

const widths = { 340: "w-[340px]", 400: "w-[400px]" } as const;

export const detailPopup = `${widths[340]} max-w-(--available-width) text-body`;

// UI SDK's --available-height stops at the popup, so its content reads the room as --popup-room.
const room = "[--popup-room:var(--available-height)]";

export function Popover({
  trigger,
  label,
  opensOn = "press",
  width = 340,
  children,
  ...root
}: PopoverProps) {
  const { naming, name } = useNamed(label);
  return (
    <KitPopover {...root} {...opening[opensOn]}>
      <PopoverTrigger render={trigger} />
      {name}
      <PopoverContent
        {...naming}
        collisionPadding={12}
        className={`${widths[width]} max-w-(--available-width) text-body ${room}`}
      >
        {children}
      </PopoverContent>
    </KitPopover>
  );
}
