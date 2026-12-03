import type { GetNodeNetwork503Code } from "./getNodeNetwork503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeNetwork503 = Problem & {
  code?: GetNodeNetwork503Code;
  until?: string;
};
