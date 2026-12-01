import { Link } from "@tanstack/react-router";
import { type ReactNode, useState } from "react";

import {
  InsetPanel,
  DesktopShell as Shell,
  Sidebar,
  SidebarGroup,
  SidebarItem,
  SidebarToggle,
  TopBar,
} from "../../ui/shell";
import { Wordmark } from "../../ui/wordmark";
import { BrandLink } from "../brand-link";
import { ConnectionLine } from "../connection-line";
import { portalNav } from "../nav";
import { ShellSlotsContext, panelScroll } from "../page";
import { toggleSidebar, useSidebarCollapsed } from "../sidebar-state";
import { AccountMenu } from "./account-menu";

const contentHeading = { kind: "content" } as const;

export function PortalDesktop({ children }: { children: ReactNode }) {
  const [scroller, setScroller] = useState<HTMLElement | null>(null);
  const collapsed = useSidebarCollapsed();
  return (
    <ShellSlotsContext value={{ action: null, inspector: null, scroller, heading: contentHeading }}>
      <Shell
        collapsed={collapsed}
        topBar={
          <TopBar
            brand={
              <BrandLink to="/portal" aria-label="SlipStream" className="rounded-field text-body">
                <Wordmark />
              </BrandLink>
            }
          >
            <ConnectionLine />
            <AccountMenu />
          </TopBar>
        }
        sidebar={
          <Sidebar
            label="Portal"
            foot={
              <SidebarToggle
                label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
                onClick={toggleSidebar}
              />
            }
          >
            <SidebarGroup>
              {portalNav.map((row) => (
                <SidebarItem
                  key={row.id}
                  icon={row.icon}
                  label={row.label}
                  render={<Link to={row.to} activeOptions={{ exact: true }} />}
                />
              ))}
            </SidebarGroup>
          </Sidebar>
        }
      >
        <InsetPanel ref={setScroller} data-scroll-restoration-id={panelScroll}>
          <div className="[view-transition-name:content]">{children}</div>
        </InsetPanel>
      </Shell>
    </ShellSlotsContext>
  );
}
