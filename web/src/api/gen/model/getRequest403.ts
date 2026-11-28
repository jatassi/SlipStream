import type { GetRequest403Code } from "./getRequest403Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest403 = Problem & {
  code?: GetRequest403Code;
};
