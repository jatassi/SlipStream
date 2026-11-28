import type { GetRequest501Code } from "./getRequest501Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest501 = Problem & {
  code?: GetRequest501Code;
};
