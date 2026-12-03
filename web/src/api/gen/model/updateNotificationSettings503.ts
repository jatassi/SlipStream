import type { Problem } from "./problem.ts";
import type { UpdateNotificationSettings503Code } from "./updateNotificationSettings503Code.ts";

export type UpdateNotificationSettings503 = Problem & {
  code?: UpdateNotificationSettings503Code;
  until?: string;
};
