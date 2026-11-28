import type { DenyRequest401Code } from "./denyRequest401Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest401 = Problem & {
  code?: DenyRequest401Code;
};
