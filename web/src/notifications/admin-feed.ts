import {
  listNotifications,
  markNotificationsSeen,
} from "../api/gen/query/notifications/notifications";
import { getGetTaskQueryKey, getTask } from "../api/gen/query/tasks/tasks";
import { adoptSeen } from "../live/adopt-notifications";
import type { Feed } from "./feed";
import { feedQuery, unreadKey, unreadParams } from "./feed-keys";

/** Keep history for, which Housekeeping holds as its Tuning. */
const keepKey = "history.keepFor";

async function keptFor({ signal }: { signal: AbortSignal }) {
  const { tuning } = await getTask("housekeeping", { signal });
  const keep = tuning.find((field) => field.key === keepKey);
  if (keep?.kind !== "duration") {
    throw new Error("Housekeeping has no Keep history for");
  }
  return keep.value;
}

/** The Admin's bell: every event the bell's settings choose. */
export const adminFeed: Feed = {
  unread: {
    queryKey: unreadKey,
    queryFn: ({ signal }) => listNotifications(unreadParams, { signal }),
    select: (feed) => feed.unread ?? 0,
  },
  pages: feedQuery,
  seen: async (queryClient, through) => {
    await markNotificationsSeen({ through });
    adoptSeen(queryClient);
  },
  keptFor: {
    queryKey: [...getGetTaskQueryKey("housekeeping"), keepKey],
    queryFn: keptFor,
  },
};
