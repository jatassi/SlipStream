import { useMemo, useState } from "react";

import type { WorksContentType, WorksWorkView } from "../../api/gen/model";
import { useStartSearch } from "../../grabs/search";
import { openManualSearch } from "../../manual/sheet-state";
import { resetsWithPage } from "../../shell/store";
import { Section } from "../../ui/section";
import { useShell } from "../../ui/shell-context";
import type { MatrixShown } from "../page/matrix-model";
import type { WorkReads } from "../page/reads";
import type { RowActions } from "./controls";
// oxlint-disable-next-line import/max-dependencies -- the section composes its seasons, their actions and Item Details
import { useHeaderActions } from "./header-actions";
import { ItemDetails } from "./item-details";
import { useLevelSearches } from "./level-search";
import { type ItemView, type LevelView, levelContext, levelsOf } from "./model";
import { type Drawn, LevelSeason } from "./season";
import { useMonitorParts } from "./use-monitored";

// Which levels an Admin opened or closed, per Work, for the rest of the session.
const openedByWork = new Map<string, Map<string, boolean>>();

resetsWithPage(() => {
  openedByWork.clear();
});

function useLevels(type: WorksContentType, work: WorksWorkView, reads: WorkReads) {
  const { profile, targets, wants, cuts, cells } = reads;
  const context = useMemo(
    () => levelContext({ type, profile, targets, wants, cuts }),
    [type, profile, targets, wants, cuts],
  );
  const levels = useMemo(() => levelsOf(context, work, cells), [context, work, cells]);
  return { context, levels };
}

/**
 * A level opens as the Admin last left it this session, or while anything
 * in it is wanted and not met. The kit's season keeps its own open state
 * once shown, so unmonitoring a level doesn't fold it away.
 */
function useOpening(workId: string) {
  return useMemo(() => {
    const opened = openedByWork.get(workId) ?? new Map<string, boolean>();
    openedByWork.set(workId, opened);
    return {
      opens: (level: LevelView) => opened.get(level.id) ?? level.opens,
      opened: (level: LevelView, open: boolean) => {
        opened.set(level.id, open);
      },
    };
  }, [workId]);
}

/** An Item's view, by the Item's id. */
function viewOf(levels: readonly LevelView[], itemId: string): ItemView | undefined {
  for (const level of levels) {
    const views = [
      ...level.entries.flatMap((entry) =>
        entry.kind === "item" ? [entry.item] : entry.fold.items,
      ),
      ...level.gone,
    ];
    const view = views.find(({ item }) => item.id === itemId);
    if (view !== undefined) {
      return view;
    }
  }
  return undefined;
}

function useRowActions(type: WorksContentType, workId: string) {
  const monitor = useMonitorParts(workId);
  const search = useStartSearch();
  const [picked, setPicked] = useState<string>();
  const rowActions: RowActions = {
    monitor: (view, on) => {
      monitor({ levelIds: [], itemIds: [view.item.id], on });
    },
    search: (view) => {
      search.start(workId, { item: type.item }, { levelIds: [], itemIds: [view.item.id] });
    },
    details: (view) => {
      setPicked(view.item.id);
    },
    manual: (view) => {
      openManualSearch({ workId, scope: { itemIds: [view.item.id] } });
    },
  };
  return {
    picked,
    unpick: () => {
      setPicked(undefined);
    },
    rowActions,
    monitor,
  };
}

/**
 * A many-Item Work's levels between Needs you and Files: one kit season per
 * level, open while anything in it is wanted and not met, its Items as
 * matrix rows that each season draws only near the view.
 */
export function LevelsSection({
  type,
  work,
  reads,
  shown,
}: {
  type: WorksContentType;
  work: WorksWorkView;
  reads: WorkReads;
  shown: MatrixShown;
}) {
  const phone = useShell() === "phone";
  const { context, levels } = useLevels(type, work, reads);
  const { picked, unpick, rowActions, monitor } = useRowActions(type, work.id);
  const headerActions = useHeaderActions({ type, work, monitor });
  const searches = useLevelSearches(work.items, reads.cells.cells, reads.searching);
  const { opens, opened } = useOpening(work.id);
  const drawn: Drawn = {
    phone,
    context,
    shown,
    rowActions,
    headerActions,
    searches,
    opens,
    opened,
  };
  return (
    <Section title={type.levels[0]?.many ?? type.item.many}>
      <div className="flex flex-col gap-3">
        {levels.map((level, number) => (
          <LevelSeason key={level.id} level={level} number={number} drawn={drawn} />
        ))}
      </div>
      <ItemDetails
        type={type}
        view={picked === undefined ? undefined : viewOf(levels, picked)}
        onClose={unpick}
      />
    </Section>
  );
}
