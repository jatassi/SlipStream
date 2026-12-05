import { useSyncExternalStore } from "react";

export const narrowDesktopQuery = "(max-width: 1099px)";

export function useMedia(query: string): boolean {
  return useSyncExternalStore(
    (listener) => {
      const list = matchMedia(query);
      list.addEventListener("change", listener);
      return () => {
        list.removeEventListener("change", listener);
      };
    },
    () => matchMedia(query).matches,
  );
}

/** Wide enough for the Nodes Diagram to be the default view and to take drags. */
export const diagramQuery = "(min-width: 1000px)";

/** Wide enough for the status sentence's totals and the top bar's rates, which hide at 1360px and below. */
export const wideDesktopQuery = "(min-width: 1361px)";

/** A touch screen, which has no hover to show what a pointer's hover shows. */
export const coarsePointerQuery = "(pointer: coarse)";
