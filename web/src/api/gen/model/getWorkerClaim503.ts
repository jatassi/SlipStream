import type { GetWorkerClaim503Code } from "./getWorkerClaim503Code.ts";
import type { Problem } from "./problem.ts";

export type GetWorkerClaim503 = Problem & {
  code?: GetWorkerClaim503Code;
  until?: string;
};
