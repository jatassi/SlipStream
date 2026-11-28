import type { GetRequest502Code } from "./getRequest502Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest502 = Problem & {
  code?: GetRequest502Code;
};
