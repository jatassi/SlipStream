import type { DenyRequests401Code } from "./denyRequests401Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests401 = Problem & {
  code?: DenyRequests401Code;
};
