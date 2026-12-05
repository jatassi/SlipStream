import {
  getGetNotificationBellQueryKey,
  getGetNotificationSettingsQueryKey,
  getListMyConnectionsQueryKey,
  getListNotificationConnectionsQueryKey,
} from "../api/gen/query/notifications/notifications";
import { unreadKey } from "../notifications/feed-keys";
import { everyPath } from "./refresh";
import type { LiveEffects } from "./types";

const everyFeed = everyPath(/^\/api\/v1\/notifications\/feed$/u);
const everyMyFeed = everyPath(/^\/api\/v1\/account\/notifications$/u);
const everyConnection = everyPath(/^\/api\/v1\/notifications\/connections\/[^/]+$/u);

/** The bells' feeds and counts, and the connections and settings of the Notifications section and Your Account. */
export const notificationEffects = {
  "notifications.changed": ({ feed, connections }, { refresh }) => {
    if (feed) {
      refresh(everyFeed);
    }
    if (connections) {
      refresh({ queryKey: getListNotificationConnectionsQueryKey() });
      refresh(everyConnection);
      refresh({ queryKey: getGetNotificationSettingsQueryKey() });
      refresh({ queryKey: getGetNotificationBellQueryKey() });
    }
  },
  "notifications.seen": (_data, { refresh }) => {
    refresh({ queryKey: unreadKey });
  },
  "notifications.my-changed": ({ feed, connections }, { refresh }) => {
    if (feed) {
      refresh(everyMyFeed);
    }
    if (connections) {
      refresh({ queryKey: getListMyConnectionsQueryKey() });
    }
  },
} satisfies Pick<
  LiveEffects,
  "notifications.changed" | "notifications.seen" | "notifications.my-changed"
>;
