import type { GetRequest401Code } from "./getRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest401 = Problem & {
  code?: GetRequest401Code;
};
