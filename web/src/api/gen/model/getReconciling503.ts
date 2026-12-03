import type { GetReconciling503Code } from "./getReconciling503Code.ts";
import type { Problem } from "./problem.ts";

export type GetReconciling503 = Problem & {
  code?: GetReconciling503Code;
  until?: string;
};
