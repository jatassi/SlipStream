import { getGetMyRequestsStatusQueryKey } from "../api/gen/query/requests/requests";
import { everyPath, reset } from "./refresh";
import { heldMemberWorks } from "./requests-effects";
import type { LiveEffects } from "./types";

const memberLibraryPages = everyPath(/^\/api\/v1\/account\/library$/u);

/** A Member's library starts again at its first page when what they can watch changes. */
export const portalEffects = {
  "files.ready-changed": (_data, { queryClient, refresh }) => {
    void reset(queryClient, memberLibraryPages);
    refresh(heldMemberWorks(queryClient));
  },
  "works.content-types-changed": (_data, { queryClient, refresh }) => {
    refresh({ queryKey: getGetMyRequestsStatusQueryKey() });
    void reset(queryClient, memberLibraryPages);
  },
} satisfies Pick<LiveEffects, "files.ready-changed" | "works.content-types-changed">;
