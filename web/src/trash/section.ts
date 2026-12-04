import { getListNamingSuspenseQueryOptions } from "../api/gen/query/naming/naming";
import {
  getListProfilesSuspenseQueryOptions,
  getListQualitiesSuspenseQueryOptions,
  getListTargetsSuspenseQueryOptions,
} from "../api/gen/query/targets/targets";
import { getListTasksSuspenseQueryOptions } from "../api/gen/query/tasks/tasks";
import {
  getGetTrashGuidesSuspenseQueryOptions,
  getListTrashReviewsSuspenseQueryOptions,
  getListTrashTrackingSuspenseQueryOptions,
} from "../api/gen/query/trash/trash";
import { getListContentTypesSuspenseQueryOptions } from "../api/gen/query/works/works";
import { ensureQuery, freshQuery } from "../api/query-client";
import type { SettingsSection } from "../settings/section";
import { qualityProfilesOptions } from "./api";
import { TrashGuidesSection } from "./page";
import { trashApps } from "./words";

export const trashGuidesSection: SettingsSection = {
  id: "trash-guides",
  label: "TRaSH Guides",
  load: async (queryClient) => {
    const [{ contentTypes }] = await Promise.all([
      ensureQuery(queryClient, getListContentTypesSuspenseQueryOptions()),
      freshQuery(queryClient, getGetTrashGuidesSuspenseQueryOptions()),
      freshQuery(queryClient, getListTrashTrackingSuspenseQueryOptions()),
      freshQuery(queryClient, getListTrashReviewsSuspenseQueryOptions()),
      freshQuery(queryClient, getListTargetsSuspenseQueryOptions()),
      freshQuery(queryClient, getListProfilesSuspenseQueryOptions()),
      freshQuery(queryClient, getListNamingSuspenseQueryOptions()),
      freshQuery(queryClient, getListTasksSuspenseQueryOptions()),
      ensureQuery(queryClient, getListQualitiesSuspenseQueryOptions()),
    ]);
    const apps = new Set(
      contentTypes.flatMap((type) => {
        const app = trashApps[type.id];
        return type.enabled && app !== undefined ? [app] : [];
      }),
    );
    await Promise.all([...apps].map((app) => freshQuery(queryClient, qualityProfilesOptions(app))));
  },
  component: TrashGuidesSection,
};
