import type { DenyRequests501Code } from "./denyRequests501Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests501 = Problem & {
  code?: DenyRequests501Code;
};
