import type { MarkNotificationsSeen503Code } from "./markNotificationsSeen503Code.ts";
import type { Problem } from "./problem.ts";

export type MarkNotificationsSeen503 = Problem & {
  code?: MarkNotificationsSeen503Code;
  until?: string;
};
