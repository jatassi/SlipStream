import type { Problem } from "./problem.ts";
import type { StartEmailChange503Code } from "./startEmailChange503Code.ts";

export type StartEmailChange503 = Problem & {
  code?: StartEmailChange503Code;
  until?: string;
};
