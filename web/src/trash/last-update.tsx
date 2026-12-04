import type { ListHistoryParams } from "../api/gen/model";
import {
  getListHistorySuspenseQueryOptions,
  useListHistorySuspense,
} from "../api/gen/query/history/history";
import { HistoryRow } from "../history/history-row";
import { List } from "../ui/list";
import { Tray } from "../ui/tray";

const lastUpdate = {
  groups: ["trash"],
  kinds: ["trash_changes_applied"],
  limit: 1,
} satisfies ListHistoryParams;

export const lastUpdateOptions = () => getListHistorySuspenseQueryOptions(lastUpdate);

/** What the last update from TRaSH Guides changed, as its History entry says it. */
export function LastUpdate() {
  const [entry] = useListHistorySuspense(lastUpdate).data.entries;
  return entry === undefined ? null : (
    <Tray title="Last update">
      <List label="Last update">
        <HistoryRow entry={entry} poster={false} />
      </List>
    </Tray>
  );
}
