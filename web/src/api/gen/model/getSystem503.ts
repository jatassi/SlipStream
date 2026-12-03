import type { GetSystem503Code } from "./getSystem503Code.ts";
import type { Problem } from "./problem.ts";

export type GetSystem503 = Problem & {
  code?: GetSystem503Code;
  until?: string;
};
