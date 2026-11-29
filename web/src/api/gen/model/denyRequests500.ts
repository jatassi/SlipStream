import type { DenyRequests500Code } from "./denyRequests500Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests500 = Problem & {
  code?: DenyRequests500Code;
};
