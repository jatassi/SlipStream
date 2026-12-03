import { createContext, use, useEffect, useMemo, useState } from "react";

import { readPref } from "../../shell/prefs";
import { Hint } from "../../ui/popover";
import { mark } from "./marks";

/** The Search nav item the shell draws, which the hint points at; null until it's on the page. */
export const SearchAnchor = createContext<HTMLElement | null>(null);

/**
 * One pointer at Search on the first Home visit in this browser. It closes
 * on any tap and never comes back.
 */
export function SearchHint({ account }: { account: string }) {
  const item = use(SearchAnchor);
  const anchor = useMemo(() => ({ current: item }), [item]);
  const [open, setOpen] = useState(() => readPref("portalMarks")[account]?.hintSeen !== true);
  useEffect(() => {
    if (open) {
      mark(account, { hintSeen: true });
    }
  }, [open, account]);
  useEffect(() => {
    const close = () => {
      setOpen(false);
    };
    document.addEventListener("pointerdown", close);
    return () => {
      document.removeEventListener("pointerdown", close);
    };
  }, []);
  if (item === null) {
    return null;
  }
  return (
    <Hint anchor={anchor} open={open} onOpenChange={setOpen}>
      Search finds anything, even what isn&apos;t here yet.
    </Hint>
  );
}
