import type { Problem } from "./problem.ts";
import type { TestMyConnectionDraft503Code } from "./testMyConnectionDraft503Code.ts";

export type TestMyConnectionDraft503 = Problem & {
  code?: TestMyConnectionDraft503Code;
  until?: string;
};
