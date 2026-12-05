import type { Problem } from "./problem.ts";
import type { TestMyConnectionDraft500Code } from "./testMyConnectionDraft500Code.ts";

export type TestMyConnectionDraft500 = Problem & {
  code?: TestMyConnectionDraft500Code;
};
