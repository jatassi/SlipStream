import type { GetRequestable404Code } from "./getRequestable404Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable404 = Problem & {
  code?: GetRequestable404Code;
};
