import type { Problem } from "./problem.ts";
import type { RehomeReconciling503Code } from "./rehomeReconciling503Code.ts";

export type RehomeReconciling503 = Problem & {
  code?: RehomeReconciling503Code;
  until?: string;
};
