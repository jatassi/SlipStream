import type { CancelRequest403Code } from "./cancelRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type CancelRequest403 = Problem & {
  code?: CancelRequest403Code;
};
