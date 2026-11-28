import type { Problem } from "./problem.ts";
import type { UnfollowRequest401Code } from "./unfollowRequest401Code.ts";

export type UnfollowRequest401 = Problem & {
  code?: UnfollowRequest401Code;
};
