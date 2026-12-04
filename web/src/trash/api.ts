import { useSuspenseQueries } from "@tanstack/react-query";

import type { TrashOffered, TrashQualityProfiles } from "../api/gen/model";
import {
  getListTrashQualityProfilesQueryKey,
  getListTrashQualityProfilesSuspenseQueryOptions,
  listTrashQualityProfiles,
} from "../api/gen/query/trash/trash";
import type { TrashApp } from "./words";

export const qualityProfilesOptions = (app: TrashApp) =>
  getListTrashQualityProfilesSuspenseQueryOptions({ app });

/** Each app's offered quality profiles, in the order the apps are given. */
export const useQualityProfiles = (apps: readonly TrashApp[]): TrashQualityProfiles[] =>
  useSuspenseQueries({
    queries: apps.map((app) => ({
      queryKey: getListTrashQualityProfilesQueryKey({ app }),
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        listTrashQualityProfiles({ app }, { signal }),
    })),
  }).map((query) => query.data);

/** Every offered quality profile, in TRaSH Guides' group order and by name within a group. */
export const offeredIn = (list: TrashQualityProfiles): TrashOffered[] =>
  list.groups.flatMap((group) => group.qualityProfiles);
