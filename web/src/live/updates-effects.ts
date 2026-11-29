import { everyPath } from "./refresh";
import type { LiveEffects } from "./types";

const everyUpdatesQuery = everyPath(/^\/api\/v1\/update(?:s|-settings)(?:\/|$)/u);

export const updatesEffects = {
  "updates.changed": (_data, { refresh }) => {
    refresh(everyUpdatesQuery);
  },
} satisfies Pick<LiveEffects, "updates.changed">;
