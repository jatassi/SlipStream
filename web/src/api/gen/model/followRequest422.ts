import type { FollowRequest422Code } from "./followRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest422 = Problem & {
  code?: FollowRequest422Code;
};
