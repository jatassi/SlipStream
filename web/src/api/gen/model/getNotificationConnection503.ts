import type { GetNotificationConnection503Code } from "./getNotificationConnection503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNotificationConnection503 = Problem & {
  code?: GetNotificationConnection503Code;
  until?: string;
};
