import type { GetHandover404Code } from "./getHandover404Code.ts";
import type { Problem } from "./problem.ts";

export type GetHandover404 = Problem & {
  code?: GetHandover404Code;
};
