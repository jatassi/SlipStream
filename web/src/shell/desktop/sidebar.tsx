import { Sidebar as Bar, SidebarSeparator, SidebarToggle } from "../../ui/shell";
import { useAdminNav } from "../nav";
import { toggleSidebar, useSidebarCollapsed } from "../sidebar-state";
import { AccountFoot } from "./account-foot";
import { NavRows } from "./nav-rows";

export function Sidebar() {
  const collapsed = useSidebarCollapsed();
  const rows = useAdminNav();
  return (
    <Bar
      label="Main"
      foot={
        <>
          <SidebarToggle
            label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
            onClick={toggleSidebar}
          />
          <AccountFoot collapsed={collapsed} />
        </>
      }
    >
      <NavRows rows={rows.filter((row) => row.place === "main")} />
      <SidebarSeparator />
      <NavRows rows={rows.filter((row) => row.place === "system")} />
    </Bar>
  );
}
