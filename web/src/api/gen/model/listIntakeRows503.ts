import type { ListIntakeRows503Code } from "./listIntakeRows503Code.ts";
import type { Problem } from "./problem.ts";

export type ListIntakeRows503 = Problem & {
  code?: ListIntakeRows503Code;
  until?: string;
};
