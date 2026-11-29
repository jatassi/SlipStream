import type { FollowRequest500Code } from "./followRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest500 = Problem & {
  code?: FollowRequest500Code;
};
