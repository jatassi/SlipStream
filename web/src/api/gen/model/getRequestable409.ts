import type { GetRequestable409Code } from "./getRequestable409Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable409 = Problem & {
  code?: GetRequestable409Code;
};
