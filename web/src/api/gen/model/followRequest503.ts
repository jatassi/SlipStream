import type { FollowRequest503Code } from "./followRequest503Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest503 = Problem & {
  code?: FollowRequest503Code;
  until?: string;
};
