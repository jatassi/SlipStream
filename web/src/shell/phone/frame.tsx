import { type ReactNode, useCallback, useState } from "react";

import { SearchAnchor } from "../../portal/home/hint";
import { PhoneShell } from "../../ui/shell";
import { ConnectionLine } from "../connection-line";
import { type ShownRow, portalNav, tabRows } from "../nav";
import { type Heading, ShellSlotsContext } from "../page";
import { useRouteTitle } from "../titles";
import { useEdgeSwipeBack } from "./edge-swipe";
import { NavBar } from "./nav-bar";
import { TabBar, type TabAction } from "./tab-bar";
// oxlint-disable-next-line import/max-dependencies -- the frame holds the bars, the tabs and the anchor of Home's hint
import { useBack, usePhonePlace, useTabs } from "./tabs";

const barHeading = { kind: "bar" } as const;

const searchPath = portalNav.find((row) => row.id === "search")?.to;

/** The tab bar, with Search's tab found in it by its address for Home's hint. */
function Tabs({
  onSearchTab,
  onOpen,
  ...bar
}: Omit<Parameters<typeof TabBar>[0], "onOpen"> & {
  onSearchTab: (tab: HTMLElement | null) => void;
  onOpen: (row: ShownRow) => Promise<unknown>;
}) {
  const find = useCallback(
    (box: HTMLDivElement | null) => {
      onSearchTab(box?.querySelector<HTMLElement>(`a[href="${searchPath}"]`) ?? null);
    },
    [onSearchTab],
  );
  return (
    <div className="contents" ref={find}>
      <TabBar
        {...bar}
        onOpen={(row) => {
          void onOpen(row);
        }}
      />
    </div>
  );
}

export function PhoneFrame({
  rows,
  barActions,
  tabActions,
  children,
}: {
  rows: readonly ShownRow[];
  barActions: ReactNode;
  tabActions: readonly TabAction[];
  children: ReactNode;
}) {
  const tabs = tabRows(rows);
  const { current, open } = useTabs(tabs);
  const place = usePhonePlace();
  const back = useBack(current);
  const [titleOut, setTitleOut] = useState(false);
  const [searchTab, setSearchTab] = useState<HTMLElement | null>(null);
  useEdgeSwipeBack();
  const heading: Heading =
    place === "top" ? { kind: "large", onScrolledOut: setTitleOut } : barHeading;
  return (
    <ShellSlotsContext value={{ action: null, inspector: null, scroller: null, heading }}>
      <SearchAnchor value={searchTab}>
        <PhoneShell
          topBar={
            <NavBar
              place={place}
              title={useRouteTitle()}
              back={back}
              titleShown={titleOut}
              actions={barActions}
            />
          }
          tabBar={
            <Tabs
              onSearchTab={setSearchTab}
              tabs={tabs}
              actions={tabActions}
              current={current}
              onOpen={open}
            />
          }
        >
          <Content>{children}</Content>
        </PhoneShell>
      </SearchAnchor>
    </ShellSlotsContext>
  );
}

// The page clears the fixed bars and keeps the gutters, and the connection
// line floats above the tab bar.
function Content({ children }: { children: ReactNode }) {
  return (
    <>
      <div className="pt-[calc(var(--safe-top)+var(--m-bar-h)+8px)] pr-[calc(var(--m-gutter)+var(--safe-right))] pb-[calc(var(--m-tabbar-h)+var(--safe-bottom)+48px)] pl-[calc(var(--m-gutter)+var(--safe-left))] [view-transition-name:content]">
        {children}
      </div>
      <div className="pointer-events-none fixed inset-x-0 bottom-[calc(var(--m-tabbar-h)+var(--safe-bottom)+8px)] z-20 flex justify-center">
        <ConnectionLine />
      </div>
    </>
  );
}
