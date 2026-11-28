import type { Problem } from "./problem.ts";
import type { UnfollowRequest403Code } from "./unfollowRequest403Code.ts";

export type UnfollowRequest403 = Problem & {
  code?: UnfollowRequest403Code;
};
