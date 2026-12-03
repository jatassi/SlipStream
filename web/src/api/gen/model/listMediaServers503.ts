import type { ListMediaServers503Code } from "./listMediaServers503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMediaServers503 = Problem & {
  code?: ListMediaServers503Code;
  until?: string;
};
