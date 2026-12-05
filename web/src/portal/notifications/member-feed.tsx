import { Link } from "@tanstack/react-router";

import {
  getListMyNotificationsQueryKey,
  listMyNotifications,
  markMyNotificationsSeen,
} from "../../api/gen/query/notifications/notifications";
import { adoptMySeen, myUnreadKey } from "../../live/adopt-notifications";
import { Bell } from "../../notifications/bell";
import type { Feed } from "../../notifications/feed";
import { feedPages } from "../../notifications/feed-keys";
import { IconButton } from "../../ui/icon-button";

const firstRow = {
  queryKey: myUnreadKey,
  queryFn: ({ signal }: { signal: AbortSignal }) => listMyNotifications({ limit: 1 }, { signal }),
};

/** A Member's bell: the notices about their own and followed Requests. */
export const memberFeed: Feed = {
  unread: { ...firstRow, select: (feed) => feed.unread ?? 0 },
  pages: feedPages(getListMyNotificationsQueryKey(), listMyNotifications, (row) => ({
    seq: row.seq,
    at: row.at,
    title: row.title,
    line: row.line,
    unread: row.unread,
    link: row.link === null ? null : { kind: "app", to: row.link },
  })),
  seen: async (queryClient, through) => {
    await markMyNotificationsSeen({ through });
    adoptMySeen(queryClient);
  },
  keptFor: {
    queryKey: [...getListMyNotificationsQueryKey(), "keptFor"],
    queryFn: async ({ signal }) => (await firstRow.queryFn({ signal })).keptFor,
  },
  actions: (onFollow) => (
    <IconButton
      icon="sliders"
      label="Notification settings"
      render={<Link to="/portal/account" hash="notifications" />}
      onClick={onFollow}
    />
  ),
};

export function MemberBell() {
  return <Bell feed={memberFeed} />;
}
