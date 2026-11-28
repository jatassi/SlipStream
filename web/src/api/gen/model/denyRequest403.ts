import type { DenyRequest403Code } from "./denyRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest403 = Problem & {
  code?: DenyRequest403Code;
};
