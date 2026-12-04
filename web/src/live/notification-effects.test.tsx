import { expect, test } from "vitest";

import {
  getListMyConnectionsQueryKey,
  getListMyNotificationsQueryKey,
  getListNotificationConnectionsQueryKey,
} from "../api/gen/query/notifications/notifications";
import { unreadKey } from "../notifications/feed-keys";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";
import { myUnreadKey } from "./adopt-notifications";
import type { LiveEvent } from "./types";

test.each<[LiveEvent, Record<string, boolean>]>([
  [
    { event: "notifications.my-changed", data: { feed: true, connections: false } },
    { myCount: true, myPage: true, mine: false, adminCount: false, adminConnections: false },
  ],
  [
    { event: "notifications.my-changed", data: { feed: false, connections: true } },
    { myCount: false, myPage: false, mine: true, adminCount: false, adminConnections: false },
  ],
  [
    { event: "history.cleared", data: {} },
    { myCount: true, myPage: true, mine: false, adminCount: false, adminConnections: false },
  ],
])("%o refreshes %o", async (sent, want) => {
  const server = liveServer();
  const app = renderApp({ path: "/nodes", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    myCount: myUnreadKey,
    myPage: getListMyNotificationsQueryKey({ limit: 30, before: 41 }),
    mine: getListMyConnectionsQueryKey(),
    adminCount: unreadKey,
    adminConnections: getListNotificationConnectionsQueryKey(),
  });

  server.clients[0]?.send(sent);
  await expect.poll(invalidated).toEqual(want);
});
