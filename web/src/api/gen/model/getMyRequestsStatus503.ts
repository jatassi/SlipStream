import type { GetMyRequestsStatus503Code } from "./getMyRequestsStatus503Code.ts";
import type { Problem } from "./problem.ts";

export type GetMyRequestsStatus503 = Problem & {
  code?: GetMyRequestsStatus503Code;
  until?: string;
};
