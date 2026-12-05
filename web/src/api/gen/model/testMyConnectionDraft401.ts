import type { Problem } from "./problem.ts";
import type { TestMyConnectionDraft401Code } from "./testMyConnectionDraft401Code.ts";

export type TestMyConnectionDraft401 = Problem & {
  code?: TestMyConnectionDraft401Code;
};
