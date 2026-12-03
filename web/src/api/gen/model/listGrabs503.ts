import type { ListGrabs503Code } from "./listGrabs503Code.ts";
import type { Problem } from "./problem.ts";

export type ListGrabs503 = Problem & {
  code?: ListGrabs503Code;
  until?: string;
};
