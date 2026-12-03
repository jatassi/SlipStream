import type { Problem } from "./problem.ts";
import type { RemoveFromBlocklist503Code } from "./removeFromBlocklist503Code.ts";

export type RemoveFromBlocklist503 = Problem & {
  code?: RemoveFromBlocklist503Code;
  until?: string;
};
