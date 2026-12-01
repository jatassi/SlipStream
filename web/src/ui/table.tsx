import { Table as KitTable, type TableColumn, type TableRowProps } from "@jatassi/kit";
import { type ReactNode, useId } from "react";

import { moveBetweenRows, rowGroup, rowTarget } from "./row-keys";
import "./rows.css";

export type Column<Row> = {
  id: string;
  header: string;
  cell: (row: Row) => ReactNode;
  hideBelow?: number;
  align?: "start" | "end";
};

export type RowTone = "warn";

export type Selection<Row> = {
  selected: string | undefined;
  onSelect: (row: Row) => void;
};

/** Each column sizes to its widest cell, and gives up room once the table runs out of it. */
const tracksOf = (columns: readonly unknown[]) => columns.map(() => "minmax(0, auto)").join(" ");

function rules(
  table: string,
  columns: readonly { id: string; hideBelow?: number }[],
  lines: 1 | 2,
  stackBelow: number | undefined,
) {
  const scope = `[data-table="${table}"]`;
  const own = [
    `${scope} { grid-template-columns: ${tracksOf(columns)}; }`,
    `[data-shared-columns] ${scope} { grid-template-columns: subgrid; }`,
    `${scope} tbody tr { position: relative; scroll-margin-top: 5rem; min-height: ${lines === 2 ? "var(--row-height-two)" : "var(--row)"}; }`,
    `${scope} [data-align="end"] { text-align: end; }`,
  ];
  const hidden = columns.flatMap(({ id, hideBelow }) =>
    hideBelow === undefined
      ? []
      : [`@container (width < ${hideBelow}px) { ${scope} [data-col="${id}"] { display: none; } }`],
  );
  const stacked =
    stackBelow === undefined
      ? []
      : [
          `@container (width < ${stackBelow}px) {
  ${scope}, ${scope} :is(table, tbody, tr, td) { display: block; }
  ${scope} thead { display: none; }
  ${scope} tbody tr { min-height: 0; padding: 12px 16px; }
  ${scope} td { padding: 2px 0; text-align: start; }
  ${scope} td:has(> [data-label]:empty) { display: none; }
  ${scope} td > [data-label]:not([data-label=""])::before { content: attr(data-label); display: block; font-size: var(--fs-label); color: var(--muted); }
}`,
        ];
  return [...own, ...hidden, ...stacked].join("\n");
}

function RowTarget<Row>({
  row,
  first,
  selection,
}: {
  row: Row;
  first: Column<Row>;
  selection: { selected: boolean; onSelect: (row: Row) => void };
}) {
  return (
    <button
      type="button"
      {...{ [rowTarget]: "" }}
      aria-pressed={selection.selected}
      onClick={() => {
        selection.onSelect(row);
      }}
      onKeyDown={(event) => {
        moveBetweenRows(event)?.click();
      }}
      className="text-left after:absolute after:inset-0 focus-visible:shadow-none focus-visible:outline-none"
    >
      {first.cell(row)}
    </button>
  );
}

function kitColumn<Row>(column: Column<Row>): TableColumn<Row> {
  return {
    id: column.id,
    header: column.header,
    cell: (row) => (
      <span data-label={column.header} className="contents">
        {column.cell(row)}
      </span>
    ),
    align: column.align,
  };
}

/** The kit's columns, the first holding the row's selection target when rows select. */
function kitColumns<Row>(
  [first, ...rest]: readonly [Column<Row>, ...Column<Row>[]],
  rowKey: (row: Row) => string,
  selection: Selection<Row> | undefined,
): readonly [TableColumn<Row>, ...TableColumn<Row>[]] {
  const lead: TableColumn<Row> =
    selection === undefined
      ? kitColumn(first)
      : {
          ...kitColumn(first),
          cell: (row) => (
            <RowTarget
              row={row}
              first={first}
              selection={{ ...selection, selected: selection.selected === rowKey(row) }}
            />
          ),
        };
  return [lead, ...rest.map((column) => kitColumn(column))];
}

type TableProps<Row> = {
  label: string;
  columns: readonly [Column<Row>, ...Column<Row>[]];
  rows: readonly Row[];
  rowKey: (row: Row) => string;
  lines?: 1 | 2;
  stackBelow?: number;
  tone?: (row: Row) => RowTone | undefined;
  /** The row's id, so a link to the page can land on it. */
  anchor?: (row: Row) => string;
  selection?: Selection<Row>;
};

/**
 * The kit's table in a hairline frame. Columns size to their content, and a
 * table inside SharedColumns takes its tracks from there. Narrower than
 * `stackBelow`, each row becomes a card with every cell under its header.
 */
export function Table<Row>({
  label,
  columns,
  rows,
  rowKey,
  lines = 1,
  stackBelow,
  tone,
  anchor,
  selection,
}: TableProps<Row>) {
  const id = useId();
  const rowProps = (row: Row): TableRowProps => ({
    id: anchor?.(row),
    "data-tone": tone?.(row),
    "data-selected": selection?.selected === rowKey(row) ? "" : undefined,
  });
  return (
    <div data-table-frame="" className="@container">
      <style>{rules(id, columns, lines, stackBelow)}</style>
      <div
        data-table={id}
        {...{ [rowGroup]: "" }}
        className="grid overflow-hidden rounded-surface bg-lift-content ring-1 ring-line ring-inset"
      >
        <KitTable
          label={label}
          columns={kitColumns(columns, rowKey, selection)}
          rows={rows}
          rowKey={rowKey}
          layout={{ kind: "subgrid" }}
          rowProps={rowProps}
        />
      </div>
    </div>
  );
}
