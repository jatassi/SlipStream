import type { ListRequestUsage503Code } from "./listRequestUsage503Code.ts";
import type { Problem } from "./problem.ts";

export type ListRequestUsage503 = Problem & {
  code?: ListRequestUsage503Code;
  until?: string;
};
