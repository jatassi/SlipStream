import { useEffect, useState } from "react";

import { type PortalMarks, readPref, usePref, writePref } from "../../shell/prefs";

const unmarked: PortalMarks = {
  lastVisit: null,
  setupHidden: false,
  haveApp: false,
  hintSeen: false,
};

/** This Account's marks in this browser. */
export const useMarks = (account: string): PortalMarks =>
  usePref("portalMarks")[account] ?? unmarked;

export function mark(account: string, change: Partial<PortalMarks>): void {
  const marks = readPref("portalMarks");
  writePref("portalMarks", {
    ...marks,
    [account]: { ...(marks[account] ?? unmarked), ...change },
  });
}

/**
 * The previous Home visit, read once as the page opens, which then becomes
 * this visit. A first visit answers its own start, so nothing counts as new.
 */
export function useLastVisit(account: string): string {
  const [since] = useState(
    () => readPref("portalMarks")[account]?.lastVisit ?? new Date().toISOString(),
  );
  useEffect(() => {
    mark(account, { lastVisit: new Date().toISOString() });
  }, [account]);
  return since;
}
