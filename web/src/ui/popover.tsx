import { Popover as KitPopover, PopoverContent, PopoverTrigger } from "@jatassi/kit";
import type { ReactElement, ReactNode, RefObject } from "react";

import { useNamed } from "./named";

export { PopoverClose } from "@jatassi/kit";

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
        className={`${widths[width]} max-w-(--available-width) text-body`}
      >
        {children}
      </PopoverContent>
    </KitPopover>
  );
}

export type HintProps = {
  /** The element the hint points at, which keeps its own click. */
  anchor: RefObject<HTMLElement | null>;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  children: ReactNode;
};

/** A one-time pointer at a control on the page, opened by its owner rather than by a trigger. */
export function Hint({ anchor, open, onOpenChange, children }: HintProps) {
  const pointsAt = {
    getBoundingClientRect: () => {
      if (anchor.current === null) {
        throw new Error("a Hint opens only while its anchor is on the page");
      }
      return anchor.current.getBoundingClientRect();
    },
  };
  return (
    <KitPopover open={open} onOpenChange={onOpenChange}>
      <PopoverContent anchor={pointsAt} collisionPadding={12} className={detailPopup}>
        {children}
      </PopoverContent>
    </KitPopover>
  );
}
