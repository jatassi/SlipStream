import type { Problem } from "./problem.ts";
import type { UnfollowRequest501Code } from "./unfollowRequest501Code.ts";

export type UnfollowRequest501 = Problem & {
  code?: UnfollowRequest501Code;
};
