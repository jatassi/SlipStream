import type { GetRequestable502Code } from "./getRequestable502Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable502 = Problem & {
  code?: GetRequestable502Code;
};
