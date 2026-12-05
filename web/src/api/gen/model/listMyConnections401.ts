import type { ListMyConnections401Code } from "./listMyConnections401Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyConnections401 = Problem & {
  code?: ListMyConnections401Code;
};
