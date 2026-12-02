import type { WorksContentType, WorksWorkView } from "../../api/gen/model";
import { useStartSearch } from "../../grabs/search";
import { openManualSearch } from "../../manual/sheet-state";
import { useGrabNow } from "../page/grab-now";
import { searchedOf } from "../page/searched";
import type { HeaderActions } from "./level-header";
import type { useMonitorParts } from "./use-monitored";

/** A level header's actions on one Work: monitor, Search, Manual search and Grab now. */
export function useHeaderActions({
  type,
  work,
  monitor,
}: {
  type: WorksContentType;
  work: WorksWorkView;
  monitor: ReturnType<typeof useMonitorParts>;
}): HeaderActions {
  const search = useStartSearch();
  const grab = useGrabNow(work.id);
  return {
    monitor: (level, on) => {
      monitor({ levelIds: [level.id], itemIds: [], on });
    },
    search: (level) => {
      search.start(work.id, searchedOf(type, work.label), { levelIds: [level.id], itemIds: [] });
    },
    grabNow: (_, { waits }) => {
      grab.grab(waits);
    },
    manual: (level) => {
      openManualSearch({ workId: work.id, scope: { levelIds: [level.id] } });
    },
  };
}
