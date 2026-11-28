import type { FollowRequest401Code } from "./followRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest401 = Problem & {
  code?: FollowRequest401Code;
};
