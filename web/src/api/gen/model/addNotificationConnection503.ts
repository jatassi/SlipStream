import type { AddNotificationConnection503Code } from "./addNotificationConnection503Code.ts";
import type { Problem } from "./problem.ts";

export type AddNotificationConnection503 = Problem & {
  code?: AddNotificationConnection503Code;
  until?: string;
};
