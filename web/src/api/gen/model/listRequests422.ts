import type { ListRequests422Code } from "./listRequests422Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequests422 = Problem & {
  code?: ListRequests422Code;
};
