import type { ListMyNotifications500Code } from "./listMyNotifications500Code.ts";
import type { Problem } from "./problem.ts";

export type ListMyNotifications500 = Problem & {
  code?: ListMyNotifications500Code;
};
