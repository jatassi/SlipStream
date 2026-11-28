import type { Problem } from "./problem.ts";
import type { UnfollowRequest409Code } from "./unfollowRequest409Code.ts";

export type UnfollowRequest409 = Problem & {
  code?: UnfollowRequest409Code;
};
