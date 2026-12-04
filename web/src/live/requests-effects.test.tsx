import { QueryObserver } from "@tanstack/react-query";
import { expect, onTestFinished, test } from "vitest";

import { getGetHomeQueryKey } from "../api/gen/query/home/home";
import {
  getGetMemberRequestsQueryKey,
  getGetMemberWorkQueryKey,
  getGetMyRequestQueryKey,
  getGetMyRequestsStatusQueryKey,
  getGetRequestQueryKey,
  getListMemberLibraryQueryKey,
  getListMyRequestsQueryKey,
  getListRequestUsageQueryKey,
  getListRequestsQueryKey,
  getSearchRequestableQueryKey,
} from "../api/gen/query/requests/requests";
import { getGetCountsQueryKey } from "../api/gen/query/shell/shell";
import { cinema } from "../test/library";
import { liveServer, seeded, synced } from "../test/live-server";
import { renderApp } from "../test/render-app";

const request = "0199f3c0-1111-7000-8000-00000000a001";
const sam = "0199f3c0-5555-7000-8000-000000000001";

const admin = ["queue", "detail", "usage", "account", "counts", "home"] as const;
const member = ["status", "mine", "one"] as const;

// A Work the library holds by its answer, one it holds since the caller's own
// Request added it, and one outside the library, whose read spends a search.
const held = getGetMemberWorkQueryKey(cinema.id, "salt-road");
const requested = getGetMemberWorkQueryKey(cinema.id, "meadowlark");
const outside = getGetMemberWorkQueryKey(cinema.id, "fifth");
const mine = getListMyRequestsQueryKey({ scope: "mine", view: "in-progress" });

// The three Member Work reads with their answers, and the caller's own
// in-progress Request naming the requested one, read as seeded does.
function seededWorks({ queryClient }: ReturnType<typeof renderApp>) {
  const works = { held, requested, outside };
  queryClient.setQueryData(mine, {
    counts: null,
    rows: [{ contentType: cinema.id, key: "meadowlark", workId: request }],
  });
  queryClient.setQueryData(held, { inLibrary: true });
  queryClient.setQueryData(requested, { inLibrary: false });
  queryClient.setQueryData(outside, { inLibrary: false });
  const before = Object.fromEntries(
    Object.entries(works).map(([name, key]) => [
      name,
      queryClient.getQueryState(key)?.dataUpdateCount,
    ]),
  );
  return () =>
    Object.fromEntries(
      Object.entries(works).map(([name, key]) => {
        const state = queryClient.getQueryState(key);
        return [name, state?.isInvalidated === true || state?.dataUpdateCount !== before[name]];
      }),
    );
}

test.each([
  { event: "requests.changed", admin: true, member: false, works: false, library: false },
  { event: "requests.my-changed", admin: false, member: true, works: true, library: false },
  { event: "requests.listed", admin: false, member: true, works: true, library: false },
  { event: "files.ready-changed", admin: false, member: false, works: true, library: true },
  {
    event: "media-servers.my-access-changed",
    admin: false,
    member: false,
    works: true,
    library: false,
  },
] as const)(
  "$event refreshes the Admin's reads: $admin, a Member's: $member, held Works: $works, the library: $library",
  async (c) => {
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
      mine: getListMyRequestsQueryKey({ scope: "mine", view: "pending" }),
      one: getGetMyRequestQueryKey(request),
      search: getSearchRequestableQueryKey({ query: "salt" }),
      library: getListMemberLibraryQueryKey({ sort: "added" }),
    });
    const refetched = seededWorks(app);

    server.clients[0]?.send({ event: c.event, data: { serverIds: [] } });
    await expect
      .poll(() => ({ ...invalidated(), ...refetched() }))
      .toEqual({
        ...Object.fromEntries(admin.map((k) => [k, c.admin])),
        ...Object.fromEntries(member.map((k) => [k, c.member])),
        search: false,
        library: c.library,
        held: c.works,
        requested: c.works,
        outside: false,
      });
  },
);

test("a Work read the caller's new Request added reads again once that Request reaches their lists", async () => {
  const server = liveServer();
  const app = renderApp({ path: "/library", handlers: server.handlers });
  await synced(app);
  const work = getGetMemberWorkQueryKey(cinema.id, "pine-hollow");
  app.queryClient.setQueryData(mine, { counts: null, rows: [] });
  app.queryClient.setQueryData(work, { inLibrary: false });
  const lists = new QueryObserver(app.queryClient, {
    queryKey: mine,
    queryFn: () => ({
      counts: null,
      rows: [{ contentType: cinema.id, key: "pine-hollow", workId: request }],
    }),
    staleTime: Infinity,
  });
  const stop = lists.subscribe(() => {
    // Subscribed only so the lists refetch as the portal's do.
  });
  onTestFinished(stop);

  server.clients[0]?.send({ event: "requests.my-changed", data: {} });
  await expect.poll(() => app.queryClient.getQueryState(work)?.isInvalidated).toBe(true);
});
