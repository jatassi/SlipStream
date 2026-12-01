import { type ComponentType, type KeyboardEvent, type ReactNode, useCallback } from "react";

import type { Clock } from "../ui/clock";
import { useLiveRow } from "../live/torrents";
import type { Selection } from "../ui/table";
import { type VirtualColumn, type VirtualRowProps, VirtualTable } from "../ui/virtual-table";
import type { Row } from "./model";
import type { Names } from "./names";
import { PickAllBox, PickBox, type Picking } from "./picking";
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
import "./table.css";
// oxlint-disable-next-line import/max-dependencies -- the table draws each column's cell, the pick boxes and the page virtualiser
import { usePageScrollMargin, usePageVirtualizer } from "../shell/page-scroll";

type Column = {
  readonly id: string;
  readonly header: string;
  readonly cell: ComponentType<CellProps>;
};

const columns: readonly [Column, ...Column[]] = [
  { id: "work", header: "Work", cell: WorkCell },
  { id: "state", header: "State", cell: StateCell },
  { id: "progress", header: "Progress", cell: ProgressCell },
  { id: "speed", header: "Speed", cell: SpeedCell },
  { id: "tracker", header: "Announce", cell: TrackerCell },
  { id: "node", header: "Node · client", cell: NodeCell },
];

/** Where the Inspector and the row menu plug in: the selected row and each row's menu. */
export type RowSeams = {
  readonly selection?: Selection<Row> | undefined;
  readonly renderMenu?: ((row: Row) => ReactNode) | undefined;
};

type Shared = RowSeams & {
  readonly names: Names;
  readonly clock: Clock;
  readonly picking?: Picking | undefined;
};

type Seen = Shared & { readonly onStep: (event: KeyboardEvent<HTMLElement>) => void };

/** One cell with the Torrent's latest live sample, labelled for the narrow card layout. */
function LiveCell({ column, row, seen }: { column: Column; row: Row; seen: Seen }) {
  const props: CellProps = { row, live: useLiveRow(row.id), names: seen.names, clock: seen.clock };
  const { cell: Cell } = column;
  return (
    <span data-label={column.header} className="contents">
      {column.id === "work" && seen.selection !== undefined ? (
        <WorkTarget props={props} selection={seen.selection} onStep={seen.onStep} />
      ) : (
        <Cell {...props} />
      )}
    </span>
  );
}

const kitColumn =
  (seen: Seen) =>
  (column: Column): VirtualColumn<Row> => ({
    id: column.id,
    header: column.header,
    cell: (row) => <LiveCell column={column} row={row} seen={seen} />,
  });

function kitColumns(seen: Seen): readonly [VirtualColumn<Row>, ...VirtualColumn<Row>[]] {
  const [first, ...rest] = columns;
  const { picking, renderMenu, names } = seen;
  const pick: VirtualColumn<Row>[] =
    picking === undefined
      ? []
      : [
          {
            id: "pick",
            header: <PickAllBox picking={picking} />,
            cell: (row) => <PickBox row={row} picking={picking} names={names} />,
          },
        ];
  const menu: VirtualColumn<Row>[] =
    renderMenu === undefined
      ? []
      : [{ id: "menu", header: <span className="sr-only">Actions</span>, cell: renderMenu }];
  return [
    kitColumn(seen)(first),
    ...rest.map((column) => kitColumn(seen)(column)),
    ...pick,
    ...menu,
  ];
}

/** The page virtualiser's window of rows, placed and measured inside the table's body. */
function useWindow(rows: readonly Row[], estimate: number, selection: Selection<Row> | undefined) {
  const { target: bodyTarget, margin } = usePageScrollMargin<HTMLTableSectionElement>();
  // The rows start below the head, so the virtualiser measures from the table's body.
  const frame = useCallback(
    (element: HTMLDivElement | null) => {
      bodyTarget(element?.querySelector("tbody") ?? null);
    },
    [bodyTarget],
  );
  const { virtualizer, items, size } = usePageVirtualizer({
    count: rows.length,
    estimateSize: () => estimate,
    overscan: 8,
    scrollMargin: margin,
    getItemKey: (index) => rows[index]?.id ?? index,
  });
  const onStep = useStepper(rows, selection, virtualizer.scrollToIndex);
  const shown = items.flatMap((item) => {
    const row = rows[item.index];
    return row === undefined ? [] : [{ row, item }];
  });
  const rowProps = (row: Row, at: number): VirtualRowProps => {
    const item = shown[at]?.item;
    return item === undefined
      ? {}
      : {
          ref: virtualizer.measureElement,
          "data-index": String(item.index),
          "aria-rowindex": item.index + 2,
          "data-torrent-id": row.id,
          style: { transform: `translateY(${item.start - virtualizer.options.scrollMargin}px)` },
        };
  };
  return { frame, shown: shown.map(({ row }) => row), rowProps, size, onStep };
}

/**
 * Every Torrent the filters leave, drawn only near the page's view, so a
 * seedbox of thousands scrolls smoothly. Columns drop at 980px and rows
 * become cards at 620px of its own width.
 */
export function TorrentTable({
  rows,
  estimate,
  ...shared
}: Shared & { rows: readonly Row[]; estimate: number }) {
  const { frame, shown, rowProps, size, onStep } = useWindow(rows, estimate, shared.selection);
  return (
    <div
      ref={frame}
      className="torrents overflow-hidden rounded-surface bg-lift-content ring-1 ring-line ring-inset"
    >
      <VirtualTable
        label="Torrents"
        columns={kitColumns({ ...shared, onStep })}
        rows={shown}
        rowKey={(row) => row.id}
        count={rows.length}
        height={size}
        rowProps={rowProps}
      />
    </div>
  );
}
