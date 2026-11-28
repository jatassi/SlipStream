import type { DenyRequests403Code } from "./denyRequests403Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequests403 = Problem & {
  code?: DenyRequests403Code;
};
