import type { GetMyRequestsStatus500Code } from "./getMyRequestsStatus500Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequestsStatus500 = Problem & {
  code?: GetMyRequestsStatus500Code;
};
