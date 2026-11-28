import type { Problem } from "./problem.ts";
import type { UnfollowRequest500Code } from "./unfollowRequest500Code.ts";

export type UnfollowRequest500 = Problem & {
  code?: UnfollowRequest500Code;
};
