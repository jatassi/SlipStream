import { type InfiniteData, type QueryKey, infiniteQueryOptions } from "@tanstack/react-query";

import {
  getListNotificationsQueryKey,
  listNotifications,
} from "../api/gen/query/notifications/notifications";
import type { FeedPage, FeedRowView } from "./feed";

// Each feed's keys extend its list's path, so one refresh of the path reaches both.

/** The Admin bell's unread count reads the newest row alone. */
export const unreadParams = { limit: 1 } as const;

export const unreadKey = getListNotificationsQueryKey(unreadParams);

const pageSize = 30;

type List<Row> = (
  params: { limit: number; before?: number },
  options: { signal: AbortSignal },
) => Promise<{ readonly rows: readonly Row[]; readonly before: number | null }>;

/** A feed's rows, newest first, a page at a time, kept under its list's path. */
export function feedPages<Row>(path: QueryKey, list: List<Row>, view: (row: Row) => FeedRowView) {
  return infiniteQueryOptions<FeedPage, Error, InfiniteData<FeedPage>, QueryKey, number | null>({
    queryKey: [...path, "pages"],
    queryFn: async ({ pageParam, signal }) => {
      const page = await list(
        pageParam === null ? { limit: pageSize } : { limit: pageSize, before: pageParam },
        { signal },
      );
      return { rows: page.rows.map(view), before: page.before };
    },
    initialPageParam: null,
    getNextPageParam: (page) => page.before,
  });
}

export const feedQuery = feedPages(getListNotificationsQueryKey(), listNotifications, (row) => ({
  seq: row.seq,
  at: row.at,
  title: row.title,
  line: row.line,
  unread: row.unread === true,
  link: row.link === null ? null : { kind: "page", href: row.link },
}));
