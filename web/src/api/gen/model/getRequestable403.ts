import type { GetRequestable403Code } from "./getRequestable403Code.ts";
import type { Problem } from "./problem.ts";

export type GetRequestable403 = Problem & {
  code?: GetRequestable403Code;
};
