import type { FilesCell } from "../../api/gen/model";
import { openManualSearch } from "../../manual/sheet-state";
import { Button } from "../../ui/button";
import { Data } from "../../ui/data";
import { PopoverClose } from "../../ui/popover";
import { StateChip } from "../cell-state";
import { CellFacts } from "../page/cell-facts";
import { type MatrixShown, anyCut, cellScope, fileOf } from "../page/matrix-model";
import { nameOf } from "../paths";
import type { Column, LevelTarget } from "./model";

/** One cell of an Item, with what names it. */
export type PoppedCell = {
  readonly code: string;
  readonly column: Column;
  readonly target: LevelTarget;
  readonly cell: FilesCell;
};

/** "S01E02 Director's Cut 2160p HDR", or without the cut under any cut. */
export const cellLabel = ({ code, column, target }: Omit<PoppedCell, "cell">) =>
  column.edition === anyCut ? `${code} ${target.name}` : `${code} ${column.name} ${target.name}`;

/**
 * What a cell's popover shows: its state, its file or download, or why it
 * failed, and Manual search for the cell, which also closes the popover.
 */
export function CellDetail({ popped, shown }: { popped: PoppedCell; shown: MatrixShown }) {
  const { cell } = popped;
  const file = fileOf(cell);
  return (
    <div className="flex flex-col items-start gap-2">
      <span className="font-title text-text">{cellLabel(popped)}</span>
      <StateChip state={cell.state} />
      <CellFacts cell={cell} grabs={shown.grabs} workId={shown.work.id} />
      {file !== null && (
        <span className="break-all text-small text-muted">
          <Data>{nameOf(file.path)}</Data>
        </span>
      )}
      <PopoverClose
        render={
          <Button
            size="small"
            onClick={() => {
              openManualSearch({ workId: shown.work.id, scope: cellScope(cell) });
            }}
          >
            Manual search
          </Button>
        }
      />
    </div>
  );
}
