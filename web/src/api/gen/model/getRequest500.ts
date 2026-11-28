import type { GetRequest500Code } from "./getRequest500Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest500 = Problem & {
  code?: GetRequest500Code;
};
