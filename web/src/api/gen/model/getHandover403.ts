import type { GetHandover403Code } from "./getHandover403Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandover403 = Problem & {
  code?: GetHandover403Code;
};
