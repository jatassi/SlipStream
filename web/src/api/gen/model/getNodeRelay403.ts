import type { GetNodeRelay403Code } from "./getNodeRelay403Code.ts";
import type { Problem } from "./problem.ts";

export type GetNodeRelay403 = Problem & {
  code?: GetNodeRelay403Code;
};
