import type { DenyRequest404Code } from "./denyRequest404Code.ts";
import type { Problem } from "./problem.ts";

export type DenyRequest404 = Problem & {
  code?: DenyRequest404Code;
};
