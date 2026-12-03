import type { CancelQueuedSearches503Code } from "./cancelQueuedSearches503Code.ts";
import type { Problem } from "./problem.ts";

export type CancelQueuedSearches503 = Problem & {
  code?: CancelQueuedSearches503Code;
  until?: string;
};
