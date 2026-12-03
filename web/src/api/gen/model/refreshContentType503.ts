import type { Problem } from "./problem.ts";
import type { RefreshContentType503Code } from "./refreshContentType503Code.ts";

export type RefreshContentType503 = Problem & {
  code?: RefreshContentType503Code;
  until?: string;
};
