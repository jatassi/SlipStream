import type { ListNotifications503Code } from "./listNotifications503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNotifications503 = Problem & {
  code?: ListNotifications503Code;
  until?: string;
};
