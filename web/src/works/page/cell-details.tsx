import type { FilesCell } from "../../api/gen/model";
import { openManualSearch } from "../../manual/sheet-state";
import { Button } from "../../ui/button";
import { Data } from "../../ui/data";
import { Fact, Facts } from "../../ui/facts";
import { PopoverClose } from "../../ui/popover";
import type { SeasonDetail } from "../../ui/work";
import { folderOf, nameOf } from "../paths";
import { type CellView, type MatrixShown, anyCut, cellScope, fileOf } from "./matrix-model";

const list = new Intl.ListFormat("en", { type: "conjunction" });

function FileFacts({ path, others }: { path: string; others: readonly string[] }) {
  return (
    <Facts look="inline">
      <Fact label="File">
        <Data>{nameOf(path)}</Data>
      </Fact>
      <Fact label="Folder">
        <Data>{folderOf(path)}</Data>
      </Fact>
      <Fact label="Also used for">
        {others.length === 0 ? "Nothing else" : list.format(others)}
      </Fact>
    </Facts>
  );
}

/** A held file's details in the matrix's cell popover: where it is, what else it fills, and Manual search. */
export function cellDetails(view: CellView, shown: MatrixShown): SeasonDetail | null {
  const { cell } = view;
  const file = cell === undefined ? null : fileOf(cell);
  if (cell === undefined || file === null) {
    return null;
  }
  const others = (shown.files.find(({ id }) => id === file.id)?.fills ?? [])
    .filter((fill) => fill.targetId !== cell.targetId || fill.edition !== cell.edition)
    .map((fill) =>
      fill.edition === anyCut
        ? shown.targetName(fill.targetId)
        : `${shown.cutName(fill.edition)} ${shown.targetName(fill.targetId)}`,
    );
  return {
    label: `Details of ${view.target.name}`,
    content: (
      <div className="flex flex-col items-start gap-3">
        <FileFacts path={file.path} others={others} />
        <PopoverClose
          render={
            <Button
              size="small"
              onClick={() => {
                openManualSearch({
                  workId: shown.work.id,
                  scope: cellScope(cell satisfies FilesCell),
                });
              }}
            >
              Manual search
            </Button>
          }
        />
      </div>
    ),
  };
}
