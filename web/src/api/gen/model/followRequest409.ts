import type { FollowRequest409Code } from "./followRequest409Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest409 = Problem & {
  code?: FollowRequest409Code;
};
