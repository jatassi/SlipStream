import type { Problem } from "./problem.ts";
import type { TestMyConnectionDraft422Code } from "./testMyConnectionDraft422Code.ts";

export type TestMyConnectionDraft422 = Problem & {
  code?: TestMyConnectionDraft422Code;
  field?: string;
};
