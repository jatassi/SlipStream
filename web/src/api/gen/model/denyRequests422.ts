import type { DenyRequests422Code } from "./denyRequests422Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests422 = Problem & {
  code?: DenyRequests422Code;
};
