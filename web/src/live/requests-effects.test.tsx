import { expect, test } from "vitest";

import { getGetHomeQueryKey } from "../api/gen/query/home/home";
import {
  getGetMemberRequestsQueryKey,
  getGetMyRequestQueryKey,
  getGetMyRequestsStatusQueryKey,
  getGetRequestQueryKey,
  getListMyRequestsQueryKey,
  getListRequestUsageQueryKey,
  getListRequestsQueryKey,
  getSearchRequestableQueryKey,
} from "../api/gen/query/requests/requests";
import { getGetCountsQueryKey } from "../api/gen/query/shell/shell";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

const request = "0199f3c0-1111-7000-8000-00000000a001";
const sam = "0199f3c0-5555-7000-8000-000000000001";

const admin = {
  queue: false,
  detail: false,
  usage: false,
  account: false,
  counts: false,
  home: false,
};
const member = { status: false, mine: false, one: false };

test.each([
  { event: "requests.changed", admin: true, member: false },
  { event: "requests.my-changed", admin: false, member: true },
  { event: "requests.listed", admin: false, member: true },
] as const)("$event refreshes the Admin's reads: $admin, a Member's: $member", async (c) => {
  const server = liveServer();
  const app = renderApp({ path: "/library", handlers: server.handlers });
  await synced(app);
  const invalidated = seeded(app, {
    queue: getListRequestsQueryKey({ view: "pending" }),
    detail: getGetRequestQueryKey(request),
    usage: getListRequestUsageQueryKey(),
    account: getGetMemberRequestsQueryKey(sam),
    counts: getGetCountsQueryKey(),
    home: getGetHomeQueryKey(),
    status: getGetMyRequestsStatusQueryKey(),
    mine: getListMyRequestsQueryKey({ scope: "mine" }),
    one: getGetMyRequestQueryKey(request),
    search: getSearchRequestableQueryKey({ query: "salt" }),
  });

  server.clients[0]?.send({ event: c.event, data: {} });
  const want = {
    ...Object.fromEntries(Object.keys(admin).map((k) => [k, c.admin])),
    ...Object.fromEntries(Object.keys(member).map((k) => [k, c.member])),
    search: false,
  };
  await expect.poll(invalidated).toEqual(want);
});
