import type { DeleteRequests503Code } from "./deleteRequests503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequests503 = Problem & {
  code?: DeleteRequests503Code;
  until?: string;
};
