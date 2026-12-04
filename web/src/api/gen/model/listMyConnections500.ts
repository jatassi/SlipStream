import type { ListMyConnections500Code } from "./listMyConnections500Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyConnections500 = Problem & {
  code?: ListMyConnections500Code;
};
