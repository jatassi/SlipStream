import type { ListHistory503Code } from "./listHistory503Code.ts";
import type { Problem } from "./problem.ts";

export type ListHistory503 = Problem & {
  code?: ListHistory503Code;
  until?: string;
};
