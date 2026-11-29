import type { ListRequests401Code } from "./listRequests401Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequests401 = Problem & {
  code?: ListRequests401Code;
};
