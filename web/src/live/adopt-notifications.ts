import type { QueryClient } from "@tanstack/react-query";

import type {
  ConnectionsOutputBody,
  NotificationsBell,
  NotificationsFeed,
  NotificationsConnection,
  NotificationsMine,
  NotificationsMyConnection,
  NotificationsMyEmail,
  NotificationsMyFeed,
  SettingsOutputBody,
} from "../api/gen/model";
import {
  getGetNotificationBellQueryKey,
  getGetNotificationConnectionQueryKey,
  getGetNotificationSettingsQueryKey,
  getListMyConnectionsQueryKey,
  getListMyNotificationsQueryKey,
  getListNotificationConnectionsQueryKey,
} from "../api/gen/query/notifications/notifications";
import { unreadKey } from "../notifications/feed-keys";

type Connections = ConnectionsOutputBody;

const byName = (a: { name: string }, b: { name: string }) => a.name.localeCompare(b.name);

/** The portal bell's count: the first row of a Member's list. */
export const myUnreadKey = getListMyNotificationsQueryKey({ limit: 1 });

// A save answers with what it wrote, so the section shows it at once rather
// than after notifications.changed refetches it.

export function adoptConnection(queryClient: QueryClient, saved: NotificationsConnection) {
  queryClient.setQueryData(getGetNotificationConnectionQueryKey(saved.id), saved);
  queryClient.setQueryData<Connections>(
    getListNotificationConnectionsQueryKey(),
    (list) =>
      list && {
        connections: [...list.connections.filter((shown) => shown.id !== saved.id), saved].toSorted(
          byName,
        ),
      },
  );
}

export function dropConnection(queryClient: QueryClient, id: string) {
  queryClient.setQueryData<Connections>(
    getListNotificationConnectionsQueryKey(),
    (list) => list && { connections: list.connections.filter((shown) => shown.id !== id) },
  );
  queryClient.removeQueries({ queryKey: getGetNotificationConnectionQueryKey(id) });
}

export function adoptBell(queryClient: QueryClient, saved: NotificationsBell) {
  queryClient.setQueryData(getGetNotificationBellQueryKey(), saved);
}

export function adoptNotificationSettings(queryClient: QueryClient, saved: SettingsOutputBody) {
  queryClient.setQueryData(getGetNotificationSettingsQueryKey(), saved);
}

/** The Admin's cursor moved past every row, so the bell reads 0 before notifications.seen refetches it. */
export function adoptSeen(queryClient: QueryClient) {
  queryClient.setQueryData<NotificationsFeed>(unreadKey, (feed) => feed && { ...feed, unread: 0 });
}

/** The Member's mark moved past every row, so the portal bell reads 0 before notifications.my-changed refetches it. */
export function adoptMySeen(queryClient: QueryClient) {
  queryClient.setQueryData<NotificationsMyFeed>(
    myUnreadKey,
    (feed) => feed && { ...feed, unread: 0 },
  );
}

export function adoptMine(queryClient: QueryClient, email: NotificationsMyEmail) {
  queryClient.setQueryData<NotificationsMine>(
    getListMyConnectionsQueryKey(),
    (mine) => mine && { ...mine, email },
  );
}

export function adoptMyConnection(queryClient: QueryClient, got: NotificationsMyConnection) {
  queryClient.setQueryData<NotificationsMine>(
    getListMyConnectionsQueryKey(),
    (mine) =>
      mine && {
        ...mine,
        connections: [...mine.connections.filter((shown) => shown.id !== got.id), got].toSorted(
          byName,
        ),
      },
  );
}

export function dropMyConnection(queryClient: QueryClient, id: string) {
  queryClient.setQueryData<NotificationsMine>(
    getListMyConnectionsQueryKey(),
    (mine) => mine && { ...mine, connections: mine.connections.filter((shown) => shown.id !== id) },
  );
}
