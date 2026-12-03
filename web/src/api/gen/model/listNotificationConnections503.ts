import type { ListNotificationConnections503Code } from "./listNotificationConnections503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNotificationConnections503 = Problem & {
  code?: ListNotificationConnections503Code;
  until?: string;
};
