import type { GetRequestSettings500Code } from "./getRequestSettings500Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestSettings500 = Problem & {
  code?: GetRequestSettings500Code;
};
