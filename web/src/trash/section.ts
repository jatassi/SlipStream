import { getListNamingSuspenseQueryOptions } from "../api/gen/query/naming/naming";
import {
  getListProfilesSuspenseQueryOptions,
  getListQualitiesSuspenseQueryOptions,
  getListTargetsSuspenseQueryOptions,
} from "../api/gen/query/targets/targets";
import { getListTasksSuspenseQueryOptions } from "../api/gen/query/tasks/tasks";
import {
  getListTrashReviewsSuspenseQueryOptions,
  getListTrashTrackingSuspenseQueryOptions,
} from "../api/gen/query/trash/trash";
import { getListContentTypesSuspenseQueryOptions } from "../api/gen/query/works/works";
import { ensureQuery, freshQuery } from "../api/query-client";
import type { SettingsSection } from "../settings/section";
import { loadTrashApps } from "./api";
import { lastUpdateOptions } from "./last-update";
import { TrashGuidesSection } from "./page";

export const trashGuidesSection: SettingsSection = {
  id: "trash-guides",
  label: "TRaSH Guides",
  load: async (queryClient) => {
    await Promise.all([
      loadTrashApps(queryClient),
      ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
      freshQuery(queryClient, getListTrashTrackingSuspenseQueryOptions()),
      freshQuery(queryClient, getListTrashReviewsSuspenseQueryOptions()),
      freshQuery(queryClient, getListTargetsSuspenseQueryOptions()),
      freshQuery(queryClient, getListProfilesSuspenseQueryOptions()),
      freshQuery(queryClient, getListNamingSuspenseQueryOptions()),
      freshQuery(queryClient, getListTasksSuspenseQueryOptions()),
      freshQuery(queryClient, lastUpdateOptions()),
      ensureQuery(queryClient, getListQualitiesSuspenseQueryOptions()),
    ]);
  },
  component: TrashGuidesSection,
};
