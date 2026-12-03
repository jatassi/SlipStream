import type { Problem } from "./problem.ts";
import type { TestNotificationDraft503Code } from "./testNotificationDraft503Code.ts";

export type TestNotificationDraft503 = Problem & {
  code?: TestNotificationDraft503Code;
  until?: string;
};
