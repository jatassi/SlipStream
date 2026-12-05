import { getGetMyRequestsStatusQueryKey } from "../api/gen/query/requests/requests";
import { getGetMemberSubtitlesQueryKey } from "../api/gen/query/subtitles/subtitles";
import { everyPath, reset } from "./refresh";
import { heldMemberWorks } from "./requests-effects";
import type { LiveEffects } from "./types";

const memberLibraryPages = everyPath(/^\/api\/v1\/account\/library$/u);

/**
 * A Member's library starts again at its first page when what they can watch changes, and a
 * Work's subtitles read again when a report they are on opens, gains a member or closes.
 */
export const portalEffects = {
  "files.ready-changed": (_data, { queryClient, refresh }) => {
    void reset(queryClient, memberLibraryPages);
    refresh(heldMemberWorks(queryClient));
  },
  "works.content-types-changed": (_data, { queryClient, refresh }) => {
    refresh({ queryKey: getGetMyRequestsStatusQueryKey() });
    void reset(queryClient, memberLibraryPages);
  },
  "subtitles.my-reports-changed": ({ contentType, workKey }, { refresh }) => {
    refresh({ queryKey: getGetMemberSubtitlesQueryKey(contentType, workKey) });
  },
} satisfies Pick<
  LiveEffects,
  "files.ready-changed" | "subtitles.my-reports-changed" | "works.content-types-changed"
>;
