import type { GetRequest404Code } from "./getRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequest404 = Problem & {
  code?: GetRequest404Code;
};
