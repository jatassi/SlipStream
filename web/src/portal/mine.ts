import { type QueryClient, useSuspenseQueries } from "@tanstack/react-query";
import { useMemo } from "react";

import type {
  ListMyRequestsParams,
  RequestsMemberCounts,
  RequestsMemberPage,
  RequestsMemberRequest,
} from "../api/gen/model";
import { getListMyRequestsQueryKey, listMyRequests } from "../api/gen/query/requests/requests";

/** A Work by its Content Type and catalog key, built only by keyOf. */
export type WorkKey = `${string}/${string}`;

export const keyOf = (contentType: string, key: string): WorkKey => `${contentType}/${key}`;

/** The caller's own and followed Requests by Work, an active one over an ended one. */
export type MineIndex = ReadonlyMap<WorkKey, RequestsMemberRequest>;

export const noMine: MineIndex = new Map();

export type MineCounts = RequestsMemberCounts & { readonly total: number };

export type PortalMine = {
  readonly inProgress: readonly RequestsMemberRequest[];
  readonly pending: readonly RequestsMemberRequest[];
  readonly available: readonly RequestsMemberRequest[];
  readonly counts: MineCounts;
  readonly index: MineIndex;
};

function listOf(view: ListMyRequestsParams) {
  const params = { scope: "mine", ...view } as const;
  return {
    queryKey: getListMyRequestsQueryKey(params),
    queryFn: ({ signal }: { signal: AbortSignal }) => listMyRequests(params, { signal }),
  };
}

const lists = [
  listOf({ view: "available", sort: "recently-available" }),
  listOf({ view: "pending" }),
  listOf({ view: "in-progress" }),
] as const;

export const loadPortalMine = (queryClient: QueryClient): Promise<unknown> =>
  Promise.all(lists.map((list) => queryClient.query({ ...list, staleTime: "static" })));

function countsOf({ counts }: RequestsMemberPage): MineCounts {
  if (counts === null) {
    throw new Error("a list of the caller's own Requests carries their counts");
  }
  return {
    ...counts,
    total: counts.pending + counts.inProgress + counts.available + counts.denied,
  };
}

/**
 * The caller's own and followed Requests from the portal layout's lists,
 * which live updates keep fresh. The index reads In progress over Pending
 * over Available, so a Work's active Request wins.
 */
export function usePortalMine(): PortalMine {
  const [available, pending, inProgress] = useSuspenseQueries({ queries: lists });
  return useMemo(() => {
    const pages = [available.data, pending.data, inProgress.data];
    const index: MineIndex = new Map(
      pages.flatMap(({ rows }) =>
        rows.map((row) => [keyOf(row.contentType, row.key), row] as const),
      ),
    );
    return {
      inProgress: inProgress.data.rows,
      pending: pending.data.rows,
      available: available.data.rows,
      counts: countsOf(inProgress.data),
      index,
    };
  }, [available.data, pending.data, inProgress.data]);
}
