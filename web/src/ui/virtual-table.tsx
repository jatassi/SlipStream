import { Table, type TableColumn, type TableRowProps } from "@jatassi/kit";

export type { TableColumn as VirtualColumn, TableRowProps as VirtualRowProps };

/**
 * The kit's table over a window of rows that a page virtualiser places:
 * `rowProps` moves and measures each row, and the table announces `count`
 * rows. The caller lays out the tracks.
 */
export function VirtualTable<Row>({
  label,
  columns,
  rows,
  rowKey,
  count,
  height,
  rowProps,
}: {
  label: string;
  columns: readonly [TableColumn<Row>, ...TableColumn<Row>[]];
  rows: readonly Row[];
  rowKey: (row: Row) => string;
  count: number;
  height: number;
  rowProps: (row: Row, index: number) => TableRowProps;
}) {
  return (
    <Table
      label={label}
      columns={columns}
      rows={rows}
      rowKey={rowKey}
      layout={{ kind: "virtual", height, count }}
      rowProps={rowProps}
    />
  );
}
