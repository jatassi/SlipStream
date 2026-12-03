import type { GetNodeSystem503Code } from "./getNodeSystem503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeSystem503 = Problem & {
  code?: GetNodeSystem503Code;
  until?: string;
};
