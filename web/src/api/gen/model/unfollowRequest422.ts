import type { Problem } from "./problem.ts";
import type { UnfollowRequest422Code } from "./unfollowRequest422Code.ts";

export type UnfollowRequest422 = Problem & {
  code?: UnfollowRequest422Code;
};
