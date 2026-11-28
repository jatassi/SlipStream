import { getGetCountsQueryKey } from "../api/gen/query/shell/shell";
import { everyPath } from "./refresh";
import type { LiveEffects } from "./types";

const everyRequestRead = everyPath(/^\/api\/v1\/requests(\/|$)/u);
const everyMemberRequestRead = everyPath(/^\/api\/v1\/account\/requests(\/|$)/u);

export const requestEffects = {
  "requests.changed": (_data, { refresh }) => {
    refresh(everyRequestRead);
    refresh({ queryKey: getGetCountsQueryKey() });
  },
  "requests.my-changed": (_data, { refresh }) => {
    refresh(everyMemberRequestRead);
  },
  "requests.listed": (_data, { refresh }) => {
    refresh(everyMemberRequestRead);
  },
} satisfies Pick<LiveEffects, "requests.changed" | "requests.my-changed" | "requests.listed">;
