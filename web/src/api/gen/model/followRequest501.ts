import type { FollowRequest501Code } from "./followRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest501 = Problem & {
  code?: FollowRequest501Code;
};
