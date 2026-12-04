import { Link, useLocation } from "@tanstack/react-router";

import { AlertDot, type AlertTone, Count, type CountDot, dotOf } from "../../ui/count";
import { RowFill } from "../../ui/row-fill";
import { SidebarGroup, SidebarItem } from "../../ui/shell";
import { TipWords, tipName } from "../../ui/tooltip";
import type { ShellCounts } from "../../api/gen/model";
import { alertOf, countDots, fillOf, useCounts } from "../counts";
import { type NavChild, type ShownRow, keepsCurrent } from "../nav";
import { useSidebarCollapsed } from "../sidebar-state";

export function NavRows({ rows }: { rows: readonly ShownRow[] }) {
  const counts = useCounts();
  const { pathname } = useLocation();
  return (
    <SidebarGroup>
      {rows.map((row) => (
        <NavRow key={row.id} row={row} counts={counts} pathname={pathname} />
      ))}
    </SidebarGroup>
  );
}

// The rail has no room for the count, so the icon carries its dot.
function NavRow({
  row,
  counts,
  pathname,
}: {
  row: ShownRow;
  counts: ShellCounts | undefined;
  pathname: string;
}) {
  const value = row.count === undefined ? 0 : (counts?.[row.count] ?? 0);
  const dot = row.count === undefined ? undefined : countDots[row.count];
  const shown = value > 0 ? value : undefined;
  const alert = alertOf(counts, row.alert);
  const fill = fillOf(counts, row.fill);
  const mark = alert ?? (shown === undefined ? undefined : dot);
  // The rail hides the count and the alert, so the link's name carries the tooltip's words.
  const railName = useSidebarCollapsed()
    ? tipName({ label: row.label, count: shown, alert })
    : undefined;
  return (
    <SidebarItem
      icon={row.icon}
      label={row.label}
      render={rowLink(row, pathname, railName)}
      trailing={
        (shown !== undefined || alert !== undefined) && (
          <Trailing shown={shown} dot={dot} alert={alert} />
        )
      }
      mark={mark === undefined ? undefined : dotOf(mark)}
      tooltip={
        <TipWords
          label={row.label}
          {...(shown === undefined ? {} : { count: shown })}
          {...(alert === undefined ? {} : { alert })}
        />
      }
      backdrop={
        fill !== undefined && (
          <RowFill label="Downloads" {...fill} className="inset-x-0 top-0 h-8 rounded-pill" />
        )
      }
    >
      {row.children.length > 0 && <NavChildren rows={row.children} />}
    </SidebarItem>
  );
}

// The element the kit's row renders as, which takes the row's own props.
function rowLink(row: ShownRow, pathname: string, name: string | undefined) {
  return (
    <Link
      to={row.to}
      activeOptions={{ exact: row.within !== true, includeSearch: false }}
      aria-label={name}
      {...(Array.isArray(row.within) &&
        keepsCurrent(row.within, pathname) && { "aria-current": "page" })}
    />
  );
}

function Trailing({
  shown,
  dot,
  alert,
}: {
  shown: number | undefined;
  dot: CountDot | undefined;
  alert: AlertTone | undefined;
}) {
  return (
    <>
      {shown !== undefined && <Count value={shown} dot={dot} />}
      {alert !== undefined && <AlertDot tone={alert} />}
    </>
  );
}

function NavChildren({ rows }: { rows: readonly NavChild[] }) {
  return (
    <SidebarGroup>
      {rows.map((child) => (
        <SidebarItem
          key={child.id}
          icon={child.icon}
          label={child.label}
          nested
          render={<Link to={child.to} params={child.params} activeOptions={{ exact: true }} />}
        />
      ))}
    </SidebarGroup>
  );
}
