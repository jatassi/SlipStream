import type { GetNodeNetworkSettings503Code } from "./getNodeNetworkSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeNetworkSettings503 = Problem & {
  code?: GetNodeNetworkSettings503Code;
  until?: string;
};
