import type { GetRequestable500Code } from "./getRequestable500Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable500 = Problem & {
  code?: GetRequestable500Code;
};
