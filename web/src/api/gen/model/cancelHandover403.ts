import type { CancelHandover403Code } from "./cancelHandover403Code.ts";
import type { Problem } from "./problem.ts";

export type CancelHandover403 = Problem & {
  code?: CancelHandover403Code;
};
