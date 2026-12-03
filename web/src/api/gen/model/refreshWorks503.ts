import type { Problem } from "./problem.ts";
import type { RefreshWorks503Code } from "./refreshWorks503Code.ts";

export type RefreshWorks503 = Problem & {
  code?: RefreshWorks503Code;
  until?: string;
};
