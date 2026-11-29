import type { DenyRequests409Code } from "./denyRequests409Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests409 = Problem & {
  code?: DenyRequests409Code;
};
