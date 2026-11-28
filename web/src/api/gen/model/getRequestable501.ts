import type { GetRequestable501Code } from "./getRequestable501Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable501 = Problem & {
  code?: GetRequestable501Code;
};
