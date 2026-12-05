import type { MarkMyNotificationsSeen503Code } from "./markMyNotificationsSeen503Code.ts";
import type { Problem } from "./problem.ts";

export type MarkMyNotificationsSeen503 = Problem & {
  code?: MarkMyNotificationsSeen503Code;
  until?: string;
};
