import type { Problem } from "./problem.ts";
import type { TestNotificationConnection503Code } from "./testNotificationConnection503Code.ts";

export type TestNotificationConnection503 = Problem & {
  code?: TestNotificationConnection503Code;
  until?: string;
};
