import type { ListPasskeys503Code } from "./listPasskeys503Code.ts";
import type { Problem } from "./problem.ts";

export type ListPasskeys503 = Problem & {
  code?: ListPasskeys503Code;
  until?: string;
};
