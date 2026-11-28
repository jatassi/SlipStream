import type { MakeRequest409Code } from "./makeRequest409Code.ts";
import type { Problem } from "./problem.ts";
import type { RequestsFollowable } from "./requestsFollowable.ts";

export type MakeRequest409 = Problem & {
  code?: MakeRequest409Code;
  /** @nullable */
  requests?: RequestsFollowable[] | null;
};
