import { type ReactNode, useState } from "react";

import { PhoneShell } from "../../ui/shell";
import { ConnectionLine } from "../connection-line";
import { type ShownRow, tabRows } from "../nav";
import { type Heading, type OwnTitleState, ShellSlotsContext } from "../page";
import { useRouteTitle } from "../titles";
import { useEdgeSwipeBack } from "./edge-swipe";
import { NavBar } from "./nav-bar";
import { TabBar, type TabAction } from "./tab-bar";
import { type PhonePlace, useBack, usePhonePlace, useTabs } from "./tabs";

/** A top-level page's large title, or a pushed page's own title, and whether each has scrolled under the bar. */
function useHeading(place: PhonePlace) {
  const [titleOut, setTitleOut] = useState(false);
  const [ownTitle, setOwnTitle] = useState<OwnTitleState>("none");
  const heading: Heading =
    place === "top"
      ? { kind: "large", onScrolledOut: setTitleOut }
      : { kind: "bar", onOwnTitle: setOwnTitle };
  return { heading, titleOut, ownTitle };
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
  const { heading, titleOut, ownTitle } = useHeading(place);
  useEdgeSwipeBack();
  return (
    <ShellSlotsContext value={{ action: null, inspector: null, scroller: null, heading }}>
      <PhoneShell
        topBar={
          <NavBar
            place={place}
            title={useRouteTitle()}
            back={back}
            titleShown={titleOut}
            ownTitle={ownTitle}
            actions={barActions}
          />
        }
        tabBar={
          <TabBar
            tabs={tabs}
            actions={tabActions}
            current={current}
            onOpen={(row) => {
              void open(row);
            }}
          />
        }
      >
        <Content>{children}</Content>
      </PhoneShell>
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
