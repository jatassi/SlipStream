import { Link, useLocation } from "@tanstack/react-router";
import { type ComponentType, type ReactNode, useState } from "react";

import { MemberBell } from "../../portal/notifications/member-feed";
import { PortalSearch } from "../../portal/search/portal-search";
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
// oxlint-disable-next-line import/max-dependencies -- the top bar holds the brand, the search field and its slots beside the sidebar
import { toggleSidebar, useSidebarCollapsed } from "../sidebar-state";
import { AccountMenu } from "./account-menu";

const contentHeading = { kind: "content" } as const;

type TopBarSlot = { readonly id: string; readonly Slot: ComponentType };

// The right side's order is fixed: the connection line, the bell, then the
// account menu.
const topBarSlots = [
  { id: "connection", Slot: ConnectionLine },
  { id: "bell", Slot: MemberBell },
  { id: "account", Slot: AccountMenu },
] as const satisfies readonly TopBarSlot[];

function PortalTopBar({ pathname }: { pathname: string }) {
  return (
    <TopBar
      brand={
        <BrandLink to="/portal" aria-label="SlipStream" className="rounded-field text-body">
          <Wordmark />
        </BrandLink>
      }
      search={
        pathname === "/portal/search" ? null : (
          <div className="w-[300px] flex-none">
            <PortalSearch at="bar" />
          </div>
        )
      }
    >
      {topBarSlots.map(({ id, Slot }) => (
        <Slot key={id} />
      ))}
    </TopBar>
  );
}

export function PortalDesktop({ children }: { children: ReactNode }) {
  const [scroller, setScroller] = useState<HTMLElement | null>(null);
  const collapsed = useSidebarCollapsed();
  const { pathname } = useLocation();
  return (
    <ShellSlotsContext
      value={{
        action: null,
        inspector: null,
        scroller,
        heading: contentHeading,
      }}
    >
      <Shell
        collapsed={collapsed}
        topBar={<PortalTopBar pathname={pathname} />}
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
      activeOptions={{ exact: row.within !== true, includeSearch: false }}
      {...(Array.isArray(row.within) &&
        keepsCurrent(row.within, pathname) && { "aria-current": "page" })}
    />
  );
}
