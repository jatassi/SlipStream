import type { ReactNode } from "react";

import { StateSquare } from "../../ui/state-square";
import { statusMarks } from "../../ui/state-marks";
import type { SeasonColumn } from "../../ui/work";
import { type MatrixShown, anyCut } from "../page/matrix-model";
import { CellDetail, type PoppedCell, cellLabel } from "./cell-detail";
import type { Column, ItemView, LevelTarget } from "./model";
import type { LevelRow } from "./rows";

/** A cut this Item hasn't been seen in, while others in its level have: one dotted line. */
function Unseen({ code, column }: { code: string; column: Column }) {
  return (
    <span className="flex h-5 items-center">
      <span aria-hidden="true" className="w-full border-t-2 border-dotted border-faint" />
      <span className="sr-only">
        {code} {column.name}, no release yet
      </span>
    </span>
  );
}

function poppedOf(
  view: ItemView,
  at: number,
  column: Column,
  target: { readonly at: number; readonly target: LevelTarget },
): PoppedCell | "unseen" | undefined {
  const group = view.groups[at];
  if (group === undefined || group.kind === "unseen") {
    return "unseen";
  }
  const cell = group.cells[target.at];
  return cell === undefined ? undefined : { code: view.code, column, target: target.target, cell };
}

function cellOf(
  row: LevelRow,
  popped: PoppedCell | "unseen" | undefined,
  column: Column,
): ReactNode {
  if (row.kind !== "item" || popped === undefined) {
    return null;
  }
  if (popped === "unseen") {
    return <Unseen code={row.view.code} column={column} />;
  }
  const quiet = row.view.quiet || row.view.withdrawn;
  return (
    <span className="inline-flex items-center gap-1.5">
      <StateSquare state={popped.cell.state} quiet={quiet} />
      <span className={quiet ? "text-muted" : "text-text"}>
        {statusMarks[popped.cell.state].word}
      </span>
    </span>
  );
}

/**
 * A level's columns: each Edition's Targets in Profile order, each cell its
 * state with its details in a popover, or one quiet column for an Edition
 * the level has seen no release of.
 */
export function levelColumns(
  columns: readonly Column[],
  targets: readonly LevelTarget[],
  shown: MatrixShown,
): SeasonColumn<LevelRow>[] {
  return columns.flatMap((column, at): SeasonColumn<LevelRow>[] => {
    if (!column.seen) {
      return [
        {
          id: column.edition,
          header:
            column.edition === anyCut ? (
              "No release yet"
            ) : (
              <span className="flex flex-col">
                <span>{column.name}</span> <span>No release yet</span>
              </span>
            ),
          cell: () => null,
        },
      ];
    }
    return targets.map((target, targetAt) => {
      const popped = (row: LevelRow) =>
        row.kind === "item" ? poppedOf(row.view, at, column, { at: targetAt, target }) : undefined;
      return {
        id: `${column.edition} ${target.id}`,
        header: column.edition === anyCut ? target.name : `${column.name} ${target.name}`,
        cell: (row) => cellOf(row, popped(row), column),
        detail: (row) => {
          const cell = popped(row);
          return cell === undefined || cell === "unseen"
            ? null
            : {
                label: cellLabel(cell),
                content: <CellDetail popped={cell} shown={shown} />,
                hover: true,
              };
        },
      };
    });
  });
}
