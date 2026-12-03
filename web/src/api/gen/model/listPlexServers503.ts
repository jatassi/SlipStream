import type { ListPlexServers503Code } from "./listPlexServers503Code.ts";
import type { Problem } from "./problem.ts";

export type ListPlexServers503 = Problem & {
  code?: ListPlexServers503Code;
  until?: string;
};
