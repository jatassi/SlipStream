import type { GetNotificationBell503Code } from "./getNotificationBell503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNotificationBell503 = Problem & {
  code?: GetNotificationBell503Code;
  until?: string;
};
