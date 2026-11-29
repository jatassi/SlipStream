import { type QueryClient, infiniteQueryOptions } from "@tanstack/react-query";

import type { ListRequestsView } from "../api/gen/model";
import {
  getGetRequestSettingsSuspenseQueryOptions,
  getListRequestsQueryKey,
  listRequests,
  useGetRequestSettingsSuspense,
} from "../api/gen/query/requests/requests";
import { ensureQuery } from "../api/query-client";

// The key extends the generated one, so requests.changed refreshes every page loaded.

/** One view of the queue, a page at a time, each page with the count of every view. */
export const queueQuery = (view: ListRequestsView) =>
  infiniteQueryOptions({
    queryKey: [...getListRequestsQueryKey({ view }), "pages"],
    queryFn: ({ pageParam, signal }) =>
      listRequests({ view, ...(pageParam !== "" && { cursor: pageParam }) }, { signal }),
    initialPageParam: "",
    getNextPageParam: (page) => page.next,
  });

export const loadQueue = (queryClient: QueryClient, view: ListRequestsView) =>
  queryClient.infiniteQuery({ ...queueQuery(view), staleTime: "static" });

export const loadQueueSettings = (queryClient: QueryClient) =>
  ensureQuery(queryClient, getGetRequestSettingsSuspenseQueryOptions());

/** Whether Members may ask, and "Mark a Request Delayed after" in seconds. */
export function useQueueSettings(): { open: boolean; delayedAfter: number } {
  const { settings } = useGetRequestSettingsSuspense().data;
  const open = settings.find((field) => field.key === "requests.open");
  const after = settings.find((field) => field.key === "requests.delayedAfter");
  if (open?.kind !== "switch" || after?.kind !== "duration") {
    throw new Error("The Requests settings lack Take Requests or the Delayed time");
  }
  return { open: open.value, delayedAfter: after.value };
}
