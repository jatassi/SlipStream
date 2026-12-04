import type { ListMyConnections503Code } from "./listMyConnections503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyConnections503 = Problem & {
  code?: ListMyConnections503Code;
  until?: string;
};
