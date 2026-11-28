import type { GetRequest422Code } from "./getRequest422Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest422 = Problem & {
  code?: GetRequest422Code;
};
