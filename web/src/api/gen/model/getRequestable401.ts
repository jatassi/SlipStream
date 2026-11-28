import type { GetRequestable401Code } from "./getRequestable401Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable401 = Problem & {
  code?: GetRequestable401Code;
};
