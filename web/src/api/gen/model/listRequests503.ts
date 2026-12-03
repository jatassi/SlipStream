import type { ListRequests503Code } from "./listRequests503Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequests503 = Problem & {
  code?: ListRequests503Code;
  until?: string;
};
