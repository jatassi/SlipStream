import { Link, useLocation } from "@tanstack/react-router";

import type { ShellCounts } from "../../api/gen/model";
import type { IconName } from "../../ui/icon";
import { RowFill } from "../../ui/row-fill";
import { TabBar as Bar, TabBarItem } from "../../ui/shell";
import { fillOf, useCounts } from "../counts";
import type { ShownRow } from "../nav";

export type TabAction = {
  readonly label: string;
  readonly icon: IconName;
  readonly onPress: () => void;
};

export function TabBar({
  tabs,
  actions,
  current,
  onOpen,
}: {
  tabs: readonly ShownRow[];
  actions: readonly TabAction[];
  current: ShownRow | undefined;
  onOpen: (row: ShownRow) => void;
}) {
  const counts = useCounts();
  const at = tabs.findIndex((row) => row.id === current?.id);
  return (
    <Bar label="Tabs" {...(at === -1 ? {} : { current: at })}>
      {tabs.map((row) => (
        <Tab
          key={row.id}
          row={row}
          counts={counts}
          current={row.id === current?.id}
          onOpen={onOpen}
        />
      ))}
      {actions.map((action) => (
        <TabBarItem
          key={action.label}
          icon={action.icon}
          label={action.label}
          render={<button type="button" aria-label={action.label} onClick={action.onPress} />}
        />
      ))}
    </Bar>
  );
}

function Tab({
  row,
  counts,
  current,
  onOpen,
}: {
  row: ShownRow;
  counts: ShellCounts | undefined;
  current: boolean;
  onOpen: (row: ShownRow) => void;
}) {
  const { pathname } = useLocation();
  const fill = fillOf(counts, row.fill);
  const badge = row.count === undefined ? 0 : (counts?.[row.count] ?? 0);
  return (
    <TabBarItem
      icon={row.icon}
      label={row.label}
      badge={badge > 0 && badge}
      backdrop={
        fill !== undefined && (
          <RowFill label="Downloads" {...fill} className="inset-x-1.5 inset-y-1 rounded-pill" />
        )
      }
      render={
        <Link
          to={row.to}
          activeOptions={{ exact: true }}
          aria-current={current ? (pathname === row.to ? "page" : "true") : undefined}
          onClick={(event) => {
            event.preventDefault();
            onOpen(row);
          }}
        />
      }
    />
  );
}
