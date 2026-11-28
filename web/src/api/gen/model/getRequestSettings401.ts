import type { GetRequestSettings401Code } from "./getRequestSettings401Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestSettings401 = Problem & {
  code?: GetRequestSettings401Code;
};
