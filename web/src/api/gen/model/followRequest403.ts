import type { FollowRequest403Code } from "./followRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type FollowRequest403 = Problem & {
  code?: FollowRequest403Code;
};
