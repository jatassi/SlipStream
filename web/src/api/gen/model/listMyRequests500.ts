import type { ListMyRequests500Code } from "./listMyRequests500Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyRequests500 = Problem & {
  code?: ListMyRequests500Code;
};
