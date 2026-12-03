import type { DeleteNotificationConnection503Code } from "./deleteNotificationConnection503Code.ts";
import type { Problem } from "./problem.ts";

export type DeleteNotificationConnection503 = Problem & {
  code?: DeleteNotificationConnection503Code;
  until?: string;
};
