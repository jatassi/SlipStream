import type { GetNotificationSettings503Code } from "./getNotificationSettings503Code.ts";
import type { Problem } from "./problem.ts";

export type GetNotificationSettings503 = Problem & {
  code?: GetNotificationSettings503Code;
  until?: string;
};
