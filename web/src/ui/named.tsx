import { type ReactNode, useId } from "react";
import { createPortal } from "react-dom";

/**
 * Names a kit popup by its own words. UI SDK names a popup after its trigger
 * with aria-labelledby, which outranks aria-label, so the popup points at a
 * hidden span of its words. The span sits in the body, out of the text of the
 * popup and of the row that holds its trigger.
 */
export function useNamed(label: string | undefined): {
  readonly naming: { "aria-labelledby"?: string };
  readonly name: ReactNode;
} {
  const id = useId();
  return label === undefined
    ? { naming: {}, name: null }
    : {
        naming: { "aria-labelledby": id },
        name: createPortal(
          <span id={id} hidden>
            {label}
          </span>,
          document.body,
        ),
      };
}
