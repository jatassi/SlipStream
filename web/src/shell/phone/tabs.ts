import { useLocation, useMatches, useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { type NavId, type ShownRow, holdOf, navPaths } from "../nav";
import { type Crumb, placeOf, useBreadcrumbs } from "../titles";
import { resetsWithPage } from "../store";

export type PhonePlace = "top" | "push";

/** A nav destination and its views open on a large title; any other page is pushed. */
export function usePhonePlace(): PhonePlace {
  const top = useMatches({
    select: (matches) => {
      const last = matches.at(-1);
      return last?.staticData.view === true || navPaths.has(placeOf(last?.fullPath ?? "/"));
    },
  });
  return top ? "top" : "push";
}

type Visit = { href: string; scroll: number };

// A tab remembers the page and scroll it was left at, so switching back
// returns there.
const visits = new Map<NavId, Visit>();

resetsWithPage(() => {
  visits.clear();
});

/**
 * The tab the current page belongs to: the tab with the deepest root holding
 * the path, its own or one in `within` (the portal's Home holds the other
 * portal tabs, and Search holds a Work's page), or, for a page outside every
 * tab's roots, the tab it was opened from.
 */
export function useTabs(tabs: readonly ShownRow[]) {
  const router = useRouter();
  const { pathname, href } = useLocation();
  const depth = (row: ShownRow) => holdOf(row, pathname)?.length ?? -1;
  const owner = tabs
    .filter((row) => depth(row) >= 0)
    .toSorted((a, b) => depth(b) - depth(a))
    .at(0);
  const [current, setCurrent] = useState<NavId | undefined>(owner?.id);
  if (owner !== undefined && owner.id !== current) {
    setCurrent(owner.id);
  }

  // Tabs are peers, so switching cuts. Tapping the current tab pops back to
  // its first page.
  const open = async (row: ShownRow) => {
    if (row.id === current) {
      await router.navigate({ to: row.to, viewTransition: { types: ["pop"] } });
      return;
    }
    if (current !== undefined) {
      visits.set(current, { href, scroll: window.scrollY });
    }
    setCurrent(row.id);
    const visit = visits.get(row.id);
    await router.navigate({
      href: visit?.href ?? row.to,
      resetScroll: visit === undefined,
      viewTransition: false,
    });
    window.scrollTo({ top: visit?.scroll ?? 0 });
  };

  return { current: tabs.find((row) => row.id === current), open };
}

/** Where a pushed page's back button goes: the page above it, else its tab. */
function backOf(crumbs: readonly Crumb[], tab: ShownRow | undefined): Crumb | undefined {
  const above = crumbs.at(-2);
  if (above !== undefined) {
    return above;
  }
  return tab === undefined ? undefined : { title: tab.label, pathname: tab.to };
}

export const useBack = (tab: ShownRow | undefined) => backOf(useBreadcrumbs(), tab);
