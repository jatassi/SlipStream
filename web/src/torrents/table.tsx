import type { ComponentType, KeyboardEvent, ReactNode } from "react";

import type { Clock } from "../ui/clock";
import { useLiveRow } from "../live/torrents";
import type { Selection } from "../ui/table";
import type { Row } from "./model";
import type { Names } from "./names";
import { PickAllCell, PickCell, type Picking } from "./picking";
import { WorkTarget, useStepper } from "./row-target";
import {
  type CellProps,
  NodeCell,
  ProgressCell,
  SpeedCell,
  StateCell,
  TrackerCell,
  WorkCell,
} from "./row";
import "../ui/rows.css";
import "./table.css";
import { usePageScrollMargin, usePageVirtualizer } from "../shell/page-scroll";

type Column = {
  readonly id: string;
  readonly header: string;
  readonly cell: ComponentType<CellProps>;
};

const columns: readonly Column[] = [
  { id: "work", header: "Work", cell: WorkCell },
  { id: "state", header: "State", cell: StateCell },
  { id: "progress", header: "Progress", cell: ProgressCell },
  { id: "speed", header: "Speed", cell: SpeedCell },
  { id: "tracker", header: "Announce", cell: TrackerCell },
  { id: "node", header: "Node · client", cell: NodeCell },
];

const rowLook =
  "absolute inset-x-0 top-0 min-h-(--row-height-two) text-(length:--body-size) leading-(--body-line-height) text-text shadow-[inset_0_1px_0_var(--line)] transition-colors duration-350 ease-kit hover:bg-(--row-wash) has-focus-visible:bg-(--row-wash) has-focus-visible:outline-2 has-focus-visible:-outline-offset-2 has-focus-visible:outline-solid";

/** Where the Inspector and the row menu plug in: the selected row and each row's menu. */
export type RowSeams = {
  readonly selection?: Selection<Row> | undefined;
  readonly renderMenu?: ((row: Row) => ReactNode) | undefined;
};

type Shared = RowSeams & {
  readonly names: Names;
  readonly clock: Clock;
  readonly picking?: Picking | undefined;
  readonly onStep?: ((event: KeyboardEvent<HTMLElement>) => void) | undefined;
};

function TorrentRow({
  row,
  index,
  start,
  measure,
  names,
  clock,
  selection,
  renderMenu,
  picking,
  onStep,
}: Shared & {
  row: Row;
  index: number;
  start: number;
  measure: (element: HTMLElement | null) => void;
}) {
  const props: CellProps = { row, live: useLiveRow(row.id), names, clock };
  return (
    <tr
      ref={measure}
      data-index={index}
      aria-rowindex={index + 2}
      data-torrent-row=""
      data-torrent-id={row.id}
      className={rowLook}
      style={{ transform: `translateY(${start}px)` }}
    >
      {columns.map(({ id, header, cell: Cell }) => (
        <td key={id} data-col={id} data-label={header} className="min-w-0">
          {id === "work" && selection !== undefined ? (
            <WorkTarget props={props} selection={selection} onStep={onStep} />
          ) : (
            <Cell {...props} />
          )}
        </td>
      ))}
      {picking && <PickCell row={row} picking={picking} names={names} />}
      {renderMenu && (
        <td data-col="menu" className="relative">
          {renderMenu(row)}
        </td>
      )}
    </tr>
  );
}

function Head({ menu, picking }: { menu: boolean; picking: Picking | undefined }) {
  return (
    <thead data-torrent-head="" className="block">
      <tr aria-rowindex={1} data-torrent-row="" className="h-8 text-label text-muted">
        {columns.map(({ id, header }) => (
          <th key={id} scope="col" data-col={id} className="truncate text-left font-strong">
            {header}
          </th>
        ))}
        {picking && <PickAllCell picking={picking} />}
        {menu && (
          <th scope="col" data-col="menu">
            <span className="sr-only">Actions</span>
          </th>
        )}
      </tr>
    </thead>
  );
}

/**
 * Every Torrent the filters leave, drawn only near the window's view, so a
 * seedbox of thousands scrolls smoothly. Columns drop at 980px and rows
 * become cards at 620px of its own width.
 */
export function TorrentTable({
  rows,
  estimate,
  ...shared
}: Shared & { rows: readonly Row[]; estimate: number }) {
  const { target: bodyTarget, margin } = usePageScrollMargin<HTMLTableSectionElement>();
  const { virtualizer, items, size } = usePageVirtualizer({
    count: rows.length,
    estimateSize: () => estimate,
    overscan: 8,
    scrollMargin: margin,
    getItemKey: (index) => rows[index]?.id ?? index,
  });
  const onStep = useStepper(rows, shared.selection, virtualizer.scrollToIndex);
  return (
    <div className="torrents">
      <table
        aria-label="Torrents"
        aria-rowcount={rows.length + 1}
        className="block rounded-card bg-panel ring-1 ring-line ring-inset"
      >
        <Head menu={shared.renderMenu !== undefined} picking={shared.picking} />
        <tbody ref={bodyTarget} className="relative block" style={{ height: size }}>
          {items.map((item) => {
            const row = rows[item.index];
            return (
              row && (
                <TorrentRow
                  key={item.key}
                  row={row}
                  index={item.index}
                  start={item.start - virtualizer.options.scrollMargin}
                  measure={virtualizer.measureElement}
                  onStep={onStep}
                  {...shared}
                />
              )
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
