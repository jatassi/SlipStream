import type { ListRequests500Code } from "./listRequests500Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequests500 = Problem & {
  code?: ListRequests500Code;
};
