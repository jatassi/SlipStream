import { everyPath } from "./refresh";
import type { LiveEffects } from "./types";

const everyUpdatesQuery = everyPath(/^\/api\/v1\/update(?:s|-settings)(?:\/|$)/u);

export const updatesEffects = {
  // A lifted update hold wakes the Node's own loops; each read it changes
  // has its own event.
  "jobs.changed": () => {},
  "updates.changed": (_data, { refresh }) => {
    refresh(everyUpdatesQuery);
  },
} satisfies Pick<LiveEffects, "jobs.changed" | "updates.changed">;
