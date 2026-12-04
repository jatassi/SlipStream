import { type QueryClient, useSuspenseQueries } from "@tanstack/react-query";

import type { TrashOffered, TrashQualityProfiles, TrashTypeAppApp } from "../api/gen/model";
import {
  getGetTrashGuidesSuspenseQueryOptions,
  getListTrashQualityProfilesQueryKey,
  getListTrashQualityProfilesSuspenseQueryOptions,
  listTrashQualityProfiles,
  useGetTrashGuidesSuspense,
} from "../api/gen/query/trash/trash";
import { freshQuery } from "../api/query-client";

/** The app whose TRaSH Guides data a Content Type reads. */
export type TrashApp = TrashTypeAppApp;

export const qualityProfilesOptions = (app: TrashApp) =>
  getListTrashQualityProfilesSuspenseQueryOptions({ app });

/** The app each enabled Content Type reads TRaSH Guides' data for, by Content Type id. */
export function useTrashApps(): ReadonlyMap<string, TrashApp> {
  const { apps } = useGetTrashGuidesSuspense().data;
  return new Map(apps.map(({ contentType, app }) => [contentType, app]));
}

/** Where the library stands against TRaSH Guides, and the quality profiles each enabled type's app offers. */
export async function loadTrashApps(queryClient: QueryClient) {
  const { apps } = await freshQuery(queryClient, getGetTrashGuidesSuspenseQueryOptions());
  await Promise.all(
    [...new Set(apps.map(({ app }) => app))].map((app) =>
      freshQuery(queryClient, qualityProfilesOptions(app)),
    ),
  );
}

/** Each app's offered quality profiles, in the order the apps are given. */
export const useQualityProfiles = (apps: readonly TrashApp[]): TrashQualityProfiles[] =>
  useSuspenseQueries({
    queries: apps.map((app) => ({
      queryKey: getListTrashQualityProfilesQueryKey({ app }),
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        listTrashQualityProfiles({ app }, { signal }),
    })),
  }).map((query) => query.data);

/** An offered quality profile and the TRaSH Guides group it's listed under. */
export type Offered = TrashOffered & { readonly group: string };

/** Every offered quality profile, in TRaSH Guides' group order and by name within a group. */
export const offeredIn = (list: TrashQualityProfiles): Offered[] =>
  list.groups.flatMap((group) =>
    group.qualityProfiles.map((one) => ({ ...one, group: group.group })),
  );
