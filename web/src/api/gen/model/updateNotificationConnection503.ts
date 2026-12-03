import type { Problem } from "./problem.ts";
import type { UpdateNotificationConnection503Code } from "./updateNotificationConnection503Code.ts";

export type UpdateNotificationConnection503 = Problem & {
  code?: UpdateNotificationConnection503Code;
  until?: string;
};
