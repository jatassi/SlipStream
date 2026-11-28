import type { FollowRequest404Code } from "./followRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest404 = Problem & {
  code?: FollowRequest404Code;
};
