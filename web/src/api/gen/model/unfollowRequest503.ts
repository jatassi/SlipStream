import type { Problem } from "./problem.ts";
import type { UnfollowRequest503Code } from "./unfollowRequest503Code.ts";

export type UnfollowRequest503 = Problem & {
  code?: UnfollowRequest503Code;
  until?: string;
};
