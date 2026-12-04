import type { QueryClient, QueryFilters } from "@tanstack/react-query";

import type { RequestsMemberPage } from "../api/gen/model";
import { getGetHomeQueryKey } from "../api/gen/query/home/home";
import {
  getGetMemberWorkQueryKey,
  getListMyRequestsQueryKey,
} from "../api/gen/query/requests/requests";
import { getGetCountsQueryKey } from "../api/gen/query/shell/shell";
import { everyPath, refresh } from "./refresh";
import type { LiveEffects } from "./types";

const everyRequestRead = everyPath(/^\/api\/v1\/requests(\/|$)/u);
const everyAccountRequestRead = everyPath(/^\/api\/v1\/accounts\/[^/]+\/requests$/u);
const memberRequestReads = everyPath(/^\/api\/v1\/account\/requests(\/(?!search$)[^/]+)?$/u);
const memberWork = /^\/api\/v1\/account\/works\/[^/]+\/[^/]+$/u;

const inLibrary = (data: unknown) =>
  typeof data === "object" && data !== null && "inLibrary" in data && data.inLibrary === true;

/**
 * Each cached Member Work read the library holds: its answer says so, or the
 * caller's own Requests carry a Work for it, as they do right after a Request
 * from its page adds the Work. Any other refetch would spend a search.
 */
export function heldMemberWorks(queryClient: QueryClient): QueryFilters {
  const requested = new Set<string>(
    queryClient
      .getQueriesData<RequestsMemberPage>({
        queryKey: getListMyRequestsQueryKey({ scope: "mine" }),
      })
      .flatMap(([, page]) => page?.rows ?? [])
      .filter((row) => row.workId !== null)
      .map((row) => getGetMemberWorkQueryKey(row.contentType, row.key)[0]),
  );
  return {
    predicate: ({ queryKey: [path], state }) =>
      typeof path === "string" &&
      memberWork.test(path) &&
      (inLibrary(state.data) || requested.has(path)),
  };
}

/**
 * A Member's Requests, then the held Works their fresh lists name, so a
 * Work that the caller's new Request added, or that they now follow,
 * reads again.
 */
const memberReads = (_data: unknown, { queryClient }: { queryClient: QueryClient }) => {
  void refresh(queryClient, memberRequestReads).then(() =>
    refresh(queryClient, heldMemberWorks(queryClient)),
  );
};

/**
 * An Admin's queue, counts, Home lines and each Account's use of its limit
 * follow requests.changed. A Member's Requests, status and the Works the
 * library holds follow the other two, and a search never refetches, since
 * each one spends a search.
 */
export const requestEffects = {
  "requests.changed": (_data, { refresh: again }) => {
    again(everyRequestRead);
    again(everyAccountRequestRead);
    again({ queryKey: getGetCountsQueryKey() });
    again({ queryKey: getGetHomeQueryKey() });
  },
  "requests.my-changed": memberReads,
  "requests.listed": memberReads,
} satisfies Pick<LiveEffects, "requests.changed" | "requests.my-changed" | "requests.listed">;
