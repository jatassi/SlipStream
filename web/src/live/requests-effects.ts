import { getGetHomeQueryKey } from "../api/gen/query/home/home";
import { getGetCountsQueryKey } from "../api/gen/query/shell/shell";
import { everyPath } from "./refresh";
import type { LiveEffects } from "./types";

const everyRequestRead = everyPath(/^\/api\/v1\/requests(\/|$)/u);
const everyAccountRequestRead = everyPath(/^\/api\/v1\/accounts\/[^/]+\/requests$/u);
const everyMemberRequestRead = everyPath(/^\/api\/v1\/account\/requests(\/|$)/u);

/**
 * An Admin's queue, counts, Home lines and each Account's use of its limit
 * follow requests.changed. A Member's reads follow the other two.
 */
export const requestEffects = {
  "requests.changed": (_data, { refresh }) => {
    refresh(everyRequestRead);
    refresh(everyAccountRequestRead);
    refresh({ queryKey: getGetCountsQueryKey() });
    refresh({ queryKey: getGetHomeQueryKey() });
  },
  "requests.my-changed": (_data, { refresh }) => {
    refresh(everyMemberRequestRead);
  },
  "requests.listed": (_data, { refresh }) => {
    refresh(everyMemberRequestRead);
  },
} satisfies Pick<LiveEffects, "requests.changed" | "requests.my-changed" | "requests.listed">;
