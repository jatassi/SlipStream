import type { ListNotificationEvents503Code } from "./listNotificationEvents503Code.ts";
import type { Problem } from "./problem.ts";

export type ListNotificationEvents503 = Problem & {
  code?: ListNotificationEvents503Code;
  until?: string;
};
