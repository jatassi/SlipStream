import type { ListNotificationProviders503Code } from "./listNotificationProviders503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNotificationProviders503 = Problem & {
  code?: ListNotificationProviders503Code;
  until?: string;
};
