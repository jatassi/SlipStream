import type { GetRequest409Code } from "./getRequest409Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest409 = Problem & {
  code?: GetRequest409Code;
};
