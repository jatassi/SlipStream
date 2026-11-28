import type { GetMyRequestsStatus401Code } from "./getMyRequestsStatus401Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequestsStatus401 = Problem & {
  code?: GetMyRequestsStatus401Code;
};
