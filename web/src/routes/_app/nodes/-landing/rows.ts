import type { KeyboardEvent } from "react";

import { moveBetweenRows, rowGroup, rowTarget } from "../../../../ui/row-keys";

export const rosterGroup = { [rowGroup]: "" };

/** Up and down arrows, Home and End move between the Roster's rows. */
export const rowKeys = {
  [rowTarget]: "",
  onKeyDown: (event: KeyboardEvent<HTMLElement>) => {
    moveBetweenRows(event);
  },
};
