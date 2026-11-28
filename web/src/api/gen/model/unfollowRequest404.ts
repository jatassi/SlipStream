import type { Problem } from "./problem.ts";
import type { UnfollowRequest404Code } from "./unfollowRequest404Code.ts";

export type UnfollowRequest404 = Problem & {
  code?: UnfollowRequest404Code;
};
