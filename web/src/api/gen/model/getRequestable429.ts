import type { GetRequestable429Code } from "./getRequestable429Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable429 = Problem & {
  code?: GetRequestable429Code;
  seconds?: number;
};
