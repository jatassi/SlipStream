import type { ListMyNotifications503Code } from "./listMyNotifications503Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyNotifications503 = Problem & {
  code?: ListMyNotifications503Code;
  until?: string;
};
