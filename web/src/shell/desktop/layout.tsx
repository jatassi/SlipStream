import { type ReactNode, useState } from "react";

import { DesktopShell as Shell, InsetPanel } from "../../ui/shell";
import { ReconcilingBanner } from "../banner";
import { ShellSlotsContext, panelScroll } from "../page";
import { useSidebarCollapsed } from "../sidebar-state";
import { Sidebar } from "./sidebar";
import { ActionSlotTarget, TopBar } from "./top-bar";

const contentHeading = { kind: "content" } as const;

export function DesktopShell({ children }: { children: ReactNode }) {
  const [action, setAction] = useState<HTMLElement | null>(null);
  const [inspector, setInspector] = useState<HTMLElement | null>(null);
  const [scroller, setScroller] = useState<HTMLElement | null>(null);
  return (
    <ShellSlotsContext value={{ action, inspector, scroller, heading: contentHeading }}>
      <Shell
        collapsed={useSidebarCollapsed()}
        topBar={
          <ActionSlotTarget value={setAction}>
            <TopBar />
          </ActionSlotTarget>
        }
        sidebar={<Sidebar />}
      >
        <InsetPanel
          ref={setScroller}
          data-scroll-restoration-id={panelScroll}
          banner={<ReconcilingBanner />}
          aside={<div ref={setInspector} className="py-3 pr-3 empty:hidden" />}
        >
          <div className="[view-transition-name:content]">{children}</div>
        </InsetPanel>
      </Shell>
    </ShellSlotsContext>
  );
}
