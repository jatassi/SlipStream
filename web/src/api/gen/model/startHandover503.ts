import type { Problem } from "./problem.ts";
import type { StartHandover503Code } from "./startHandover503Code.ts";

export type StartHandover503 = Problem & {
  code?: StartHandover503Code;
  until?: string;
};
