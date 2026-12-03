import { Link, useLocation } from "@tanstack/react-router";
import { type ComponentType, type ReactNode, useState } from "react";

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
import { type NavRow, keepsCurrent, portalNav } from "../nav";
import { ShellSlotsContext, panelScroll } from "../page";
import { toggleSidebar, useSidebarCollapsed } from "../sidebar-state";
import { AccountMenu } from "./account-menu";

const contentHeading = { kind: "content" } as const;

type TopBarSlot = { readonly id: string; readonly Slot: ComponentType | null };

// The right side's order is fixed: the connection line, the bell of S42
// (Portal inbox and Member notifications), then the account menu.
const topBarSlots = [
  { id: "connection", Slot: ConnectionLine },
  { id: "bell", Slot: null },
  { id: "account", Slot: AccountMenu },
] as const satisfies readonly TopBarSlot[];

// The search field that opens /portal/search takes this place.
const searchSlot: ReactNode = null;

export function PortalDesktop({ children }: { children: ReactNode }) {
  const [scroller, setScroller] = useState<HTMLElement | null>(null);
  const collapsed = useSidebarCollapsed();
  const { pathname } = useLocation();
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
            search={searchSlot}
          >
            {topBarSlots.map(({ id, Slot }) => Slot !== null && <Slot key={id} />)}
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
                  render={rowLink(row, pathname)}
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

// The element the kit's row renders as. As in the Admin sidebar, a row stays
// current below `to` when `within` is true, and on the pages `within` lists.
function rowLink(row: NavRow, pathname: string) {
  return (
    <Link
      to={row.to}
      activeOptions={{ exact: row.within !== true }}
      {...(Array.isArray(row.within) &&
        keepsCurrent(row.within, pathname) && { "aria-current": "page" })}
    />
  );
}
