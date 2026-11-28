import type { DeleteRequest422Code } from "./deleteRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteRequest422 = Problem & {
  code?: DeleteRequest422Code;
};
