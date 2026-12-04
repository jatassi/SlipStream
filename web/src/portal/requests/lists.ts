import { type QueryClient, infiniteQueryOptions } from "@tanstack/react-query";

import type {
  ListMyRequestsScope,
  ListMyRequestsSort,
  ListMyRequestsView,
  RequestsMemberCounts,
  RequestsMemberPage,
} from "../../api/gen/model";
import {
  getListMyRequestsQueryKey,
  getListMyRequestsSuspenseQueryOptions,
  listMyRequests,
} from "../../api/gen/query/requests/requests";
import { getListContentTypesSuspenseQueryOptions } from "../../api/gen/query/works/works";
import { ensureQuery } from "../../api/query-client";
import { memberStatus } from "../context";

/** Requests' views, as tabs left to right. */
export const requestViews = [
  { view: "pending", label: "Pending", count: "pending", none: "Nothing is Pending." },
  {
    view: "in-progress",
    label: "In progress",
    count: "inProgress",
    none: "Nothing is in progress.",
  },
  { view: "available", label: "Available", count: "available", none: "Nothing is Available." },
  { view: "denied", label: "Denied", count: "denied", none: "Nothing is Denied." },
] as const satisfies readonly {
  view: ListMyRequestsView;
  label: string;
  count: keyof RequestsMemberCounts;
  none: string;
}[];

export type RequestView = (typeof requestViews)[number];

export const requestView = (view: ListMyRequestsView): RequestView => {
  const found = requestViews.find((each) => each.view === view);
  if (found === undefined) {
    throw new Error(`${view} isn't a Requests view`);
  }
  return found;
};

/** The order the page opens on the first view with anything in it. */
const opening = ["in-progress", "pending", "available", "denied"] as const;

export const sorts = [
  { value: "newest", label: "Newest" },
  { value: "recently-available", label: "Recently available" },
  { value: "title", label: "Title" },
] as const satisfies readonly { value: ListMyRequestsSort; label: string }[];

export type RequestsParams = {
  readonly scope: ListMyRequestsScope;
  readonly view: ListMyRequestsView;
  readonly sort: ListMyRequestsSort;
};

/** What the address names; the page settles the rest. */
export type Asked = { readonly [K in keyof RequestsParams]?: RequestsParams[K] | undefined };

// The key extends the generated one, so a Member's live events start every loaded page again.

/** The Requests of one view, 50 to a page. */
export const requestPages = (params: RequestsParams) =>
  infiniteQueryOptions({
    queryKey: [...getListMyRequestsQueryKey(params), "pages"],
    queryFn: ({ pageParam, signal }) =>
      listMyRequests({ ...params, ...(pageParam !== "" && { cursor: pageParam }) }, { signal }),
    initialPageParam: "",
    getNextPageParam: (page: RequestsMemberPage) => page.next,
  });

/** The caller's own counts, from the list the portal's Requests index already reads. */
const mineCounts = () =>
  getListMyRequestsSuspenseQueryOptions({ scope: "mine", view: "in-progress" });

export function countsOf({ counts }: RequestsMemberPage): RequestsMemberCounts {
  if (counts === null) {
    throw new Error("a list of the caller's own Requests carries their counts");
  }
  return counts;
}

/** The first view with anything of the caller's in it, In progress when nothing is. */
export const firstView = (counts: RequestsMemberCounts): ListMyRequestsView =>
  opening.find((view) => counts[requestView(view).count] > 0) ?? "in-progress";

/** Loads what Requests draws and settles the view it opens on. */
export async function loadRequests(
  queryClient: QueryClient,
  asked: Asked,
): Promise<RequestsParams> {
  const [page] = await Promise.all([
    ensureQuery(queryClient, mineCounts()),
    ensureQuery(queryClient, memberStatus()),
    ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
  ]);
  const params: RequestsParams = {
    scope: asked.scope ?? "mine",
    view: asked.view ?? firstView(countsOf(page)),
    sort: asked.sort ?? "newest",
  };
  await queryClient.infiniteQuery({ ...requestPages(params), staleTime: "static" });
  return params;
}
