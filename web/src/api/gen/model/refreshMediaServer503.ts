import type { Problem } from "./problem.ts";
import type { RefreshMediaServer503Code } from "./refreshMediaServer503Code.ts";

export type RefreshMediaServer503 = Problem & {
  code?: RefreshMediaServer503Code;
  until?: string;
};
