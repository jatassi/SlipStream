import type { GetRequestable422Code } from "./getRequestable422Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable422 = Problem & {
  code?: GetRequestable422Code;
};
