import type { Problem } from "./problem.ts";
import type { UpdateNotificationBell503Code } from "./updateNotificationBell503Code.ts";

export type UpdateNotificationBell503 = Problem & {
  code?: UpdateNotificationBell503Code;
  until?: string;
};
