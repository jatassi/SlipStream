import type { ListRequests404Code } from "./listRequests404Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequests404 = Problem & {
  code?: ListRequests404Code;
};
