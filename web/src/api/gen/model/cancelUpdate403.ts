import type { CancelUpdate403Code } from "./cancelUpdate403Code.ts";
import type { Problem } from "./problem.ts";

export type CancelUpdate403 = Problem & {
  code?: CancelUpdate403Code;
};
