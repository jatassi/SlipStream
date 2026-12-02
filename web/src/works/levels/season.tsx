import { memo, useMemo, useState } from "react";

import { type Noun, countWords } from "../../format";
import { Artwork } from "../../ui/artwork";
import {
  type SeasonColumn,
  type SeasonCopy,
  type SeasonMatrix,
  SeasonSection,
  type SeasonView,
} from "../../ui/work";
import { lowered } from "../monitoring/labels";
import type { MatrixShown } from "../page/matrix-model";
import { levelColumns } from "./columns";
import { LevelMonitor, RowControls, RowMenu, type RowActions } from "./controls";
import { type HeaderActions, LevelActions, tallyWords } from "./level-header";
import type { LevelSearch } from "./level-search";
// oxlint-disable-next-line import/max-dependencies -- a season composes the kit's section, its poster, window, columns, rows and controls
import type { LevelContext, LevelView } from "./model";
import { type LevelRow, levelRows } from "./rows";
import { useWindow } from "./season-window";

/** What every season on a page shares, each the same object across a page's renders. */
export type Drawn = {
  readonly phone: boolean;
  readonly context: LevelContext;
  readonly shown: MatrixShown;
  readonly rowActions: RowActions;
  readonly headerActions: HeaderActions;
  /** Each level's search state, by level id. */
  readonly searches: ReadonlyMap<string, LevelSearch>;
  /** Whether the level opens, and noting that the Admin opened or closed it. */
  readonly opens: (level: LevelView) => boolean;
  readonly opened: (level: LevelView, open: boolean) => void;
};

const copyOf = (item: Noun): SeasonCopy => ({
  monitor: (season) => `Monitor ${season.label}`,
  strip: {
    range: (first, last) => `${first.code} to ${last.code}`,
    count: (cells, word) => `${countWords(cells, lowered(item))} · ${word}`,
  },
});

/** Each Edition by Target, with a run of unreleased Items as one sentence across them. */
function matrixOf(
  [first, ...rest]: readonly SeasonColumn<LevelRow>[],
  item: Noun,
): SeasonMatrix<LevelRow> | undefined {
  return first === undefined
    ? undefined
    : {
        episode: item.one,
        columns: [first, ...rest],
        span: (row) => (row.kind === "fold" ? row.fold.words : null),
        name: (row) => (row.kind === "fold" ? row.fold.words : `${row.code} ${row.title}`),
      };
}

/** An Item's Monitor switch, Search and menu, beside its code and title. */
function itemActions(actions: RowActions) {
  return function ItemActions(row: LevelRow) {
    return row.kind === "item" ? (
      <span className="flex items-center gap-1">
        <RowControls view={row.view} actions={actions} />
        <RowMenu view={row.view} actions={actions} />
      </span>
    ) : null;
  };
}

/** A level's season header and its drawn rows. */
const seasonOf = (
  level: LevelView,
  number: number,
  item: Noun,
  rows: readonly LevelRow[],
): SeasonView<LevelRow> => ({
  number,
  label: level.name,
  tally: tallyWords(level, lowered(item)),
  monitored: level.monitor === true,
  cells: level.strip,
  rows,
});

/**
 * One level as the kit's season: its name, tally and episode strip in the
 * header with its search state word, Monitor switch, Search and menu, and
 * its Items as matrix rows of each Edition by Target, drawn only near the
 * view. A run of unreleased Items folds into one sentence across the cells.
 */
export const LevelSeason = memo(function LevelSeason({
  level,
  number,
  drawn,
}: {
  level: LevelView;
  number: number;
  drawn: Drawn;
}) {
  const { phone, context, shown, rowActions, headerActions, searches, opens, opened } = drawn;
  const { item, source } = context.type;
  const rows = useMemo(() => levelRows(level, source), [level, source]);
  const columns = useMemo(
    () => levelColumns(level.columns, context.targets, shown),
    [level.columns, context.targets, shown],
  );
  const [open, setOpen] = useState(() => opens(level));
  const { shown: windowRows, window, rowProps } = useWindow(rows, phone, columns.length);
  return (
    <SeasonSection
      view={seasonOf(level, number, item, windowRows)}
      copy={copyOf(item)}
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        opened(level, next);
      }}
      monitor={<LevelMonitor level={level} actions={headerActions} />}
      art={phone ? undefined : <Artwork use="poster" size="row" url={level.poster} />}
      actions={
        <LevelActions
          level={level}
          phone={phone}
          search={searches.get(level.id)}
          actions={headerActions}
        />
      }
      matrix={matrixOf(columns, item)}
      rowActions={itemActions(rowActions)}
      virtual={window}
      rowProps={rowProps}
    />
  );
});
